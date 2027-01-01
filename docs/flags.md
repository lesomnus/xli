# Flags

Flags are the optional, named inputs of a command (`--name`, `-n`). They are
declared on `Command.Flags` and must appear **before** positional arguments.

```go
&xli.Command{
	Flags: flg.Flags{
		&flg.String{Name: "config", Alias: 'c', Brief: "path to the config file"},
		&flg.Switch{Name: "verbose", Alias: 'v'},
	},
}
```

## Built-in types

| Type | Go type | Notes |
| --- | --- | --- |
| `flg.String` | `string` | |
| `flg.Switch` | `bool` | value-less; `--flag` means `true`, `--flag=false` to unset |
| `flg.Int` `flg.Int32` `flg.Int64` | signed ints | |
| `flg.Uint` `flg.Uint32` `flg.Uint64` | unsigned ints | |
| `flg.Float32` `flg.Float64` | floats | |
| `flg.Duration` | `time.Duration` | accepts `1m30s`, `500ms`, … |
| `flg.Strings` | `[]string` | repeatable; each `--flag v` appends one value (see [Repeatable flags](#repeatable-flags)) |
| `flg.Choice` | `string` | one of a fixed set (see [Choices](#choices)) |

The scalar types are aliases of the generic `flg.Base[T, P]`; the repeatable
`flg.Strings` is an alias of `flg.Multi[T, P]`, which accumulates one value per
occurrence.

Every flag carries metadata:

```go
&flg.Int{
	Name:     "retries",
	Alias:    'r',
	Category: "network",     // grouping in help/completion
	Brief:    "retry count", // one-line help
	Synop:    "...",         // longer help
	Required: true,          // see "Required flags"
	Default:  &three,        // see "Defaults"
}
```

## Reading values: the default/parsed contract

A flag distinguishes the **default** (what you configured) from the **value**
(what the user actually passed):

- `Default *T` — the fallback. The framework never writes to it.
- `Value *T` — the parsed value; `nil` until the user provides the flag.

Read flags with the package helpers (a `*xli.Command` is a valid holder):

```go
// Did the user provide it? Returns the parsed value and ok=provided.
v, ok := flg.Get[string](cmd, "config")

// Effective value: parsed value, else the default, else panic.
cfg := flg.MustGet[string](cmd, "config")

// Write into a destination only if provided.
verbose := false
flg.VisitP(cmd, "verbose", &verbose)
```

| Accessor | Behavior |
| --- | --- |
| `flg.Get[T]` | `(value, true)` if the user provided the flag; otherwise `(zero, false)` |
| `flg.MustGet[T]` | provided value → default → panic |
| `flg.Visit[T]` / `flg.VisitP[T]` | invoke the visitor / write the pointer only if provided |
| `flg.Find[T]` / `flg.MustFind[T]` | like Get/MustGet, but search the parent chain too |
| `flg.Lookup[T]` / `flg.LookupP[T]` | like Visit/VisitP, but search the parent chain |

This makes "did the user set it?" unambiguous — important for layering CLI flags
over config files or environment variables:

```go
port := loadFromConfig()                 // start from config
if v, ok := flg.Get[int](cmd, "port"); ok {
	port = v                             // override only when the user passed --port
}
```

### Defaults

```go
def := "config.yaml"
&flg.String{Name: "config", Default: &def}
```

- `flg.Get` still reports `ok=false` when the flag is omitted.
- `flg.MustGet` returns the default when the flag is omitted.
- The default is shown in `--help` as `(default: …)`.

> Setting `Value` at construction time is not how you configure a default — use
> `Default`. `Value` is owned by the framework and holds the parsed result.

### Required flags

```go
&flg.String{Name: "token", Required: true}
```

If a required flag is absent, `Run` returns `ErrFlagRequired`. `--help` and shell
completion are exempt, so they keep working.

### Mutually exclusive flags

```go
&xli.Command{
	Flags: flg.Flags{
		&flg.Switch{Name: "json"},
		&flg.Switch{Name: "yaml"},
	},
	Exclusive: [][]string{{"json", "yaml"}},
}
```

`Command.Exclusive` lists groups of flag names, and at most one flag from each
group may be given. Otherwise `Run` returns `ErrFlagConflict`
(`app: flags cannot be used together: --json, --yaml`). As with required flags,
this is checked only when running, not for `--help` or completion.

### Hidden flags

```go
&flg.Switch{Name: "debug-dump", Hidden: true}
```

A hidden flag is still accepted on the command line. It is left out of `--help`,
shell completion, and "did you mean" suggestions. Use it for internal,
experimental, or deprecated flags.

## Switches and short flags

`flg.Switch` takes no value: `--verbose` sets it to `true`; `--verbose=false`
unsets it. A flag is treated as value-less when its parser reports `NoValue()`,
so custom no-value flags are possible (see below).

Short aliases use a single rune: `&flg.Switch{Name: "verbose", Alias: 'v'}`
enables `-v`. `-h` is help's, as `--help` and `--help-all` are: a flag that
declares one of them panics when the command is parsed.

Each flag is a word of its own. Short flags are not combined — `-vq` is
`ErrFlagCombined`, not `-v -q` — and a value is not attached to one: `-p8080` is
`ErrFlagCombined` too, and is written `-p=8080` or `-p 8080`.

## Values that start with `-`

A word that starts with `-` is a flag, so it is not taken as the value of the
flag before it: `--offset -1` is `ErrNoFlagValue`. Write the value with `=`:
`--offset=-1`, `--pattern=-foo`. This is the only way to give a flag such a
value, a negative number included. (An argument that starts with `-` is given
after `--`; see [arguments.md](arguments.md).)

## Repeatable flags

`flg.Strings` accumulates a value for every occurrence on the command line
instead of letting the last one win:

```go
Flags: flg.Flags{
	&flg.Strings{Name: "tag", Alias: 't', Brief: "labels to attach"},
},
```

```console
$ app --tag a --tag b -t c   # or --tag=a --tag=b
```

reads back as `[]string{"a", "b", "c"}`:

```go
tags, ok := flg.Get[[]string](cmd, "tag") // ok == user provided --tag at least once
all := flg.MustGet[[]string](cmd, "tag")  // provided values, else Default, else panic
```

`Default` and `Value` are plain `[]string` (a `nil` slice means "absent"), unlike
the scalar flags' `*T`. `Count()` reports the number of occurrences. It follows
the same default/parsed contract: `Get` reports only what the user provided;
`Default` is consulted only by `MustGet`.

`flg.Strings` is `flg.Multi[string, flg.StringParser]`; the generic
`flg.Multi[T, P]` can be aliased to other element types the same way
`arg.Rest` is (e.g. a repeatable int flag).

## Choices

`flg.Choice` restricts a string flag to a fixed set of values:

```go
&flg.Choice{Name: "format", Parser: flg.ChoiceParser{"json", "yaml"}}
```

- Any other value is rejected:
  `invalid value "jsno": must be one of "json", "yaml" (did you mean "json"?)`.
- Help shows the choices as the type: `--format json|yaml`.
- Shell completion offers the choices for `--format=` without a handler.

The choices are always offered. An `OnTab` handler on the same flag adds its
candidates to them rather than replacing them. For a repeatable choice, use
`flg.Multi[string, flg.ChoiceParser]`. Any custom
parser can offer completion candidates the same way by implementing
`Complete(t tab.Tab)`.

## Categories

Group flags under a heading in help and completion:

```go
Flags: flg.Flags{
	&flg.String{Name: "log-level"},
}.WithCategory("network",
	&flg.String{Name: "host"},
	&flg.Int{Name: "port"},
),
```

## Handlers

Attach a handler to react when a flag is parsed. It is called as the command
line is parsed, before any command's handler runs, and it is mode-aware like
command handlers (`flg.OnRun`, `flg.OnHelp`, `flg.OnTab`, …): it sees the mode
its command's handler will. `flg.OnRun` is called when the flag's command is
the one being run, `flg.OnRunPass` when it is on the way to a subcommand -- a
flag of the root, given before a subcommand -- and `flg.On(mode.Run, …)` in
either. Handlers compose with `flg.Wrap`:

```go
&flg.String{
	Name: "level",
	Handler: flg.OnRun(func(ctx context.Context, v string) error {
		return setLogLevel(v)
	}),
}
```

### Completion for flag values

Provide completion candidates for a flag's value with `flg.OnTab`:

```go
&flg.String{
	Name: "format",
	Handler: flg.OnTab[string](func(ctx context.Context, t tab.Tab) error {
		t.Value("json")
		t.Value("yaml")
		return nil
	}),
}
```

Candidates may be grouped with `t.Group("name")`, and `t.Files("*.go")` /
`t.Dirs()` delegate to the shell's path completion. Completion works for both
long (`--format=`) and short (`-f=`) forms. See [completion.md](completion.md).

## Custom flag types

Implement a `flg.Parser[T]` and use `flg.Base[T, P]`:

```go
type Parser[T any] interface {
	Parse(s string) (T, error)
	ToString(v T) string // used for the help default
	String() string      // the type name shown in help
}
```

To make a custom value-less flag (a switch), also implement `NoValue() bool`
returning `true` on the parser.
