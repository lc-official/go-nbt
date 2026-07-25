package nbt

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"sort"
)

const maxDepth = 512

// Encoder writes NBT tags to an underlying writer using Java Edition
// big-endian encoding.
type Encoder struct {
	w     io.Writer
	buf   [8]byte
	depth int
}

// NewEncoder returns a new Encoder that writes to w.
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{w: w}
}

// Encode writes a named root tag. name is the root compound name
// (often empty for network/disk formats that still include a name).
func (e *Encoder) Encode(name string, tag Tag) error {
	e.depth = 0
	return e.writeNamed(name, tag)
}

// EncodeNetwork writes a root tag without a name (Java Edition network
// NBT since 1.20.2).
func (e *Encoder) EncodeNetwork(tag Tag) error {
	e.depth = 0
	if err := e.writeByte(byte(tag.Type())); err != nil {
		return err
	}
	return e.writePayload(tag)
}

func (e *Encoder) writeNamed(name string, tag Tag) error {
	if tag == nil {
		return fmt.Errorf("nbt: cannot encode nil tag")
	}
	if err := e.writeByte(byte(tag.Type())); err != nil {
		return err
	}
	if err := e.writeString(name); err != nil {
		return err
	}
	return e.writePayload(tag)
}

func (e *Encoder) writePayload(tag Tag) error {
	switch v := tag.(type) {
	case Byte:
		return e.writeByte(byte(v))
	case Short:
		return e.writeUint16(uint16(v))
	case Int:
		return e.writeUint32(uint32(v))
	case Long:
		return e.writeUint64(uint64(v))
	case Float:
		return e.writeUint32(math.Float32bits(float32(v)))
	case Double:
		return e.writeUint64(math.Float64bits(float64(v)))
	case ByteArray:
		if err := e.writeUint32(uint32(len(v))); err != nil {
			return err
		}
		_, err := e.w.Write(v)
		return err
	case String:
		return e.writeString(string(v))
	case List:
		return e.writeList(v)
	case Compound:
		return e.writeCompound(v)
	case IntArray:
		if err := e.writeUint32(uint32(len(v))); err != nil {
			return err
		}
		for _, n := range v {
			if err := e.writeUint32(uint32(n)); err != nil {
				return err
			}
		}
		return nil
	case LongArray:
		if err := e.writeUint32(uint32(len(v))); err != nil {
			return err
		}
		for _, n := range v {
			if err := e.writeUint64(uint64(n)); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("nbt: unsupported tag type %T", tag)
	}
}

func (e *Encoder) writeList(l List) error {
	e.depth++
	if e.depth > maxDepth {
		return fmt.Errorf("nbt: exceeded max nesting depth %d", maxDepth)
	}
	defer func() { e.depth-- }()

	elemType := l.ElemType
	if len(l.Values) == 0 {
		elemType = TypeEnd
	} else if elemType == TypeEnd {
		elemType = l.Values[0].Type()
	}
	for i, v := range l.Values {
		if v == nil {
			return fmt.Errorf("nbt: nil list element at index %d", i)
		}
		if v.Type() != elemType {
			return fmt.Errorf("nbt: list element %d has type %s, want %s", i, v.Type(), elemType)
		}
	}
	if err := e.writeByte(byte(elemType)); err != nil {
		return err
	}
	if err := e.writeUint32(uint32(len(l.Values))); err != nil {
		return err
	}
	for _, v := range l.Values {
		if err := e.writePayload(v); err != nil {
			return err
		}
	}
	return nil
}

func (e *Encoder) writeCompound(c Compound) error {
	e.depth++
	if e.depth > maxDepth {
		return fmt.Errorf("nbt: exceeded max nesting depth %d", maxDepth)
	}
	defer func() { e.depth-- }()

	names := make([]string, 0, len(c))
	for name := range c {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		tag := c[name]
		if tag == nil {
			return fmt.Errorf("nbt: nil tag %q in compound", name)
		}
		if err := e.writeNamed(name, tag); err != nil {
			return err
		}
	}
	return e.writeByte(byte(TypeEnd))
}

func (e *Encoder) writeByte(b byte) error {
	e.buf[0] = b
	_, err := e.w.Write(e.buf[:1])
	return err
}

func (e *Encoder) writeUint16(v uint16) error {
	binary.BigEndian.PutUint16(e.buf[:2], v)
	_, err := e.w.Write(e.buf[:2])
	return err
}

func (e *Encoder) writeUint32(v uint32) error {
	binary.BigEndian.PutUint32(e.buf[:4], v)
	_, err := e.w.Write(e.buf[:4])
	return err
}

func (e *Encoder) writeUint64(v uint64) error {
	binary.BigEndian.PutUint64(e.buf[:8], v)
	_, err := e.w.Write(e.buf[:8])
	return err
}

func (e *Encoder) writeString(s string) error {
	if len(s) > math.MaxUint16 {
		return fmt.Errorf("nbt: string longer than %d bytes", math.MaxUint16)
	}
	if err := e.writeUint16(uint16(len(s))); err != nil {
		return err
	}
	_, err := io.WriteString(e.w, s)
	return err
}

// Marshal encodes v as a named root NBT tag with an empty root name.
// Supported values: Tag types, Compound, map[string]Tag, map[string]any,
// and structs (see Marshal docs on struct tags).
func Marshal(v any) ([]byte, error) {
	return MarshalNamed("", v)
}

// MarshalNamed encodes v as a named root NBT tag.
func MarshalNamed(name string, v any) ([]byte, error) {
	tag, err := toTag(v)
	if err != nil {
		return nil, err
	}
	var buf buffer
	enc := NewEncoder(&buf)
	if err := enc.Encode(name, tag); err != nil {
		return nil, err
	}
	return buf.bytes(), nil
}

// MarshalNetwork encodes v as network NBT (unnamed root, Java 1.20.2+).
func MarshalNetwork(v any) ([]byte, error) {
	tag, err := toTag(v)
	if err != nil {
		return nil, err
	}
	var buf buffer
	enc := NewEncoder(&buf)
	if err := enc.EncodeNetwork(tag); err != nil {
		return nil, err
	}
	return buf.bytes(), nil
}

type buffer struct {
	b []byte
}

func (b *buffer) Write(p []byte) (int, error) {
	b.b = append(b.b, p...)
	return len(p), nil
}

func (b *buffer) bytes() []byte {
	return b.b
}
