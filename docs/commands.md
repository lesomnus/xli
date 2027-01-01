# Commands & subcommands

A CLI is a tree of `*xli.Command`. Each command is a middleware: it receives the
execution and decides whether (and when) to descend into its subcommand. Context
is nested as you go down the tree.

## The `Command` struct

```go
type Command struct {
	Category string   // grouping for the parent's help/completion
	Name     string
	Aliases  []string
	Brief    string   // one-line summary (shown next to the name)
	Synop    string   // longer description (shown as "Description:")
	Examples string   // command lines that use it (shown as "Examples:")

	Flags    flg.Flags
	Args     arg.Args
	Commands Commands

	Exclusive [][]string // groups of flags of which at most one may be given

	Handler Handler

	Hidden bool // omit from the parent's help and completion

	io.ReadCloser // input;  defaults to os.Stdin
	io.Writer     // output; defaults to os.Stdout
	ErrWriter io.Writer
}
```

Run a command with `Run(ctx, args)`, where `args` is usually `os.Args[1:]`:

```go
root := &xli.Command{Name: "app", /* ... */}
if err := root.Run(context.Background(), os.Args[1:]); err != nil {
	fmt.Fprintln(os.Stderr, err)

	var ue *xli.UsageError
	if errors.As(err, &ue) {
		fmt.Fprintf(os.Stderr, "Run '%s --help' for usage.\n", ue.Path())
		os.Exit(2)
	}
	os.Exit(1)
}
```

### Errors

If the command line doesn't match what the commands declare (an unknown flag or
subcommand, a bad value, a missing required flag or argument), `Run` returns an
`*xli.UsageError`. It names the command the mistake was made on, so the message
looks like `app deploy: --prot: unknown flag (did you mean "--port"?)`. Unknown
subcommands and long flags get a "did you mean" suggestion when a close name
exists. `ue.Cmd` is the command in question, so
`ue.Cmd.PrintHelp(w)` prints its help. The sentinel errors (`ErrUnknownFlag`,
`ErrUnknownCmd`, `ErrNeedArgs`, `ErrNeedCmd`, `ErrFlagRequired`, ...) still work
with `errors.Is`. An error returned by a flag handler is treated as an invalid
value for that flag and is also reported as a `UsageError`. Errors returned by
command handlers are passed through unchanged.

### Keep constructors cheap

The whole tree is built eagerly, even though a single run only visits one path
through it. Building the tree itself costs almost nothing (about 0.1 ms and
250 KB for ~200 commands with several flags each, which is small next to Go
runtime startup). What does cost something is real work inside constructors.
Keep `newXxx()` functions to declaring structs, and do I/O, config loading, and
client setup inside the `Handler`, where it runs only for the command that is
actually executed.

## Handlers are middleware

A `Handler` receives the command and a `next` function:

```go
type HandlerFunc func(ctx context.Context, cmd *xli.Command, next xli.Next) error
```

To run the matched subcommand you must call `next(ctx)`. This is what makes a
parent command behave like middleware — it can set up state, run the child, and
act on the result:

```go
&xli.Command{
	Name: "app",
	Handler: xli.OnRunPass(func(ctx context.Context, cmd *xli.Command, next xli.Next) error {
		ctx = withConfig(ctx)        // before the subcommand
		if err := next(ctx); err != nil { // run the subcommand
			return err
		}
		return cleanup()             // after the subcommand
	}),
	Commands: xli.Commands{ subCmd() },
}
```

`Run` does **not** call the subcommand for you — a handler that never calls
`next` stops the chain there. If a command has no handler, a no-op that simply
calls `next` is used.

Compose multiple handlers with `xli.Chain(h1, h2, ...)`; each is invoked in order
and is itself responsible for calling `next`.

> If a command both wires IO defaults and relies on `next`, remember that IO
> (`Writer`/`ReadCloser`) is inherited by the subcommand only when the parent's
> handler calls `next`.

## Execution modes

The same tree is walked for different purposes; handlers are gated on the mode so
they only run when relevant. The mode lives in the context (`mode` package).

| Helper | Runs when |
| --- | --- |
| `xli.OnRun` | executing this command as the target |
| `xli.OnRunPass` | passing through, on the way to a subcommand |
| `xli.OnHelp` | rendering `--help` |
| `xli.OnHelpPass` | passing through while rendering help |
| `xli.OnTab` | producing shell completions |
| `xli.OnTabPass` | passing through during completion |

Lower-level building blocks:

- `xli.On(m, fn)` — runs when all bits of mode `m` are set.
- `xli.OnExact(m, fn)` — runs only when the mode equals `m` exactly.
- `xli.OnF(pred, fn)` — runs when `pred(mode)` is true.

The mode is a bit set: `Run`/`Help`/`Tab` (the kind) optionally combined with
`Pass` (more commands will run after this one). So `OnRun` is "this is the leaf
being run", while `OnRunPass` is "running, but a subcommand follows".

## Strict flag/argument positioning

`xli` is deliberately strict to keep parsing unambiguous in deep trees:

- A command owns **only its own** flags and arguments; they may not appear on a
  parent or a child.
- **Flags must come before arguments** for a given command. `--help`, `-h` and
  `--help-all` are the exception: they are read wherever they are written.
- A token that is not a flag and is not consumed as an argument is treated as a
  subcommand name.
- **`--` ends the flags.** The words after it are the command's arguments as
  they are written — `app -- -5` gives `-5` to the argument — and none of them
  is a flag or a subcommand name, so a command cannot be given an argument
  after `--` and a subcommand too. One more word than the command declares is
  `ErrTooManyArgs`, after `--` as before it. If the command's last argument is
  an `arg.Remains`, everything after `--` is its instead, and no other argument
  is filled from there.

```
app --verbose deploy --force web
    \_______/        \_____/ \_/
     app's flag    deploy's   deploy's
                    flag       arg
```

## Subcommand lookup & categories

`Commands` is a slice with helpers:

- `Get(name)` — find by name or alias.
- `WithCategory(name, cmds...)` — tag commands with a category.
- `ByCategory()` — group for help/completion: the commands in no category
  first, then each category in the order its first command appears.

A command with more than a handful of commands below it is hard to read as one
list. Put them under a few headings — it is one call for each:

```go
Commands: xli.Commands{
	newCmdLogin(),
	newCmdVersion(),
}.WithCategory("Catalog",
	newCmdProduct(),
	newCmdPrice(),
).WithCategory("Orders",
	newCmdOrder(),
	newCmdRefund(),
),
```

```
Commands:
    login     sign in to the shop
    version   print the version

  Catalog:
    product   list and edit products
    price     set the price of a product

  Orders:
    order     list and inspect orders
    refund    pay an order back
```

Categories are headings in `--help` and in the generated documentation, and
groups in shell completion. A command can also say which it is in itself, with
its `Category` field — which is what `WithCategory` sets — so a constructor
shared by several trees may choose its own. Some things that make them read
well:

- Name a category for what its commands are about (`Catalog`, `Orders`), not
  for what they are (`Commands`, `Misc`).
- Leave the few commands everyone starts with in no category: they are listed
  first, above the headings.
- Keep a category to a screenful. A category of one command is a sign that it
  belongs with the uncategorized, or that there are too many categories.

`ExampleCommands_WithCategory` in the package documentation is the example
above, run.

A command with `Hidden: true` can still be run by name, but it is left out of its
parent's help, shell completion, and "did you mean" suggestions. This is useful
for internal or deprecated commands. `Commands.Visible()` / `Flags.Visible()`
return only the non-hidden entries.

Require a subcommand to be chosen with `xli.RequireSubcommand()`:

```go
Handler: xli.RequireSubcommand(),
```

## Tree navigation

Inside a handler the command is wired to its parent:

- `cmd.Parent()` / `cmd.HasParent()`
- `cmd.Root()` — the top-most command
- `cmd.Tree()` — root→leaf slice

The current frame chain is also available via `frm.From(ctx)` (and
`frm.HasSeq(f, "a", "b")` to test the command path).

> The parent links are established while the command runs, so `Parent()`/`Root()`
> are meaningful inside handlers. A command tree is meant to be run once
> (typically a process singleton); it is not safe to run the same tree
> concurrently or to reuse it across runs.

## IO

A command exposes IO helpers that default to the process streams:

```go
cmd.Print(...)   cmd.Printf(...)   cmd.Println(...)
cmd.Scan(...)    cmd.Scanf(...)    cmd.Scanln(...)
```

## Help

`--help` / `-h` print a generated message: name, usage line, description,
arguments, subcommands and flags grouped by category (with defaults and
`(required)` markers), and examples. `Synop` is shown as a `Description:`
section, and `Examples` as an `Examples:` section at the end. The layout is
built in and not overridable.

In a list, what the names are is in one column, as wide as the widest name of
its section; a name wider than 30 characters is a line of its own. `Synop` is
written as `Examples` is: the blank lines around it and the indentation its
lines share are dropped. A `Brief` of several lines is indented under its first.

### Colors

The help is colored when it is written to a terminal: headings bold, the names
of commands, flags and arguments cyan, defaults and comments dim, `(required)`
yellow. They are of the sixteen colors the terminal's theme sets.

| | |
| --- | --- |
| `NO_COLOR` set | never colored ([no-color.org](https://no-color.org)) |
| `FORCE_COLOR` or `CLICOLOR_FORCE` set, and not `0` | colored whatever the output is — for a pager (`app --help \| less -R`) or a CI that shows colors |
| `TERM=dumb`, or an AI agent runs the command | not colored |
| otherwise | colored if the output is a terminal |

Limits: on Windows it is colored only when forced, since a console there reads
the escapes only once it is told to; and the columns count characters, so a
name with wide (CJK) characters is not lined up exactly. Errors and what a
handler prints are not colored by xli.

`Examples` is written as one block. The blank lines around it and the
indentation its lines share are dropped, so a raw string can be indented with
the code around it:

```go
&xli.Command{
	Name: "deploy",
	Examples: `
		# Deploy the web service on port 9090.
		app deploy --port 9090 web
	`,
}
```

### Every command below: `--help-all`

`--help-all` prints the help of the command it is given to and then that of
every visible command below it, depth first and in the order the help lists
them, each after a `---` line. It is listed among the options of a command that
has commands below it, and on one that has none it is `--help`.

### When an AI agent runs the command

An agent learns a CLI from its help, and one `--help` per level is one call per
level. So when the environment says an agent runs the command, `--help` and
`-h` print what `--help-all` does, as long as that is no more than 16 KiB —
about four thousand tokens, which is all of the help of most command lines.
`--help-all` prints all of it whatever its length.

Past that, a tree of hundreds of commands would be more than an agent takes in
at once. Most of them are usually the same few verbs on a list of resources,
so they print the command's own help and a map of every command below it: the
ones with no commands below them share a line, and so do the ones whose
commands below have the same names, a choice of names in braces.

```
The 20 commands below ({a,b} is a or b):
    app {version,serve}
    app {user,team} {get,ls,add,erase}
    app role {get,ls,watch}
    app org member {add,erase}

Their help is more than an AI agent's --help prints at once. --help on one of
them prints its help with the commands below it; --help-all prints all of it
(22 KB).
```

The agent then asks the one it wants, and gets the commands below that one,
which usually fit. A map that does not fit beside the command's own help
either is left out, and the line says how many commands there are instead.

These variables say an agent runs the command:

| Variable | Set by |
| --- | --- |
| `AI_AGENT` | the one being agreed on ([agents.md#136](https://github.com/agentsmd/agents.md/issues/136)): Claude Code, GitHub Copilot, OpenCode and others |
| `CLAUDECODE` | Claude Code |
| `CODEX_CI`, `CODEX_SANDBOX`, `CODEX_THREAD_ID` | Codex |
| `CURSOR_AGENT` | Cursor |
| `GEMINI_CLI` | Gemini CLI |

An empty one says nothing. `XLI_AGENT`, read as a bool, decides instead of
them: `XLI_AGENT=0` says no agent runs the command, and `XLI_AGENT=1` says one
does.

## Generating documentation

`xli.WriteMarkdown(w, root)` writes a Markdown reference for the whole tree. Each
command gets a section with its usage line, description, tables of arguments and
options, examples, and a table of subcommands that link to their own sections.
`xli.WriteMan(w, root, 1)` writes the same content as one roff man page (section
1), with subcommands under `COMMANDS`. Hidden commands and flags are left out of
both.

A common setup is a hidden subcommand that you run at build time:

```go
&xli.Command{
	Name:   "gen-docs",
	Hidden: true,
	Handler: xli.OnRun(func(ctx context.Context, cmd *xli.Command, next xli.Next) error {
		return xli.WriteMarkdown(cmd, cmd.Root())
	}),
}
```

## Version

There is no built-in `--version`. Add your own — typically a `version`
subcommand:

```go
func newVersion() *xli.Command {
	return &xli.Command{
		Name:  "version",
		Brief: "print the version",
		Handler: xli.OnRun(func(ctx context.Context, cmd *xli.Command, next xli.Next) error {
			cmd.Println(buildVersion)
			return next(ctx)
		}),
	}
}
```

## Shell completion

Mount the completion command and source its script:

```go
Commands: xli.Commands{ xli.NewCmdCompletion() },
```

```sh
source <(app completion zsh)    # zsh  (~/.zshrc)
source <(app completion bash)   # bash (~/.bashrc)
app completion fish | source    # fish (~/.config/fish/config.fish)
```

See [completion.md](completion.md) for the completion model and the `tab.Tab`
sink, and [flags.md](flags.md) / [arguments.md](arguments.md) for providing
candidates for flag/argument values.
