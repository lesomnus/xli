package xli

import (
	"context"
	"fmt"
	"iter"
	"slices"
	"unicode/utf8"

	"github.com/lesomnus/xli/arg"
	"github.com/lesomnus/xli/flg"
	"github.com/lesomnus/xli/frm"
	"github.com/lesomnus/xli/internal/lex"
	"github.com/lesomnus/xli/internal/suggest"
	"github.com/lesomnus/xli/mode"
	"github.com/lesomnus/xli/xmd"
)

type frame struct {
	prev *frame
	next *frame

	c_curr *Command
	c_next *Command

	flags  []lex.Flag
	args   []string
	rest   []string // args for next command
	remain []string // remain args after end of command

	is_help bool
	// help_all is --help-all: the help of every command below, too.
	help_all bool
}

func (f *frame) Cmd() xmd.Command {
	if f == nil || f.c_curr == nil {
		return nil
	}
	return f.c_curr
}

func (f *frame) Prev() frm.Frame {
	if f == nil {
		return nil
	}
	if f.prev == nil {
		return nil
	}
	return f.prev
}

func (f *frame) Next() frm.Frame {
	if f == nil {
		return nil
	}
	if f.next == nil {
		return nil
	}
	return f.next
}

func (f *frame) Iter() iter.Seq[*frame] {
	return func(yield func(*frame) bool) {
		for ; f != nil; f = f.next {
			if !yield(f) {
				return
			}
		}
	}
}

func (f *frame) Last() *frame {
	for {
		if f.next == nil {
			return f
		}
		f = f.next
	}
}

// Collects flags, args, and subcommands to be executed are without paring.
// Collected information are stored in the `frame` for each command.
// Root frame, `f_root`, holds `c`.
func parseFrameAll(cmd *Command, args_rest []string) (*frame, error) {
	root := &frame{
		c_next: cmd,
		rest:   args_rest,
	}
	for f := root; f.c_next != nil; f = f.next {
		if f.c_curr != nil {
			// Link early so a UsageError can report the full command path.
			f.c_next.parent = f.c_curr
		}
		f_next, err := parseFrame(f.c_next, f.rest)
		if f != root {
			// root only holds the command to start from; it is not a frame
			// of the run, and the first frame has none before it.
			f_next.prev = f
		}
		f.next = f_next
		if err != nil {
			return root.next, &UsageError{Cmd: f_next.c_curr, Err: err}
		}
		if f_next == nil {
			break
		}
	}

	return root.next, nil
}

// Parses flags, args, and subcommand for given cmd.
// It stops parsing if subcommand is found.
// It does not parse the arguments into Flag or Arg but looks only its placement.
func parseFrame(cmd *Command, args_rest []string) (*frame, error) {
	is_opt := slices.ContainsFunc(cmd.Args, func(a arg.Arg) bool {
		return a.IsOptional()
	})
	if is_opt && len(cmd.Commands) > 0 {
		panic(fmt.Sprintf("%s: command cannot have optional argument if it has subcommands", cmd.String()))
	}
	checkReserved(cmd)

	// The words the command takes as arguments: one for each it declares,
	// and every word that is left if the last is variadic. What follows "--"
	// is an arg.Remains's, and it takes no word before it.
	n_args := len(cmd.Args)
	is_many := false
	has_remains := false
	if n_args > 0 {
		last := cmd.Args[n_args-1]
		if _, ok := last.(*arg.Remains); ok {
			has_remains = true
			n_args--
		} else {
			is_many = last.IsMany()
		}
	}

	f := &frame{
		c_curr: cmd,
		flags:  []lex.Flag{},
		args:   []string{},
	}
	for i := 0; i < len(args_rest); i++ {
		t := lex.Lex(args_rest[i])
		switch v := t.(type) {
		case *lex.Err:
			return f, v

		case lex.EndOfCommand:
			f.rest = []string{}
			if has_remains {
				f.remain = args_rest[i:]
				return f, nil
			}

			// The words after "--" are arguments of this command as they
			// are written: none of them is a flag or a subcommand. An
			// argument that is missing is reported when they are parsed.
			for _, w := range args_rest[i+1:] {
				if !is_many && len(f.args) >= n_args {
					return f, &ArgError{arg: lex.Arg(w), err: ErrTooManyArgs}
				}
				f.args = append(f.args, w)
			}
			return f, nil

		case lex.Flag:
			// Help is asked for wherever it is written, after an argument
			// too.
			if n := v.Name(); n == "help" || n == "h" || n == "help-all" {
				f.is_help = true
				f.help_all = n == "help-all"
				return f, nil
			}
			if len(f.args) > 0 {
				return f, &FlagError{flag: v, err: ErrFlagAfterArg}
			}

			var w flg.Flag
			if v.IsShort() {
				n := v.Name()
				r, size := utf8.DecodeRuneInString(n)
				if size < len(n) {
					// More than one character after the dash: -vq or -p8080.
					err := &FlagError{flag: v, err: ErrFlagCombined, hint: `write each flag as a word of its own, and a value as "-f=value"`}
					if '0' <= r && r <= '9' || r == '.' {
						err.hint = `a value that starts with "-" is written "--flag=` + v.Raw() + `", or after "--" if it is an argument`
					}
					return f, err
				}
				w = cmd.Flags.GetByAlias(r)
			} else {
				w = cmd.Flags.Get(v.Name())
			}

			if w == nil {
				err := &FlagError{flag: v, err: ErrUnknownFlag}
				if n := v.Name(); v.IsShort() && n != "" && '0' <= n[0] && n[0] <= '9' {
					err.hint = `a value that starts with "-" is written "--flag=` + v.Raw() + `", or after "--" if it is an argument`
				}
				if !v.IsShort() {
					for _, s := range suggest.Of(v.Name(), flagNames(cmd.Flags)) {
						err.suggestions = append(err.suggestions, "--"+s)
					}
				}
				return f, err
			} else if w.NoValue() {
				// Flag is a switch and does not consume a value.
				if _, ok := v.Arg(); !ok {
					v = v.WithArg("true")
				}
			} else if _, ok := v.Arg(); !ok {
				// Flag is not a switch and requires a value but does not have one.
				i++
				if i == len(args_rest) {
					// There are no more args.
					return f, &FlagError{flag: v, err: ErrNoFlagValue}
				}

				switch w := lex.Lex(args_rest[i]).(type) {
				case *lex.Err:
					return f, fmt.Errorf("%s: %w", v, w)
				case lex.EndOfCommand:
					return f, &FlagError{flag: v, err: ErrNoFlagValue}
				case lex.Flag:
					return f, &FlagError{
						flag: v,
						err:  ErrNoFlagValue,
						hint: fmt.Sprintf(`a value that starts with "-" is written "%s=%s"`, v.Raw(), w.Raw()),
					}
				case lex.Arg:
					v = v.WithArg(w)
				default:
					// Unreachable: lex.Lex only returns *Err, EndOfCommand, Flag, or Arg.
					panic("xli: unreachable: lex.Lex returned an unexpected token type")
				}
			}

			f.flags = append(f.flags, v)

		case lex.Arg:
			if is_many || len(f.args) < n_args {
				f.args = append(f.args, v.Raw())
				continue
			}
			if len(cmd.Commands) == 0 {
				return f, &ArgError{arg: v, err: ErrTooManyArgs}
			}

			f.c_next = cmd.Commands.Get(v.Raw())
			if f.c_next == nil {
				return f, &ArgError{
					arg:         v,
					err:         ErrUnknownCmd,
					suggestions: suggest.Of(v.Raw(), commandNames(cmd.Commands)),
				}
			}

			// Subcommand is found so stop parsing.
			f.rest = args_rest[i+1:]
			return f, nil

		default:
			// Unreachable: lex.Lex only returns *Err, EndOfCommand, Flag, or Arg.
			panic("xli: unreachable: lex.Lex returned an unexpected token type")
		}
	}

	if i := len(f.args); i < len(cmd.Args) {
		a := cmd.Args[i]
		if !a.IsOptional() {
			name := fmt.Sprintf("%q", a.Info().Name)
			return f, &ArgError{arg: lex.Arg(name), err: ErrNeedArgs}
		}
	}

	// All given args are parsed with no subcommand.
	return f, nil
}

// Prepares the command associated with the frame.
// Flag and Arg parser will be executed and runs next frame if exists.
func (f *frame) prepare(ctx context.Context) error {
	c := f.c_curr
	for _, v := range f.flags {
		var h flg.Flag
		if v.IsShort() {
			r, _ := utf8.DecodeRuneInString(v.Name())
			h = c.Flags.GetByAlias(r)
		} else {
			h = c.Flags.Get(v.Name())
		}

		if h == nil {
			return fmt.Errorf("%s: %w", v.Name(), ErrUnknownFlag)
		}

		a, ok := v.Arg()
		if !ok {
			a = lex.Arg("true")
		}
		if err := h.Handle(ctx, a.Raw()); err != nil {
			return fmt.Errorf("invalid flag: %s: %w", v, err)
		}
	}

	i := 0
	for _, h := range c.Args {
		if i == len(f.args) {
			if h.IsOptional() {
				break
			}
			if _, ok := h.(*arg.Remains); ok {
				break
			}

			return fmt.Errorf("%w: %q", ErrNeedArgs, h.Info().Name)
		}

		// Parser can consume multiple arguments.
		n, err := h.Parse(f.args[i:])
		if i+n > len(f.args) {
			panic(fmt.Sprintf(`argument parser reported that it parsed more arguments than were given: "%s" parse %v`, h.Info().Name, f.args[i:]))
		}
		if err != nil {
			return fmt.Errorf("invalid argument: %q: %w", f.args[i], err)
		}
		if h_ := h.Info().Handle; h_ != nil {
			if err := h_(ctx); err != nil {
				return fmt.Errorf("invalid argument: %q: %w", f.args[i], err)
			}
		}

		i += n
	}
	if i < len(f.args) {
		// The parsers took fewer words than were given.
		return &ArgError{arg: lex.Arg(f.args[i]), err: ErrTooManyArgs}
	}
	if len(c.Args) > 0 {
		if h, ok := c.Args[len(c.Args)-1].(*arg.Remains); ok {
			if len(f.remain) > 0 {
				_, err := h.Parse(f.remain)
				if err != nil {
					return fmt.Errorf("invalid argument: %q: %w", f.remain, err)
				}
				if h_ := h.Info().Handle; h_ != nil {
					if err := h_(ctx); err != nil {
						return fmt.Errorf("invalid argument: %q: %w", f.remain, err)
					}
				}
			} else if !h.IsOptional() {
				return fmt.Errorf("%w: %q", ErrNeedArgs, h.Info().Name)
			}
		}
	}

	return nil
}

// Executes the command associated with the frame.
// Unlike prepare, it executes next frame also.
func (f *frame) execute(ctx context.Context) error {
	c := f.c_curr
	if c.Handler == nil {
		c.Handler = noop
	}

	ctx = frm.Into(ctx, f)

	if next := f.next; next != nil {
		next.c_curr.parent = c
		return c.Handler.Handle(ctx, c, func(ctx context.Context) error {
			c_next := next.c_curr
			if c_next.ReadCloser == nil {
				c_next.ReadCloser = c.ReadCloser
			}
			if c_next.Writer == nil {
				c_next.Writer = c.Writer
			}
			if c_next.ErrWriter == nil {
				c_next.ErrWriter = c.ErrWriter
			}

			return next.execute(ctx)
		})
	}

	m := mode.From(ctx)
	ctx = mode.Into(ctx, m.NoPass())
	return c.Handler.Handle(ctx, c, func(ctx context.Context) error {
		if f.is_help {
			if f.help_all {
				return c.printHelpAll(c)
			}
			if byAgent() {
				return c.printAgentHelp(c)
			}
			return c.PrintHelp(c)
		}
		return nil
	})
}

// checkReserved panics if cmd declares a flag that can never be given: --help,
// --help-all and -h are xli's, and are read before the command's own flags.
// It is a mistake in the program rather than on the command line, as an
// optional argument beside subcommands is.
func checkReserved(cmd *Command) {
	for _, f := range cmd.Flags {
		info := f.Info()
		if info.Name == "help" || info.Name == "help-all" {
			panic(fmt.Sprintf("%s: flag --%s is reserved for help", cmd.String(), info.Name))
		}
		if info.Alias == 'h' {
			panic(fmt.Sprintf("%s: alias -h of flag --%s is reserved for help", cmd.String(), info.Name))
		}
	}
}

// flagNames lists the long names of fs, for suggestions.
func flagNames(fs flg.Flags) []string {
	vs := make([]string, 0, len(fs))
	for _, f := range fs.Visible() {
		vs = append(vs, f.Info().Name)
	}
	return vs
}

// commandNames lists the names and aliases of cs, for suggestions.
func commandNames(cs Commands) []string {
	vs := []string{}
	for _, c := range cs.Visible() {
		vs = append(vs, c.Name)
		vs = append(vs, c.Aliases...)
	}
	return vs
}
