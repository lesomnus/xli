package xli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lesomnus/xli"
	"github.com/lesomnus/xli/flg"
	"github.com/lesomnus/xli/internal/x"
)

func TestHelpLayout(t *testing.T) {
	t.Run("commands in no category are first wherever they are declared", x.F(func(x x.X) {
		c := &xli.Command{Name: "app", Commands: xli.Commands{}.
			WithCategory("Data", &xli.Command{Name: "dump"}).
			WithCategory("", &xli.Command{Name: "version"}).
			WithCategory("Net", &xli.Command{Name: "ping"})}

		names := []string{}
		for _, g := range c.Commands.ByCategory() {
			names = append(names, g[0].Category+"/"+g[0].Name)
		}
		x.Equal([]string{"/version", "Data/dump", "Net/ping"}, names)

		h := xli.HelpOf(c, false)
		x.Contains(h, "Commands:\n    version\n\n  Data:\n    dump\n\n  Net:\n    ping\n")
	}))
	t.Run("flags in no category are first, after help's", x.F(func(x x.X) {
		fs := flg.Flags{}.
			WithCategory("Out", &flg.String{Name: "format"}).
			WithCategory("", &flg.Switch{Name: "verbose", Alias: 'v'})
		x.Equal("verbose", fs.ByCategory()[0][0].Info().Name)

		h := xli.HelpOf(&xli.Command{Name: "app", Flags: fs}, false)
		x.Contains(h, "Options:\n    -h, --help            show help\n    -v, --verbose\n\n  Out:\n        --format string\n")
	}))
	t.Run("what the names are is in one column", x.F(func(x x.X) {
		c := &xli.Command{Name: "app", Commands: xli.Commands{
			{Name: "a", Brief: "short"},
			{Name: "longer-name", Aliases: []string{"ln"}, Brief: "long"},
		}}
		h := xli.HelpOf(c, false)
		x.Contains(h, "    a                 short\n    longer-name, ln   long\n")
	}))
	t.Run("a name too wide for the column is a line of its own", x.F(func(x x.X) {
		wide := strings.Repeat("w", 40)
		c := &xli.Command{Name: "app", Flags: flg.Flags{
			&flg.String{Name: "a", Brief: "short"},
			&flg.String{Name: wide, Brief: "wide"},
		}}
		h := xli.HelpOf(c, false)
		x.Contains(h, "        --a string   short\n")
		x.Contains(h, "        --"+wide+" string\n"+strings.Repeat(" ", 4+len("    --a string")+3)+"wide\n")
	}))
	t.Run("lines of a description and of a brief are indented alike", x.F(func(x x.X) {
		c := &xli.Command{
			Name:  "app",
			Synop: "\n\t\tone\n\t\t  two\n\n\t\tthree\n\t",
			Flags: flg.Flags{&flg.String{Name: "a", Brief: "first\nsecond", Required: true}},
		}
		h := xli.HelpOf(c, false)
		x.Contains(h, "Description:\n    one\n      two\n\n    three\n")
		x.Contains(h, "        --a string   first\n                     second (required)\n")
	}))
	t.Run("no line ends with a space", x.F(func(x x.X) {
		c := &xli.Command{Name: "app", Commands: xli.Commands{{Name: "a"}, {Name: "bb", Brief: "b"}}}
		for _, l := range strings.Split(xli.HelpOf(c, false), "\n") {
			x.Equal(strings.TrimRight(l, " "), l)
		}
	}))
}

func TestHelpColor(t *testing.T) {
	newCmd := func() *xli.Command {
		v := "x"
		return &xli.Command{
			Name:     "app",
			Flags:    flg.Flags{&flg.String{Name: "name", Brief: "a name", Default: &v, Required: true}},
			Commands: xli.Commands{}.WithCategory("Data", &xli.Command{Name: "dump", Brief: "dump it"}),
			Examples: "# dump it\napp dump",
		}
	}

	t.Run("colors what is a heading, what is typed and what is a note", x.F(func(x x.X) {
		h := xli.HelpOf(newCmd(), true)
		x.Contains(h, "\x1b[1mCommands:\x1b[0m\n")
		x.Contains(h, "  \x1b[1mData:\x1b[0m\n")
		x.Contains(h, "    \x1b[36mdump\x1b[0m   dump it\n")
		x.Contains(h, "\x1b[36m    --name\x1b[0m string   a name \x1b[33m(required)\x1b[0m \x1b[2m(default: \"x\")\x1b[0m\n")
		x.Contains(h, "    \x1b[2m# dump it\x1b[0m\n    app dump\n")
	}))
	t.Run("is the same text without them", x.F(func(x x.X) {
		plain := xli.HelpOf(newCmd(), false)
		x.NotContains(plain, "\x1b")

		h := xli.HelpOf(newCmd(), true)
		for _, code := range []string{"\x1b[0m", "\x1b[1m", "\x1b[2m", "\x1b[33m", "\x1b[36m"} {
			h = strings.ReplaceAll(h, code, "")
		}
		x.Equal(plain, h)
	}))
	t.Run("what is not a terminal is not colored, unless it is said to be", x.F(func(x x.X) {
		b := &bytes.Buffer{}
		x.False(xli.ColorOf(b))

		for _, k := range []string{"FORCE_COLOR", "CLICOLOR_FORCE"} {
			t.Setenv(k, "1")
			x.True(xli.ColorOf(b), k)
			t.Setenv(k, "0")
			x.False(xli.ColorOf(b), k+"=0")
			t.Setenv(k, "")
		}

		t.Setenv("FORCE_COLOR", "1")
		t.Setenv("NO_COLOR", "1")
		x.False(xli.ColorOf(b), "NO_COLOR is the last word")
	}))
	t.Run("the help of a run is not colored into a buffer", x.F(func(x x.X) {
		b := &bytes.Buffer{}
		c := newCmd()
		c.Writer = b
		x.NoError(c.Run(t.Context(), []string{"--help"}))
		x.NotContains(b.String(), "\x1b")
		x.Equal(xli.HelpOf(newCmd(), false), b.String())
	}))
}
