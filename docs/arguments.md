# Arguments

Arguments are the positional inputs of a command. They are declared on
`Command.Args` and must appear **after** any flags for that command.

```go
&xli.Command{
	Args: arg.Args{
		&arg.String{Name: "SRC"},
		&arg.String{Name: "DST"},
	},
}
```

By convention argument names are upper-case; the usage line renders them as
`<SRC>` (required), `[DST]` (optional), and `[NAME...]` (variadic).

## Built-in types

| Type | Go type |
| --- | --- |
| `arg.String` | `string` |
| `arg.Int` `arg.Int32` `arg.Int64` | signed ints |
| `arg.Uint` `arg.Uint32` `arg.Uint64` | unsigned ints |
| `arg.Float32` `arg.Float64` | floats |
| `arg.Duration` | `time.Duration` |
| `arg.Choice` | `string`, one of a fixed set |

Scalar types are aliases of `arg.Base[T, P]`.

`arg.Choice` accepts only the values listed in its parser. Other values are
rejected with a "did you mean" hint, and the choices are offered as shell
completion candidates without writing a handler:

```go
&arg.Choice{Name: "SHELL", Parser: arg.ChoiceParser{"bash", "zsh", "fish"}}
```

A variadic version is
`arg.Rest[string, arg.ChoiceParser]{Parser: arg.RestParser[string, arg.ChoiceParser]{Base: arg.ChoiceParser{...}}}`.

Variadic (collect the rest) types use `arg.Rest[T, P]`:

| Type | Collects |
| --- | --- |
| `arg.RestStrings` | `[]string` |
| `arg.RestInts` / `arg.RestInt32s` / `arg.RestInt64s` | `[]int…` |
| `arg.RestUints` / `arg.RestUint32s` / `arg.RestUint64s` | `[]uint…` |

`arg.Remains` (= `arg.Base[[]string, …]`) collects everything after a literal
`--` separator, and takes no word before it.

## Arguments that start with `-`

A word that starts with `-` is a flag, so `app -5` is an unknown flag rather
than the argument `-5`. Give it after `--`, which ends the flags: `app -- -5`,
`rm -- -file`. The words after `--` fill the command's arguments in order, as
the words before it do.

Two limits follow, and a value that needs neither is declared as a flag
(`--offset=-5`):

- No subcommand is looked for after `--`, so a command cannot take such an
  argument and go on to a subcommand.
- A command whose last argument is an `arg.Remains` gives everything after `--`
  to it, so its other arguments cannot start with `-`.

## Required, optional, variadic

```go
Args: arg.Args{
	&arg.String{Name: "SRC"},                  // required
	&arg.String{Name: "DST", Optional: true},  // optional
	&arg.RestStrings{Name: "MORE"},            // variadic (implies optional)
}
```

- A required argument that is missing makes `Run` return `ErrNeedArgs`.
- A word more than the command declares makes it return `ErrTooManyArgs`; only
  a variadic argument takes every word that is left.
- An argument's handler that returns an error refuses the value: `Run` returns
  it as a usage error, as it does a flag handler's.
- Optional arguments may be omitted.
- A `Rest`/`Remains` argument is always optional and must be last.

> A command cannot have both an optional argument and subcommands — the parser
> could not tell an argument from a subcommand name. This is enforced.

## Reading values: the default/parsed contract

Arguments follow the same contract as flags:

- `Default *T` — the fallback (meaningful for an optional argument); never written
  by the framework.
- `Value *T` — the parsed value; `nil` until provided.

```go
// (value, provided?)
v, ok := arg.Get[string](cmd, "DST")

// effective value: parsed → default → panic
dst := arg.MustGet[string](cmd, "DST")

// write only if provided
var out string
arg.VisitP(cmd, "DST", &out)
```

| Accessor | Behavior |
| --- | --- |
| `arg.Get[T]` | `(value, true)` if provided; otherwise `(zero, false)` |
| `arg.MustGet[T]` | provided value → default → panic |
| `arg.Visit[T]` / `arg.VisitP[T]` | invoke / write only if provided |

A variadic argument's `Get` returns `ok=true` once at least one value is parsed:

```go
vs, ok := arg.Get[[]string](cmd, "MORE")
```

### Defaults

```go
def := "out.txt"
&arg.String{Name: "DST", Optional: true, Default: &def}
```

`MustGet` returns the default when the argument is omitted, and the default is
shown in `--help`.

## Handlers

Attach a handler that runs when the argument is parsed. It sees the mode its
command's handler will, as a flag's handler does (see
[flags.md](flags.md#handlers)):

```go
&arg.String{
	Name: "PATH",
	Handler: arg.OnRun(func(ctx context.Context, v string) error {
		return validatePath(v)
	}),
}
```

### Completion for argument values

Provide candidates with `arg.OnTab`:

```go
&arg.RestStrings{
	Name: "FILE",
	Handler: arg.OnTab[[]string](func(ctx context.Context, t tab.Tab) error {
		t.Value("a.txt")
		t.Value("b.txt")
		return nil
	}),
}
```

Use `t.Group("name")` to group candidates, or `t.Files(pattern)` / `t.Dirs()`
for path completion. See [completion.md](completion.md).

## Custom argument types

Implement an `arg.Parser[T]` (it may consume more than one token) and use
`arg.Base[T, P]`:

```go
type Parser[T any] interface {
	Parse(rest []string) (value T, consumed int, err error)
	String() string
}
```

To reuse a `flg.Parser` (single-token) as an argument parser, wrap it with
`arg.Mono[T, P]`.
