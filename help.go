package xli

import (
	"io"
	"os"
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/lesomnus/xli/flg"
)

// PrintHelp writes the command's help to w: its name, its usage line, its
// description, its arguments, the commands below it and its flags by
// category, and its examples. The help is xli's; there is no template to
// replace it with (ROADMAP, Phase 3).
//
// It is colored when w is a terminal; see the package documentation for what
// decides otherwise.
func (c *Command) PrintHelp(w io.Writer) error {
	_, err := io.WriteString(w, c.help(colorOf(w)))
	return err
}

// helpIndent is how far the lines of a section are from the margin, and
// helpHeadIndent how far a category's heading is.
const (
	helpIndent     = "    "
	helpHeadIndent = "  "
)

// helpColMax is the widest the column of names is in a list of the help. A
// name wider than it is a line of its own, with what it is on the next.
const helpColMax = 30

// helpGap is between the column of names and what they are.
const helpGap = "   "

// palette is the colors of the help, or none of them.
type palette bool

func (p palette) paint(code string, s string) string {
	if !p || s == "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

// They are of the sixteen colors a terminal's theme sets, so that they are
// read on a light background as on a dark one.
func (p palette) head(s string) string { return p.paint("1", s) }  // a heading: bold
func (p palette) name(s string) string { return p.paint("36", s) } // what is typed: cyan
func (p palette) note(s string) string { return p.paint("2", s) }  // what is beside the point: dim
func (p palette) must(s string) string { return p.paint("33", s) } // what cannot be left out: yellow

// colorOf reports whether what is written to w is to be colored: w is a
// terminal, and nothing says not to. NO_COLOR (no-color.org) says not to, and
// so does TERM=dumb, and an AI agent that runs the command reads the escapes
// as text. FORCE_COLOR and CLICOLOR_FORCE say to, whatever w is -- for a
// pager, or a CI that shows colors -- unless NO_COLOR is set too.
func colorOf(w io.Writer) palette {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	for _, k := range []string{"FORCE_COLOR", "CLICOLOR_FORCE"} {
		if v := os.Getenv(k); v != "" && v != "0" {
			return true
		}
	}
	if os.Getenv("TERM") == "dumb" || byAgent() {
		return false
	}
	if runtime.GOOS == "windows" {
		// A console there reads the escapes only once it is told to, and
		// that is not done here.
		return false
	}

	// The help of a run is written to the command, which writes to its
	// Writer.
	for {
		c, ok := w.(*Command)
		if !ok {
			break
		}
		w = c.Writer
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// helpRow is a line of a list in the help: a name, the type of the value it
// takes if it takes one, what it is, and notes on it such as its default.
type helpRow struct {
	name string
	typ  string
	text string
	must bool
	note []string
}

func (r *helpRow) width() int {
	n := utf8.RuneCountInString(r.name)
	if r.typ != "" {
		n += 1 + utf8.RuneCountInString(r.typ)
	}
	return n
}

// helpGroup is the rows of a list under one heading; those under no heading
// come first.
type helpGroup struct {
	head string
	rows []helpRow
}

// help is the help of c, as PrintHelp writes it.
func (c *Command) help(p palette) string {
	b := &strings.Builder{}
	section := func(head string) {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(p.head(head+":") + "\n")
	}

	section("Name")
	b.WriteString(helpIndent + p.name(commandPath(c)))
	if c.Brief != "" {
		b.WriteString(" - " + c.Brief)
	}
	b.WriteString("\n")

	section("Usage")
	b.WriteString(helpIndent + usageLine(c) + "\n")

	if lines := exampleLines(c.Synop); len(lines) > 0 {
		section("Description")
		for _, l := range lines {
			if l != "" {
				l = helpIndent + l
			}
			b.WriteString(l + "\n")
		}
	}

	// The arguments the line takes: those of the commands above too, which
	// the usage line has as well.
	args := helpGroup{}
	for _, t := range c.Tree() {
		for _, a := range t.Args {
			info := a.Info()
			if info.Brief == "" {
				continue
			}
			r := helpRow{name: info.Name, text: info.Brief}
			if info.HasDefault {
				r.note = append(r.note, "(default: "+info.Default+")")
			}
			args.rows = append(args.rows, r)
		}
	}
	if len(args.rows) > 0 {
		section("Arguments")
		writeHelpGroups(b, p, []helpGroup{args})
	}

	if cmds := c.Commands.Visible(); len(cmds) > 0 {
		groups := []helpGroup{}
		for _, cs := range cmds.ByCategory() {
			g := helpGroup{head: cs[0].Category}
			for _, sub := range cs {
				names := append([]string{sub.Name}, sub.Aliases...)
				g.rows = append(g.rows, helpRow{name: strings.Join(names, ", "), text: sub.Brief})
			}
			groups = append(groups, g)
		}
		section("Commands")
		writeHelpGroups(b, p, groups)
	}

	{
		flags := c.Flags.Visible()

		// Help's own come first, with the flags in no category.
		first := helpGroup{rows: []helpRow{{name: "-h, --help", text: "show help"}}}
		if len(c.Commands.Visible()) > 0 {
			first.rows = append(first.rows, helpRow{name: "    --help-all", text: "show help of every command below too"})
		}
		groups := []helpGroup{first}
		for _, fs := range flags.ByCategory() {
			g := helpGroup{head: fs[0].Info().Category}
			for _, f := range fs {
				g.rows = append(g.rows, flagRow(f.Info()))
			}
			if g.head == "" {
				groups[0].rows = append(groups[0].rows, g.rows...)
				continue
			}
			groups = append(groups, g)
		}
		section("Options")
		writeHelpGroups(b, p, groups)
	}

	if lines := exampleLines(c.Examples); len(lines) > 0 {
		section("Examples")
		for _, l := range lines {
			switch {
			case l == "":
			case strings.HasPrefix(strings.TrimSpace(l), "#"):
				l = helpIndent + p.note(l)
			default:
				l = helpIndent + l
			}
			b.WriteString(l + "\n")
		}
	}

	return b.String()
}

// flagRow is a flag as the help lists it. The long names are in a column of
// their own, whether or not the flag has a short one.
func flagRow(info *flg.Info) helpRow {
	r := helpRow{
		name: "    --" + info.Name,
		typ:  info.Type,
		text: info.Brief,
		must: info.Required,
	}
	if info.Alias != 0 {
		r.name = "-" + string(info.Alias) + ", --" + info.Name
	}
	if info.HasDefault {
		r.note = append(r.note, "(default: "+info.Default+")")
	}
	if info.Env != "" {
		r.note = append(r.note, "[$"+info.Env+"]")
	}
	return r
}

// writeHelpGroups writes the lists of a section: the names in one column and
// what they are in another, which is as wide for every group of the section.
// A blank line and its heading are before a group that has one.
func writeHelpGroups(b *strings.Builder, p palette, groups []helpGroup) {
	col := 0
	for _, g := range groups {
		for _, r := range g.rows {
			if w := r.width(); w > col && w <= helpColMax {
				col = w
			}
		}
	}

	pad := helpIndent + strings.Repeat(" ", col) + helpGap
	for i, g := range groups {
		if g.head != "" {
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString(helpHeadIndent + p.head(g.head+":") + "\n")
		}
		for _, r := range g.rows {
			label := p.name(r.name)
			if r.typ != "" {
				label += " " + r.typ
			}

			text := strings.Split(strings.TrimSpace(r.text), "\n")
			notes := []string{}
			if r.must {
				notes = append(notes, p.must("(required)"))
			}
			for _, n := range r.note {
				notes = append(notes, p.note(n))
			}
			if len(notes) > 0 {
				last := &text[len(text)-1]
				if *last != "" {
					*last += " "
				}
				*last += strings.Join(notes, " ")
			}

			b.WriteString(helpIndent + label)
			if len(text) == 1 && text[0] == "" {
				b.WriteString("\n")
				continue
			}
			if w := r.width(); w > col {
				b.WriteString("\n" + pad)
			} else {
				b.WriteString(strings.Repeat(" ", col-w) + helpGap)
			}
			for j, l := range text {
				if j > 0 {
					b.WriteString(pad)
				}
				b.WriteString(strings.TrimSpace(l) + "\n")
			}
		}
	}
}
