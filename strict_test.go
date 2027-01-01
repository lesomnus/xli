package xli_test

import (
	"context"
	"errors"
	"testing"

	"github.com/lesomnus/xli"
	"github.com/lesomnus/xli/arg"
	"github.com/lesomnus/xli/flg"
	"github.com/lesomnus/xli/frm"
	"github.com/lesomnus/xli/internal/x"
	"github.com/lesomnus/xli/xlitest"
)

func TestShortFlagsAreNotCombined(t *testing.T) {
	mk := func() (*xli.Command, *flg.Switch, *flg.Switch, *flg.Int) {
		v := &flg.Switch{Name: "verbose", Alias: 'v'}
		q := &flg.Switch{Name: "quiet", Alias: 'q'}
		p := &flg.Int{Name: "port", Alias: 'p'}
		return &xli.Command{Name: "app", Flags: flg.Flags{v, q, p}}, v, q, p
	}

	t.Run("several in one word", x.F(func(x x.X) {
		c, v, q, _ := mk()
		err := c.Run(t.Context(), []string{"-vq"})
		x.True(errors.Is(err, xli.ErrFlagCombined))
		x.ErrorContains(err, "-vq")
		x.Equal(0, v.Count())
		x.Equal(0, q.Count())
	}))
	t.Run("value attached", x.F(func(x x.X) {
		c, _, _, p := mk()
		err := c.Run(t.Context(), []string{"-p8080", "9090"})
		x.True(errors.Is(err, xli.ErrFlagCombined))
		x.Equal(0, p.Count())
	}))
	t.Run("each a word of its own", x.F(func(x x.X) {
		c, v, q, _ := mk()
		err := c.Run(t.Context(), []string{"-v", "-q", "-p=8080"})
		x.NoError(err)
		x.Equal(1, v.Count())
		x.Equal(1, q.Count())
		x.Equal(8080, flg.MustGet[int](c, "port"))
	}))
}

func TestValueStartingWithDash(t *testing.T) {
	mk := func() (*xli.Command, *arg.Int) {
		n := &arg.Int{Name: "N"}
		return &xli.Command{
			Name:  "app",
			Flags: flg.Flags{&flg.Int{Name: "port", Alias: 'p'}},
			Args:  arg.Args{n},
		}, n
	}

	t.Run("flag value is written with =", x.F(func(x x.X) {
		c, _ := mk()
		err := c.Run(t.Context(), []string{"--port=-1", "0"})
		x.NoError(err)
		x.Equal(-1, flg.MustGet[int](c, "port"))
	}))
	t.Run("flag value as the next word is refused with how to write it", x.F(func(x x.X) {
		c, _ := mk()
		err := c.Run(t.Context(), []string{"--port", "-1", "0"})
		x.True(errors.Is(err, xli.ErrNoFlagValue))
		x.ErrorContains(err, `"--port=-1"`)
	}))
	t.Run("argument is refused before --", x.F(func(x x.X) {
		c, _ := mk()
		err := c.Run(t.Context(), []string{"-5"})
		x.True(errors.Is(err, xli.ErrUnknownFlag))
		x.ErrorContains(err, `after "--"`)

		c, _ = mk()
		err = c.Run(t.Context(), []string{"-10"})
		x.True(errors.Is(err, xli.ErrFlagCombined))
		x.ErrorContains(err, `after "--"`)
	}))
	t.Run("argument is given after --", x.F(func(x x.X) {
		c, n := mk()
		err := c.Run(t.Context(), []string{"--port=1", "--", "-5"})
		x.NoError(err)
		v, ok := n.Get()
		x.True(ok)
		x.Equal(-5, v)
	}))
}

func TestEndOfFlags(t *testing.T) {
	t.Run("words after it are arguments as written", x.F(func(x x.X) {
		a := &arg.String{Name: "A"}
		r := &arg.RestStrings{Name: "R"}
		c := &xli.Command{Name: "app", Flags: flg.Flags{&flg.Switch{Name: "v"}}, Args: arg.Args{a, r}}
		err := c.Run(t.Context(), []string{"a", "--", "--v", "-b", "--"})
		x.NoError(err)
		x.Equal("a", arg.MustGet[string](c, "A"))
		x.Equal([]string{"--v", "-b", "--"}, r.Value)
	}))
	t.Run("more than the command declares", x.F(func(x x.X) {
		c := &xli.Command{Name: "app"}
		err := c.Run(t.Context(), []string{"--", "extra"})
		x.True(errors.Is(err, xli.ErrTooManyArgs))
		x.ErrorContains(err, "extra")

		c = &xli.Command{Name: "app", Args: arg.Args{&arg.String{Name: "A"}}}
		err = c.Run(t.Context(), []string{"a", "--", "b"})
		x.True(errors.Is(err, xli.ErrTooManyArgs))
	}))
	t.Run("nothing after it", x.F(func(x x.X) {
		c := &xli.Command{Name: "app"}
		x.NoError(c.Run(t.Context(), []string{"--"}))

		c = &xli.Command{Name: "app", Args: arg.Args{&arg.String{Name: "A"}}}
		err := c.Run(t.Context(), []string{"--"})
		x.True(errors.Is(err, xli.ErrNeedArgs))
	}))
	t.Run("a subcommand is not looked for", x.F(func(x x.X) {
		ran := false
		c := &xli.Command{
			Name: "app",
			Commands: xli.Commands{{
				Name: "sub",
				Handler: xli.OnRun(func(ctx context.Context, cmd *xli.Command, next xli.Next) error {
					ran = true
					return next(ctx)
				}),
			}},
		}
		err := c.Run(t.Context(), []string{"--", "sub"})
		x.True(errors.Is(err, xli.ErrTooManyArgs))
		x.False(ran)
	}))
	t.Run("a Remains takes all of it and no argument before it is filled", x.F(func(x x.X) {
		p := &arg.String{Name: "POD"}
		r := &arg.Remains{Name: "CMD"}
		c := &xli.Command{Name: "exec", Args: arg.Args{p, r}}
		err := c.Run(t.Context(), []string{"--", "ls"})
		x.True(errors.Is(err, xli.ErrNeedArgs))
		x.ErrorContains(err, "POD")

		p = &arg.String{Name: "POD"}
		r = &arg.Remains{Name: "CMD"}
		c = &xli.Command{Name: "exec", Args: arg.Args{p, r}}
		err = c.Run(t.Context(), []string{"pod", "--", "ls", "-l"})
		x.NoError(err)
		x.Equal([]string{"ls", "-l"}, arg.MustGet[[]string](c, "CMD"))
	}))
	t.Run("a Remains takes no word before it", x.F(func(x x.X) {
		c := &xli.Command{Name: "exec", Args: arg.Args{&arg.String{Name: "POD"}, &arg.Remains{Name: "CMD"}}}
		err := c.Run(t.Context(), []string{"pod", "extra", "--", "ls"})
		x.True(errors.Is(err, xli.ErrTooManyArgs))
	}))
}

func TestTooManyArgsWithOptional(t *testing.T) {
	mk := func() *xli.Command {
		return &xli.Command{Name: "app", Args: arg.Args{
			&arg.String{Name: "A"},
			&arg.String{Name: "B", Optional: true},
		}}
	}
	t.Run("optional given or not", x.F(func(x x.X) {
		x.NoError(mk().Run(t.Context(), []string{"1"}))
		x.NoError(mk().Run(t.Context(), []string{"1", "2"}))
	}))
	t.Run("one more", x.F(func(x x.X) {
		err := mk().Run(t.Context(), []string{"1", "2", "3"})
		x.True(errors.Is(err, xli.ErrTooManyArgs))
		x.ErrorContains(err, "3")
	}))
	t.Run("variadic takes the rest", x.F(func(x x.X) {
		r := &arg.RestStrings{Name: "R"}
		c := &xli.Command{Name: "app", Args: arg.Args{&arg.String{Name: "A"}, r}}
		x.NoError(c.Run(t.Context(), []string{"1", "2", "3", "4"}))
		x.Equal([]string{"2", "3", "4"}, r.Value)
	}))
}

func TestArgHandlerError(t *testing.T) {
	refused := errors.New("refused")
	t.Run("of an argument", x.F(func(x x.X) {
		c := &xli.Command{Name: "app", Args: arg.Args{&arg.String{
			Name:    "A",
			Handler: arg.Handle(func(ctx context.Context, v string) error { return refused }),
		}}}
		err := c.Run(t.Context(), []string{"x"})
		x.True(errors.Is(err, refused))
		var ue *xli.UsageError
		x.True(errors.As(err, &ue))
	}))
	t.Run("of a variadic argument", x.F(func(x x.X) {
		c := &xli.Command{Name: "app", Args: arg.Args{&arg.RestStrings{
			Name:    "A",
			Handler: arg.Handle(func(ctx context.Context, v []string) error { return refused }),
		}}}
		err := c.Run(t.Context(), []string{"x", "y"})
		x.True(errors.Is(err, refused))
	}))
}

func TestFirstFrameHasNoPrev(t *testing.T) {
	t.Run("Prev of the root's frame is nil", x.F(func(x x.X) {
		called := false
		c := &xli.Command{
			Name: "app",
			Commands: xli.Commands{{
				Name: "sub",
				Handler: xli.OnRun(func(ctx context.Context, cmd *xli.Command, next xli.Next) error {
					called = true
					f := frm.From(ctx)
					x.Equal("sub", f.Cmd().GetName())
					x.Equal("app", f.Prev().Cmd().GetName())
					x.True(f.Prev().Prev() == nil)
					return next(ctx)
				}),
			}},
		}
		x.NoError(c.Run(t.Context(), []string{"sub"}))
		x.True(called)
	}))
}

func TestHelpAfterArgument(t *testing.T) {
	mk := func() *xli.Command {
		return &xli.Command{Name: "app", Flags: flg.Flags{&flg.Switch{Name: "v"}}, Args: arg.Args{&arg.String{Name: "FILE"}}}
	}
	for _, h := range []string{"--help", "-h", "--help-all"} {
		t.Run(h, x.F(func(x x.X) {
			r := xlitest.Run(t, mk(), "file", h)
			x.NoError(r.Err)
			x.Contains(r.Stdout, "Usage:")
		}))
	}
	t.Run("another flag is still refused", x.F(func(x x.X) {
		err := mk().Run(t.Context(), []string{"file", "--v"})
		x.True(errors.Is(err, xli.ErrFlagAfterArg))
	}))
}

func TestReservedFlags(t *testing.T) {
	for name, f := range map[string]flg.Flag{
		"alias h":       &flg.String{Name: "host", Alias: 'h'},
		"name help":     &flg.Switch{Name: "help"},
		"name help-all": &flg.Switch{Name: "help-all"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected a panic")
				}
			}()
			c := &xli.Command{Name: "app", Flags: flg.Flags{f}}
			c.Run(t.Context(), nil)
		})
	}
}
