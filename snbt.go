package nbt

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SNBT returns the stringified NBT (SNBT / Mojangson) representation of tag.
func SNBT(tag Tag) string {
	var b strings.Builder
	writeSNBT(&b, tag)
	return b.String()
}

// String returns the SNBT representation of the compound.
func (c Compound) String() string {
	return SNBT(c)
}

func writeSNBT(b *strings.Builder, tag Tag) {
	switch v := tag.(type) {
	case Byte:
		b.WriteString(strconv.FormatInt(int64(v), 10))
		b.WriteByte('b')
	case Short:
		b.WriteString(strconv.FormatInt(int64(v), 10))
		b.WriteByte('s')
	case Int:
		b.WriteString(strconv.FormatInt(int64(v), 10))
	case Long:
		b.WriteString(strconv.FormatInt(int64(v), 10))
		b.WriteByte('L')
	case Float:
		b.WriteString(formatFloat32(float32(v)))
		b.WriteByte('f')
	case Double:
		s := formatFloat64(float64(v))
		b.WriteString(s)
		if !strings.ContainsAny(s, ".eE") {
			b.WriteString(".0")
		}
		b.WriteByte('d')
	case ByteArray:
		b.WriteString("[B;")
		for i, n := range v {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.FormatInt(int64(int8(n)), 10))
			b.WriteByte('B')
		}
		b.WriteByte(']')
	case String:
		b.WriteString(quoteSNBT(string(v)))
	case List:
		b.WriteByte('[')
		for i, elem := range v.Values {
			if i > 0 {
				b.WriteByte(',')
			}
			writeSNBT(b, elem)
		}
		b.WriteByte(']')
	case Compound:
		b.WriteByte('{')
		names := make([]string, 0, len(v))
		for name := range v {
			names = append(names, name)
		}
		sort.Strings(names)
		for i, name := range names {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(quoteSNBT(name))
			b.WriteByte(':')
			writeSNBT(b, v[name])
		}
		b.WriteByte('}')
	case IntArray:
		b.WriteString("[I;")
		for i, n := range v {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.FormatInt(int64(n), 10))
		}
		b.WriteByte(']')
	case LongArray:
		b.WriteString("[L;")
		for i, n := range v {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(strconv.FormatInt(n, 10))
			b.WriteByte('L')
		}
		b.WriteByte(']')
	default:
		b.WriteString("null")
	}
}

// ParseSNBT parses a stringified NBT value into a Tag.
func ParseSNBT(s string) (Tag, error) {
	p := &snbtParser{s: s}
	p.skipSpace()
	tag, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if !p.eof() {
		return nil, p.errorf("unexpected trailing input")
	}
	return tag, nil
}

// ParseCompoundSNBT parses SNBT that must be a compound.
func ParseCompoundSNBT(s string) (Compound, error) {
	tag, err := ParseSNBT(s)
	if err != nil {
		return nil, err
	}
	c, ok := tag.(Compound)
	if !ok {
		return nil, fmt.Errorf("nbt: SNBT root is %s, want TAG_Compound", tag.Type())
	}
	return c, nil
}

type snbtParser struct {
	s string
	i int
}

func (p *snbtParser) eof() bool { return p.i >= len(p.s) }

func (p *snbtParser) peek() byte {
	if p.eof() {
		return 0
	}
	return p.s[p.i]
}

func (p *snbtParser) next() byte {
	if p.eof() {
		return 0
	}
	c := p.s[p.i]
	p.i++
	return c
}

func (p *snbtParser) skipSpace() {
	for !p.eof() {
		r, size := utf8.DecodeRuneInString(p.s[p.i:])
		if !unicode.IsSpace(r) {
			return
		}
		p.i += size
	}
}

func (p *snbtParser) errorf(format string, args ...any) error {
	return fmt.Errorf("nbt: SNBT at %d: "+format, append([]any{p.i}, args...)...)
}

func (p *snbtParser) parseValue() (Tag, error) {
	p.skipSpace()
	if p.eof() {
		return nil, p.errorf("unexpected end of input")
	}
	switch p.peek() {
	case '{':
		return p.parseCompound()
	case '[':
		return p.parseListOrArray()
	case '"', '\'':
		s, err := p.parseQuotedString()
		if err != nil {
			return nil, err
		}
		return String(s), nil
	default:
		return p.parseBare()
	}
}

func (p *snbtParser) parseCompound() (Compound, error) {
	p.next() // '{'
	c := Compound{}
	p.skipSpace()
	if p.peek() == '}' {
		p.next()
		return c, nil
	}
	for {
		p.skipSpace()
		key, err := p.parseKey()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.next() != ':' {
			return nil, p.errorf("expected ':' after key")
		}
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		c[key] = val
		p.skipSpace()
		switch p.peek() {
		case ',':
			p.next()
			p.skipSpace()
			if p.peek() == '}' {
				p.next()
				return c, nil
			}
		case '}':
			p.next()
			return c, nil
		default:
			return nil, p.errorf("expected ',' or '}'")
		}
	}
}

func (p *snbtParser) parseKey() (string, error) {
	switch p.peek() {
	case '"', '\'':
		return p.parseQuotedString()
	default:
		start := p.i
		for !p.eof() {
			r, size := utf8.DecodeRuneInString(p.s[p.i:])
			if !(r == '_' || r == '-' || r == '.' || r == '+' ||
				unicode.IsLetter(r) || unicode.IsDigit(r)) {
				break
			}
			p.i += size
		}
		if p.i == start {
			return "", p.errorf("expected key")
		}
		return p.s[start:p.i], nil
	}
}

func (p *snbtParser) parseQuotedString() (string, error) {
	quote := p.next()
	var b strings.Builder
	for !p.eof() {
		c := p.next()
		if c == quote {
			return b.String(), nil
		}
		if c == '\\' {
			if p.eof() {
				return "", p.errorf("unterminated escape")
			}
			esc := p.next()
			switch esc {
			case '\\', '"', '\'':
				b.WriteByte(esc)
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(esc)
			}
			continue
		}
		b.WriteByte(c)
	}
	return "", p.errorf("unterminated string")
}

func (p *snbtParser) parseListOrArray() (Tag, error) {
	p.next() // '['
	p.skipSpace()

	// Typed arrays: [B; ...] [I; ...] [L; ...]
	if (p.peek() == 'B' || p.peek() == 'I' || p.peek() == 'L') && p.i+1 < len(p.s) && p.s[p.i+1] == ';' {
		kind := p.next()
		p.next() // ';'
		return p.parseTypedArray(kind)
	}

	p.skipSpace()
	if p.peek() == ']' {
		p.next()
		return List{ElemType: TypeEnd}, nil
	}

	var values []Tag
	for {
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		values = append(values, v)
		p.skipSpace()
		switch p.peek() {
		case ',':
			p.next()
			p.skipSpace()
			if p.peek() == ']' {
				p.next()
				return NewList(values...)
			}
		case ']':
			p.next()
			return NewList(values...)
		default:
			return nil, p.errorf("expected ',' or ']'")
		}
	}
}

func (p *snbtParser) parseTypedArray(kind byte) (Tag, error) {
	p.skipSpace()
	if p.peek() == ']' {
		p.next()
		switch kind {
		case 'B':
			return ByteArray{}, nil
		case 'I':
			return IntArray{}, nil
		case 'L':
			return LongArray{}, nil
		}
	}

	var nums []int64
	for {
		p.skipSpace()
		n, suffix, err := p.parseNumberToken()
		if err != nil {
			return nil, err
		}
		_ = suffix
		nums = append(nums, n.intVal)
		p.skipSpace()
		switch p.peek() {
		case ',':
			p.next()
			p.skipSpace()
			if p.peek() == ']' {
				p.next()
				return finishTypedArray(kind, nums)
			}
		case ']':
			p.next()
			return finishTypedArray(kind, nums)
		default:
			return nil, p.errorf("expected ',' or ']' in typed array")
		}
	}
}

func finishTypedArray(kind byte, nums []int64) (Tag, error) {
	switch kind {
	case 'B':
		out := make(ByteArray, len(nums))
		for i, n := range nums {
			out[i] = byte(int8(n))
		}
		return out, nil
	case 'I':
		out := make(IntArray, len(nums))
		for i, n := range nums {
			out[i] = int32(n)
		}
		return out, nil
	case 'L':
		out := make(LongArray, len(nums))
		copy(out, nums)
		return out, nil
	default:
		return nil, fmt.Errorf("nbt: unknown typed array %c", kind)
	}
}

type numberToken struct {
	intVal   int64
	floatVal float64
	isFloat  bool
	suffix   byte // 0, b/B, s/S, l/L, f/F, d/D
}

func (p *snbtParser) parseBare() (Tag, error) {
	start := p.i
	// true / false / bare string / number
	for !p.eof() {
		r, size := utf8.DecodeRuneInString(p.s[p.i:])
		if unicode.IsSpace(r) || strings.ContainsRune(",]}:", r) {
			break
		}
		p.i += size
	}
	tok := p.s[start:p.i]
	if tok == "" {
		return nil, p.errorf("expected value")
	}
	switch tok {
	case "true":
		return Byte(1), nil
	case "false":
		return Byte(0), nil
	}

	// Try number
	p.i = start
	n, _, err := p.parseNumberToken()
	if err == nil {
		return numberToTag(n), nil
	}

	// Fallback: unquoted string (already consumed? reset)
	p.i = start
	for !p.eof() {
		r, size := utf8.DecodeRuneInString(p.s[p.i:])
		if unicode.IsSpace(r) || strings.ContainsRune(",]}:", r) {
			break
		}
		p.i += size
	}
	return String(p.s[start:p.i]), nil
}

func (p *snbtParser) parseNumberToken() (numberToken, byte, error) {
	start := p.i
	if p.peek() == '+' || p.peek() == '-' {
		p.next()
	}
	hasDigit := false
	hasDot := false
	hasExp := false
	for !p.eof() {
		c := p.peek()
		if c >= '0' && c <= '9' {
			hasDigit = true
			p.next()
			continue
		}
		if c == '.' && !hasDot && !hasExp {
			hasDot = true
			p.next()
			continue
		}
		if (c == 'e' || c == 'E') && !hasExp && hasDigit {
			hasExp = true
			p.next()
			if p.peek() == '+' || p.peek() == '-' {
				p.next()
			}
			continue
		}
		break
	}
	if !hasDigit {
		p.i = start
		return numberToken{}, 0, p.errorf("not a number")
	}

	num := p.s[start:p.i]
	var suffix byte
	if !p.eof() {
		c := p.peek()
		switch c {
		case 'b', 'B', 's', 'S', 'l', 'L', 'f', 'F', 'd', 'D':
			suffix = c
			p.next()
		}
	}

	tok := numberToken{suffix: suffix, isFloat: hasDot || hasExp || suffix == 'f' || suffix == 'F' || suffix == 'd' || suffix == 'D'}
	if tok.isFloat {
		f, err := strconv.ParseFloat(num, 64)
		if err != nil {
			return numberToken{}, 0, p.errorf("invalid float %q", num)
		}
		tok.floatVal = f
		tok.intVal = int64(f)
	} else {
		n, err := strconv.ParseInt(num, 10, 64)
		if err != nil {
			return numberToken{}, 0, p.errorf("invalid int %q", num)
		}
		tok.intVal = n
		tok.floatVal = float64(n)
	}
	return tok, suffix, nil
}

func numberToTag(n numberToken) Tag {
	switch n.suffix {
	case 'b', 'B':
		return Byte(n.intVal)
	case 's', 'S':
		return Short(n.intVal)
	case 'l', 'L':
		return Long(n.intVal)
	case 'f', 'F':
		return Float(n.floatVal)
	case 'd', 'D':
		return Double(n.floatVal)
	default:
		if n.isFloat {
			return Double(n.floatVal)
		}
		return Int(n.intVal)
	}
}
