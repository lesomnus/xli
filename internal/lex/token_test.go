package lex_test

import (
	"testing"

	"github.com/lesomnus/xli/internal/lex"
	"github.com/lesomnus/xli/internal/x"
)

func TestFlagWithArg(t *testing.T) {
	t.Run("long with no arg", x.F(func(x x.X) {
		v := lex.Flag("--foo")
		v = v.WithArg("bar")
		x.Equal("--foo=bar", string(v))
	}))
	t.Run("long with arg", x.F(func(x x.X) {
		v := lex.Flag("--foo=baz")
		v = v.WithArg("bar")
		x.Equal("--foo=bar", string(v))
	}))
	t.Run("short with no arg", x.F(func(x x.X) {
		v := lex.Flag("-foo")
		v = v.WithArg("bar")
		x.Equal("-foo=bar", string(v))
	}))
	t.Run("short with arg", x.F(func(x x.X) {
		v := lex.Flag("-foo=baz")
		v = v.WithArg("bar")
		x.Equal("-foo=bar", string(v))
	}))
}

func TestFlagDegenerate(t *testing.T) {
	t.Run("all-dash flags have empty name and no arg", x.F(func(x x.X) {
		for _, s := range []string{"-", "--"} {
			v := lex.Flag(s)
			x.Equal("", v.Name())

			_, ok := v.Arg()
			x.False(ok)

			x.Equal(s, v.String())
			x.Equal(s+"=foo", string(v.WithArg("foo")))
		}
	}))
}
