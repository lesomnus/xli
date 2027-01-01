package flg

import (
	"fmt"
	"strconv"

	"golang.org/x/exp/constraints"
)

// Int is a flag that takes an int; Int32, Int64, Uint, Uint32 and Uint64
// are the others of the family.
type Int = Base[int, IntParser]
type Int32 = Base[int32, Int32Parser]
type Int64 = Base[int64, Int64Parser]

type Uint = Base[uint, UintParser]
type Uint32 = Base[uint32, Uint32Parser]
type Uint64 = Base[uint64, Uint64Parser]

type intParserBase[T constraints.Integer] struct{}

func (intParserBase[T]) ToString(v T) string {
	return fmt.Sprintf("%d", v)
}

func (intParserBase[T]) String() string {
	return fmt.Sprintf("%T", *new(T))
}

// IntParser reads a decimal int; the other integer parsers read their
// types the same way, refusing a value out of their range.
type IntParser struct{ intParserBase[int] }

func (IntParser) Parse(s string) (int, error) {
	v, err := strconv.ParseInt(s, 10, strconv.IntSize)
	return int(v), err
}

type Int32Parser struct{ intParserBase[int32] }

func (Int32Parser) Parse(s string) (int32, error) {
	v, err := strconv.ParseInt(s, 10, 32)
	return int32(v), err
}

type Int64Parser struct{ intParserBase[int64] }

func (Int64Parser) Parse(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

type UintParser struct{ intParserBase[uint] }

func (UintParser) Parse(s string) (uint, error) {
	v, err := strconv.ParseUint(s, 10, strconv.IntSize)
	return uint(v), err
}

type Uint32Parser struct{ intParserBase[uint32] }

func (Uint32Parser) Parse(s string) (uint32, error) {
	v, err := strconv.ParseUint(s, 10, 32)
	return uint32(v), err
}

type Uint64Parser struct{ intParserBase[uint64] }

func (Uint64Parser) Parse(s string) (uint64, error) {
	return strconv.ParseUint(s, 10, 64)
}
