# xli

> Build your CLI like a middleware.

`xli` is a small, opinionated CLI framework for Go. Commands form a tree, each
command is a middleware that decides whether to descend into its subcommand,
and context is nested as you go down the tree.

> **Status:** pre-1.0, API not yet frozen. See [ROADMAP.md](ROADMAP.md) for the
> path to a stable release.

## Features

- **Middleware handlers** — every command receives a `next` function and chooses
  if/when to invoke its subcommand, so cross-cutting setup (auth, config, tracing)
  lives in parent commands.
- **Nested context** — each subcommand nests `context.Context`; values flow down
  the tree.
- **Strict flag/arg positioning** — a command owns only its own flags and args;
  flags must come before args. This keeps parsing unambiguous across deep trees.
- **Typed flags and arguments** — `string`, `bool` (switch), `int`/`uint`
  families, `float32`/`float64`, `time.Duration`, and choices (enums), plus
  variadic arguments and repeatable (`[]string`) flags.
- **Defaults, required & mutually exclusive flags** — a clear contract between
  the configured default and the value the user actually provided.
- **Helpful errors** — usage errors name the command they occurred on and
  suggest close matches ("did you mean …?").
- **Generated help**, **shell completion** (zsh, bash, fish), and **Markdown /
  man page** generation. Commands and flags can be hidden from all three.
- **Categories** — commands and flags are put under headings of your own, in
  help and in completion. Help lines its columns up and is colored on a
  terminal.
- **Help an AI agent reads in one call** — `--help-all` prints the help of every
  command below as well, and an agent gets it from `--help` when it fits.
- **Configuration (optional)** — the `cfg` module loads your own struct from a
  YAML file, the environment and bound flags, records where every value came
  from, re-reads rotated secret files and reloads the file
  ([cfg/DESIGN.md](cfg/DESIGN.md)).
- **Testing helpers** — the `xlitest` package runs a command against in-memory
  IO and decodes completion output, so tests assert on results, not wiring.

## Install

```sh
go get github.com/lesomnus/xli
```

Requires Go 1.24+.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/lesomnus/xli"
	"github.com/lesomnus/xli/arg"
	"github.com/lesomnus/xli/flg"
)

func main() {
	greeting := "Hello"
	cmd := &xli.Command{
		Name:  "greet",
		Brief: "greet someone",
		Flags: flg.Flags{
			&flg.String{Name: "greeting", Alias: 'g', Brief: "the greeting to use", Default: &greeting},
		},
		Args: arg.Args{
			&arg.String{Name: "NAME", Brief: "who to greet"},
		},
		Handler: xli.OnRun(func(ctx context.Context, cmd *xli.Command, next xli.Next) error {
			g := flg.MustGet[string](cmd, "greeting")
			name := arg.MustGet[string](cmd, "NAME")
			cmd.Printf("%s, %s!\n", g, name)
			return next(ctx)
		}),
	}

	if err := cmd.Run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

```console
$ greet World
Hello, World!
$ greet --greeting=Hi World
Hi, World!
$ greet --help
```

## Documentation

- [docs/commands.md](docs/commands.md) — the command tree, middleware handlers,
  execution modes, strict positioning, and completion.
- [docs/flags.md](docs/flags.md) — flag types, the default/parsed contract,
  required flags, categories, and value completion.
- [docs/arguments.md](docs/arguments.md) — positional/variadic arguments, the
  default/parsed contract, and value completion.
- [docs/completion.md](docs/completion.md) — shell completion: setup, the
  `tab.Tab` sink (values, descriptions, groups, file/dir completion), and
  `OnTab` handlers.
- [docs/testing.md](docs/testing.md) — testing your commands with the
  `xlitest` package: running, asserting output/errors/parsed values, stdin, and
  decoding shell completion.
- [cfg/DESIGN.md](cfg/DESIGN.md) — the optional configuration module
  (`github.com/lesomnus/xli/cfg`): layers and precedence, names, references and
  secrets, binding flags, origins, validation and reload.

## Concepts

### Handlers are middleware

A `Handler` receives the command and a `next` function. To run a subcommand you
must call `next(ctx)`; this is what makes parent commands behave like middleware.

```go
root := &xli.Command{
	Name: "app",
	// Runs while passing through `app` on the way to a subcommand.
	Handler: xli.OnRunPass(func(ctx context.Context, cmd *xli.Command, next xli.Next) error {
		ctx = withConfig(ctx) // set up shared state...
		return next(ctx)      // ...then descend into the subcommand.
	}),
	Commands: xli.Commands{
		subCmd(),
	},
}
```

Compose handlers with `xli.Chain(...)`.

### Execution modes

The same command tree is walked for different purposes. Handlers are gated on the
mode so you only do work when it is relevant:

| Helper | Runs when |
| --- | --- |
| `OnRun` | executing this command as the target |
| `OnRunPass` | passing through on the way to a subcommand |
| `OnHelp` | rendering `--help` |
| `OnTab` | producing shell completions |

There are matching helpers in the `flg` and `arg` packages for flag/argument
handlers (e.g. `flg.OnTab` to provide completion candidates for a flag value,
optionally grouped with `tab.Group`).

### Flags and arguments

Declare typed flags and positional arguments; read them back with `Get`/`MustGet`
(or `VisitP`, `Find` for the parent chain).

```go
Flags: flg.Flags{
	&flg.Switch{Name: "verbose", Alias: 'v'},
	&flg.Int{Name: "retries", Default: &three},
	&flg.String{Name: "token", Required: true},
},
Args: arg.Args{
	&arg.String{Name: "SRC"},
	&arg.RestStrings{Name: "DST"}, // variadic
},
```

**Default vs. provided value.** `Default` is the configured fallback and is never
modified by the framework; `Value` holds what the user actually passed.

- `Get` / `VisitP` / `Find` report whether the user *provided* the flag.
- `MustGet` / `MustFind` return the provided value, else the default, else panic.

```go
if v, ok := flg.Get[string](cmd, "token"); ok {
	// the user explicitly passed --token
}
token := flg.MustGet[string](cmd, "token") // provided value or default
```

A `Required` flag that is absent makes `Run` return `ErrFlagRequired` (help and
completion are exempt).

### Categories

A command with more than a handful of commands below it is hard to read as one
list. Put them under a few headings with `WithCategory`; those left without one
are listed first:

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

```console
$ shop --help
Name:
    shop - run a small shop

Usage:
    shop [command]

Commands:
    login     sign in to the shop
    version   print the version

  Catalog:
    product   list and edit products
    price     set the price of a product

  Orders:
    order     list and inspect orders
    refund    pay an order back

Options:
    -h, --help       show help
        --help-all   show help of every command below too
```

Shell completion groups them the same way, and `flg.Flags` has a `WithCategory`
of its own for a command with many flags.

### Help and completion

`--help` / `-h` render a generated help message (usage line, arguments, flags
with defaults, subcommands grouped by category, and the command's `Examples`).
On a terminal it is colored: headings bold, what is typed in cyan, defaults
dim. `NO_COLOR` turns that off and `FORCE_COLOR` (or `CLICOLOR_FORCE`) on,
where the output is not a terminal.
`--help-all` prints it for every command below as well, and so does `--help`
when an AI agent runs the command and it is not too long (see below).

Add shell completion by mounting the completion command and sourcing its script:

```go
Commands: xli.Commands{
	xli.NewCmdCompletion(),
},
```

```sh
source <(app completion zsh)    # zsh  (~/.zshrc)
source <(app completion bash)   # bash (~/.bashrc)
app completion fish | source    # fish (~/.config/fish/config.fish)
```

### By design

Five things are deliberate, and each is a surprise if it is not known:

- **`next` is yours to call.** `Run` does not run a subcommand on a handler's
  behalf: a handler that returns without calling `next(ctx)` ends the run there.
  A command with no handler calls `next`.
- **Positions are strict.** A command's flags and arguments are its own, and its
  flags come before its arguments. In `app --verbose deploy --force web`,
  `--verbose` is `app`'s and `--force` and `web` are `deploy`'s;
  `app deploy web --force` is `ErrFlagAfterArg`. Each flag is a word of its
  own: `-vq` and `-p8080` are `ErrFlagCombined`. A value that starts with `-`
  is written `--offset=-1`, and an argument that does is given after `--`.
- **A tree is run once.** `Run` writes into the tree: the values it parses, each
  command's parent, and the IO a subcommand inherits. Build the tree once per
  process; a test that runs two command lines builds two trees.
- **A flag's handler runs while the line is parsed**, before any command's
  handler, in the mode its command's handler will see: `flg.OnRun` for a flag of
  the command being run, `flg.OnRunPass` for one of a command on the way to it.
- **An AI agent gets more from `--help`.** When the environment says an agent
  runs the command — `AI_AGENT`, or an agent's own variable such as
  `CLAUDECODE`, `CODEX_CI` or `GEMINI_CLI` — `--help` and `-h` print what
  `--help-all` does, the help of every command below too, so that an agent
  learns a tree in one call rather than one per level. When that is more than
  16 KiB, they print the command's own help and a map of every command below
  it, with commands whose commands below have the same names on one line
  (`app {user,team} {get,ls}`). `XLI_AGENT=0` says no agent runs the command,
  and `XLI_AGENT=1` says one does.

## License

See the repository for license details.
