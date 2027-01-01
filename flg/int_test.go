package flg_test

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"testing"

	"github.com/lesomnus/xli/flg"
	"github.com/lesomnus/xli/internal/x"
)

func TestInt(t *testing.T) {
	t.Run("int", x.F(func(x x.X) {
		p := flg.Int{}.Parser
		v, err := p.Parse("-42")
		x.NoError(err)
		x.Equal(-42, v)

		s := p.ToString(v)
		x.Equal("-42", s)
	}))
	t.Run("int32", x.F(func(x x.X) {
		p := flg.Int32{}.Parser
		v, err := p.Parse("-42")
		x.NoError(err)
		x.Equal(int32(-42), v)

		s := p.ToString(v)
		x.Equal("-42", s)
	}))
	t.Run("int64", x.F(func(x x.X) {
		p := flg.Int64{}.Parser
		v, err := p.Parse("-42")
		x.NoError(err)
		x.Equal(int64(-42), v)

		s := p.ToString(v)
		x.Equal("-42", s)
	}))
}

func TestUint(t *testing.T) {
	t.Run("uint", x.F(func(x x.X) {
		p := flg.Uint{}.Parser
		v, err := p.Parse("42")
		x.NoError(err)
		x.Equal(uint(42), v)

		s := p.ToString(v)
		x.Equal("42", s)
	}))
	t.Run("uint32", x.F(func(x x.X) {
		p := flg.Uint32{}.Parser
		v, err := p.Parse("42")
		x.NoError(err)
		x.Equal(uint32(42), v)

		s := p.ToString(v)
		x.Equal("42", s)
	}))
	t.Run("uint64", x.F(func(x x.X) {
		p := flg.Uint64{}.Parser
		v, err := p.Parse("42")
		x.NoError(err)
		x.Equal(uint64(42), v)

		s := p.ToString(v)
		x.Equal("42", s)
	}))
}

// int and uint are as wide as the platform makes them, and a value one past
// what they hold is refused rather than cut down to what fits. On a platform
// where they are 32 bits wide that value fits 64 bits.
func TestIntOutOfRange(t *testing.T) {
	t.Run("int", x.F(func(x x.X) {
		p := flg.Int{}.Parser
		v, err := p.Parse(strconv.FormatInt(math.MaxInt, 10))
		x.NoError(err)
		x.Equal(math.MaxInt, v)

		_, err = p.Parse(strconv.FormatUint(uint64(math.MaxInt)+1, 10))
		x.True(errors.Is(err, strconv.ErrRange))

		_, err = p.Parse("-" + strconv.FormatUint(uint64(math.MaxInt)+2, 10))
		x.True(errors.Is(err, strconv.ErrRange))
	}))
	t.Run("uint", x.F(func(x x.X) {
		p := flg.Uint{}.Parser
		v, err := p.Parse(strconv.FormatUint(math.MaxUint, 10))
		x.NoError(err)
		x.Equal(uint(math.MaxUint), v)

		over := new(big.Int).Add(new(big.Int).SetUint64(math.MaxUint), big.NewInt(1))
		_, err = p.Parse(over.String())
		x.True(errors.Is(err, strconv.ErrRange))
	}))
}
