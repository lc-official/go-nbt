package nbt

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// Decoder reads NBT tags from an underlying reader using Java Edition
// big-endian encoding.
type Decoder struct {
	r     io.Reader
	buf   [8]byte
	depth int
}

// NewDecoder returns a new Decoder that reads from r.
func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{r: r}
}

// Decode reads one named root tag.
func (d *Decoder) Decode() (name string, tag Tag, err error) {
	d.depth = 0
	return d.readNamed()
}

// DecodeNetwork reads one unnamed root tag (Java Edition network NBT
// since 1.20.2).
func (d *Decoder) DecodeNetwork() (Tag, error) {
	d.depth = 0
	typ, err := d.readType()
	if err != nil {
		return nil, err
	}
	if typ == TypeEnd {
		return nil, fmt.Errorf("nbt: unexpected TAG_End at root")
	}
	return d.readPayload(typ)
}

func (d *Decoder) readNamed() (string, Tag, error) {
	typ, err := d.readType()
	if err != nil {
		return "", nil, err
	}
	if typ == TypeEnd {
		return "", nil, nil
	}
	name, err := d.readString()
	if err != nil {
		return "", nil, err
	}
	tag, err := d.readPayload(typ)
	if err != nil {
		return "", nil, err
	}
	return name, tag, nil
}

func (d *Decoder) readPayload(typ Type) (Tag, error) {
	switch typ {
	case TypeByte:
		b, err := d.readByte()
		return Byte(b), err
	case TypeShort:
		v, err := d.readUint16()
		return Short(v), err
	case TypeInt:
		v, err := d.readUint32()
		return Int(v), err
	case TypeLong:
		v, err := d.readUint64()
		return Long(v), err
	case TypeFloat:
		v, err := d.readUint32()
		if err != nil {
			return nil, err
		}
		return Float(math.Float32frombits(v)), nil
	case TypeDouble:
		v, err := d.readUint64()
		if err != nil {
			return nil, err
		}
		return Double(math.Float64frombits(v)), nil
	case TypeByteArray:
		n, err := d.readIntLength("byte array")
		if err != nil {
			return nil, err
		}
		data := make([]byte, n)
		if _, err := io.ReadFull(d.r, data); err != nil {
			return nil, err
		}
		return ByteArray(data), nil
	case TypeString:
		s, err := d.readString()
		return String(s), err
	case TypeList:
		return d.readList()
	case TypeCompound:
		return d.readCompound()
	case TypeIntArray:
		n, err := d.readIntLength("int array")
		if err != nil {
			return nil, err
		}
		arr := make(IntArray, n)
		for i := 0; i < n; i++ {
			v, err := d.readUint32()
			if err != nil {
				return nil, err
			}
			arr[i] = int32(v)
		}
		return arr, nil
	case TypeLongArray:
		n, err := d.readIntLength("long array")
		if err != nil {
			return nil, err
		}
		arr := make(LongArray, n)
		for i := 0; i < n; i++ {
			v, err := d.readUint64()
			if err != nil {
				return nil, err
			}
			arr[i] = int64(v)
		}
		return arr, nil
	default:
		return nil, fmt.Errorf("nbt: unknown tag type %d", typ)
	}
}

func (d *Decoder) readList() (List, error) {
	d.depth++
	if d.depth > maxDepth {
		return List{}, fmt.Errorf("nbt: exceeded max nesting depth %d", maxDepth)
	}
	defer func() { d.depth-- }()

	elemType, err := d.readType()
	if err != nil {
		return List{}, err
	}
	n32, err := d.readUint32()
	if err != nil {
		return List{}, err
	}
	n := int(int32(n32))
	if n <= 0 {
		// Notchian: non-positive length is treated as empty.
		return List{ElemType: elemType}, nil
	}
	if elemType == TypeEnd {
		return List{}, fmt.Errorf("nbt: non-empty list with TAG_End element type")
	}
	values := make([]Tag, n)
	for i := 0; i < n; i++ {
		tag, err := d.readPayload(elemType)
		if err != nil {
			return List{}, err
		}
		values[i] = tag
	}
	return List{ElemType: elemType, Values: values}, nil
}

func (d *Decoder) readCompound() (Compound, error) {
	d.depth++
	if d.depth > maxDepth {
		return nil, fmt.Errorf("nbt: exceeded max nesting depth %d", maxDepth)
	}
	defer func() { d.depth-- }()

	c := Compound{}
	for {
		name, tag, err := d.readNamed()
		if err != nil {
			return nil, err
		}
		if tag == nil {
			return c, nil
		}
		c[name] = tag
	}
}

func (d *Decoder) readType() (Type, error) {
	b, err := d.readByte()
	return Type(b), err
}

func (d *Decoder) readByte() (byte, error) {
	_, err := io.ReadFull(d.r, d.buf[:1])
	return d.buf[0], err
}

func (d *Decoder) readUint16() (uint16, error) {
	_, err := io.ReadFull(d.r, d.buf[:2])
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(d.buf[:2]), nil
}

func (d *Decoder) readUint32() (uint32, error) {
	_, err := io.ReadFull(d.r, d.buf[:4])
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(d.buf[:4]), nil
}

func (d *Decoder) readUint64() (uint64, error) {
	_, err := io.ReadFull(d.r, d.buf[:8])
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(d.buf[:8]), nil
}

func (d *Decoder) readString() (string, error) {
	n, err := d.readUint16()
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", nil
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(d.r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

func (d *Decoder) readIntLength(kind string) (int, error) {
	n32, err := d.readUint32()
	if err != nil {
		return 0, err
	}
	n := int(int32(n32))
	if n < 0 {
		return 0, fmt.Errorf("nbt: negative %s length %d", kind, n)
	}
	return n, nil
}

// Unmarshal decodes a named root NBT tag into v.
// v may be *Compound, *Tag, *map[string]Tag, *map[string]any, or a pointer
// to a struct.
func Unmarshal(data []byte, v any) error {
	_, err := UnmarshalNamed(data, v)
	return err
}

// UnmarshalNamed decodes a named root NBT tag into v and returns the root name.
func UnmarshalNamed(data []byte, v any) (string, error) {
	name, tag, err := NewDecoder(bytes.NewReader(data)).Decode()
	if err != nil {
		return "", err
	}
	if err := fromTag(tag, v); err != nil {
		return "", err
	}
	return name, nil
}

// UnmarshalNetwork decodes network NBT (unnamed root) into v.
func UnmarshalNetwork(data []byte, v any) error {
	tag, err := NewDecoder(bytes.NewReader(data)).DecodeNetwork()
	if err != nil {
		return err
	}
	return fromTag(tag, v)
}

// DecodeCompound decodes a named root compound and returns its name and value.
func DecodeCompound(data []byte) (name string, c Compound, err error) {
	name, tag, err := NewDecoder(bytes.NewReader(data)).Decode()
	if err != nil {
		return "", nil, err
	}
	c, ok := tag.(Compound)
	if !ok {
		return "", nil, fmt.Errorf("nbt: root tag is %s, want TAG_Compound", tag.Type())
	}
	return name, c, nil
}
