// Package nbt implements Minecraft's Named Binary Tag (NBT) format
// for Java Edition (big-endian).
package nbt

import (
	"fmt"
	"strconv"
)

// Type is an NBT tag type identifier.
type Type byte

const (
	TypeEnd       Type = 0
	TypeByte      Type = 1
	TypeShort     Type = 2
	TypeInt       Type = 3
	TypeLong      Type = 4
	TypeFloat     Type = 5
	TypeDouble    Type = 6
	TypeByteArray Type = 7
	TypeString    Type = 8
	TypeList      Type = 9
	TypeCompound  Type = 10
	TypeIntArray  Type = 11
	TypeLongArray Type = 12
)

func (t Type) String() string {
	switch t {
	case TypeEnd:
		return "TAG_End"
	case TypeByte:
		return "TAG_Byte"
	case TypeShort:
		return "TAG_Short"
	case TypeInt:
		return "TAG_Int"
	case TypeLong:
		return "TAG_Long"
	case TypeFloat:
		return "TAG_Float"
	case TypeDouble:
		return "TAG_Double"
	case TypeByteArray:
		return "TAG_Byte_Array"
	case TypeString:
		return "TAG_String"
	case TypeList:
		return "TAG_List"
	case TypeCompound:
		return "TAG_Compound"
	case TypeIntArray:
		return "TAG_Int_Array"
	case TypeLongArray:
		return "TAG_Long_Array"
	default:
		return fmt.Sprintf("TAG_Unknown(%d)", t)
	}
}

// Tag is the interface implemented by all NBT tag values.
type Tag interface {
	Type() Type
}

// Byte is a TAG_Byte.
type Byte int8

func (Byte) Type() Type { return TypeByte }

// Short is a TAG_Short.
type Short int16

func (Short) Type() Type { return TypeShort }

// Int is a TAG_Int.
type Int int32

func (Int) Type() Type { return TypeInt }

// Long is a TAG_Long.
type Long int64

func (Long) Type() Type { return TypeLong }

// Float is a TAG_Float.
type Float float32

func (Float) Type() Type { return TypeFloat }

// Double is a TAG_Double.
type Double float64

func (Double) Type() Type { return TypeDouble }

// ByteArray is a TAG_Byte_Array.
type ByteArray []byte

func (ByteArray) Type() Type { return TypeByteArray }

// String is a TAG_String.
type String string

func (String) Type() Type { return TypeString }

// List is a TAG_List of homogeneous nameless tags.
type List struct {
	ElemType Type
	Values   []Tag
}

func (List) Type() Type { return TypeList }

// NewList creates a List from tags. All values must share the same type.
// An empty list has ElemType TypeEnd.
func NewList(values ...Tag) (List, error) {
	if len(values) == 0 {
		return List{ElemType: TypeEnd}, nil
	}
	t := values[0].Type()
	for i, v := range values[1:] {
		if v.Type() != t {
			return List{}, fmt.Errorf("nbt: list element %d has type %s, want %s", i+1, v.Type(), t)
		}
	}
	return List{ElemType: t, Values: values}, nil
}

// MustList is like NewList but panics on error.
func MustList(values ...Tag) List {
	l, err := NewList(values...)
	if err != nil {
		panic(err)
	}
	return l
}

// Compound is a TAG_Compound: a map of named tags.
type Compound map[string]Tag

func (Compound) Type() Type { return TypeCompound }

// Get returns the tag for name, or nil if absent.
func (c Compound) Get(name string) Tag {
	if c == nil {
		return nil
	}
	return c[name]
}

// Set stores a named tag and returns the compound for chaining.
func (c Compound) Set(name string, tag Tag) Compound {
	if c == nil {
		c = Compound{}
	}
	c[name] = tag
	return c
}

// GetByte returns a TAG_Byte value.
func (c Compound) GetByte(name string) (Byte, bool) {
	t, ok := c[name].(Byte)
	return t, ok
}

// GetShort returns a TAG_Short value.
func (c Compound) GetShort(name string) (Short, bool) {
	t, ok := c[name].(Short)
	return t, ok
}

// GetInt returns a TAG_Int value.
func (c Compound) GetInt(name string) (Int, bool) {
	t, ok := c[name].(Int)
	return t, ok
}

// GetLong returns a TAG_Long value.
func (c Compound) GetLong(name string) (Long, bool) {
	t, ok := c[name].(Long)
	return t, ok
}

// GetFloat returns a TAG_Float value.
func (c Compound) GetFloat(name string) (Float, bool) {
	t, ok := c[name].(Float)
	return t, ok
}

// GetDouble returns a TAG_Double value.
func (c Compound) GetDouble(name string) (Double, bool) {
	t, ok := c[name].(Double)
	return t, ok
}

// GetString returns a TAG_String value.
func (c Compound) GetString(name string) (String, bool) {
	t, ok := c[name].(String)
	return t, ok
}

// GetByteArray returns a TAG_Byte_Array value.
func (c Compound) GetByteArray(name string) (ByteArray, bool) {
	t, ok := c[name].(ByteArray)
	return t, ok
}

// GetIntArray returns a TAG_Int_Array value.
func (c Compound) GetIntArray(name string) (IntArray, bool) {
	t, ok := c[name].(IntArray)
	return t, ok
}

// GetLongArray returns a TAG_Long_Array value.
func (c Compound) GetLongArray(name string) (LongArray, bool) {
	t, ok := c[name].(LongArray)
	return t, ok
}

// GetList returns a TAG_List value.
func (c Compound) GetList(name string) (List, bool) {
	t, ok := c[name].(List)
	return t, ok
}

// GetCompound returns a TAG_Compound value.
func (c Compound) GetCompound(name string) (Compound, bool) {
	t, ok := c[name].(Compound)
	return t, ok
}

// IntArray is a TAG_Int_Array.
type IntArray []int32

func (IntArray) Type() Type { return TypeIntArray }

// LongArray is a TAG_Long_Array.
type LongArray []int64

func (LongArray) Type() Type { return TypeLongArray }

// NamedTag is a root-level named tag (typically a Compound).
type NamedTag struct {
	Name string
	Tag  Tag
}

func quoteSNBT(s string) string {
	needQuote := false
	for i, r := range s {
		if !(r == '_' || r == '-' || r == '.' || r == '+' ||
			(r >= '0' && r <= '9') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= 'a' && r <= 'z')) {
			needQuote = true
			break
		}
		if i == 0 && r >= '0' && r <= '9' {
			needQuote = true
			break
		}
	}
	if s == "" {
		needQuote = true
	}
	if !needQuote {
		return s
	}
	b := make([]byte, 0, len(s)+2)
	b = append(b, '"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', '"':
			b = append(b, '\\', c)
		case '\n':
			b = append(b, '\\', 'n')
		case '\r':
			b = append(b, '\\', 'r')
		case '\t':
			b = append(b, '\\', 't')
		default:
			b = append(b, c)
		}
	}
	b = append(b, '"')
	return string(b)
}

func formatFloat32(f float32) string {
	return strconv.FormatFloat(float64(f), 'g', -1, 32)
}

func formatFloat64(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}
