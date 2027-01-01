package arg_test

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"testing"

	"github.com/lesomnus/xli/arg"
	"github.com/lesomnus/xli/internal/x"
)

func TestIntArgParser(t *testing.T) {
	t.Run("Int", x.F(func(x x.X) {
		p := arg.Int{}.Parser
		x.Equal("int", p.String())

		v, n, err := p.Parse([]string{"42"})
		x.NoError(err)
		x.Equal(1, n)
		x.Equal(int(42), v)

		v, n, err = p.Parse([]string{"-42"})
		x.NoError(err)
		x.Equal(1, n)
		x.Equal(int(-42), v)

		_, _, err = p.Parse([]string{"notnum"})
		x.NotNil(err)
	}))
	t.Run("Int32", x.F(func(x x.X) {
		p := arg.Int32{}.Parser
		x.Equal("int32", p.String())

		v, n, err := p.Parse([]string{"42"})
		x.NoError(err)
		x.Equal(1, n)
		x.Equal(int32(42), v)

		v, n, err = p.Parse([]string{"-42"})
		x.NoError(err)
		x.Equal(1, n)
		x.Equal(int32(-42), v)

		_, _, err = p.Parse([]string{"notnum"})
		x.NotNil(err)

		_, _, err = p.Parse([]string{"9999999999999"})
		x.NotNil(err)
	}))
	t.Run("Int64", x.F(func(x x.X) {
		p := arg.Int64{}.Parser
		x.Equal("int64", p.String())

		v, n, err := p.Parse([]string{"42"})
		x.NoError(err)
		x.Equal(1, n)
		x.Equal(int64(42), v)

		v, n, err = p.Parse([]string{"-42"})
		x.NoError(err)
		x.Equal(1, n)
		x.Equal(int64(-42), v)

		_, _, err = p.Parse([]string{"notnum"})
		x.NotNil(err)
	}))
	t.Run("Uint", x.F(func(x x.X) {
		p := arg.Uint{}.Parser
		x.Equal("uint", p.String())

		v, n, err := p.Parse([]string{"42"})
		x.NoError(err)
		x.Equal(1, n)
		x.Equal(uint(42), v)

		_, _, err = p.Parse([]string{"notnum"})
		x.NotNil(err)
	}))
	t.Run("Uint32", x.F(func(x x.X) {
		p := arg.Uint32{}.Parser
		x.Equal("uint32", p.String())

		v, n, err := p.Parse([]string{"42"})
		x.NoError(err)
		x.Equal(1, n)
		x.Equal(uint32(42), v)

		_, _, err = p.Parse([]string{"notnum"})
		x.NotNil(err)

		_, _, err = p.Parse([]string{"9999999999999"})
		x.NotNil(err)
	}))
	t.Run("Uint64", x.F(func(x x.X) {
		p := arg.Uint64{}.Parser
		x.Equal("uint64", p.String())

		v, n, err := p.Parse([]string{"42"})
		x.NoError(err)
		x.Equal(1, n)
		x.Equal(uint64(42), v)

		_, _, err = p.Parse([]string{"notnum"})
		x.NotNil(err)
	}))
}

// int and uint are as wide as the platform makes them, and a value one past
// what they hold is refused rather than cut down to what fits. On a platform
// where they are 32 bits wide that value fits 64 bits.
func TestIntArgOutOfRange(t *testing.T) {
	t.Run("Int", x.F(func(x x.X) {
		p := arg.Int{}.Parser
		v, _, err := p.Parse([]string{strconv.FormatInt(math.MaxInt, 10)})
		x.NoError(err)
		x.Equal(math.MaxInt, v)

		_, _, err = p.Parse([]string{strconv.FormatUint(uint64(math.MaxInt)+1, 10)})
		x.True(errors.Is(err, strconv.ErrRange))

		_, _, err = p.Parse([]string{"-" + strconv.FormatUint(uint64(math.MaxInt)+2, 10)})
		x.True(errors.Is(err, strconv.ErrRange))
	}))
	t.Run("Uint", x.F(func(x x.X) {
		p := arg.Uint{}.Parser
		v, _, err := p.Parse([]string{strconv.FormatUint(math.MaxUint, 10)})
		x.NoError(err)
		x.Equal(uint(math.MaxUint), v)

		over := new(big.Int).Add(new(big.Int).SetUint64(math.MaxUint), big.NewInt(1))
		_, _, err = p.Parse([]string{over.String()})
		x.True(errors.Is(err, strconv.ErrRange))
	}))
}
