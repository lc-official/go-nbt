package nbt

import (
	"fmt"
	"reflect"
	"strings"
)

// toTag converts a Go value into an NBT Tag.
func toTag(v any) (Tag, error) {
	if v == nil {
		return nil, fmt.Errorf("nbt: cannot encode nil")
	}
	if t, ok := v.(Tag); ok {
		return t, nil
	}

	rv := reflect.ValueOf(v)
	return valueToTag(rv)
}

func valueToTag(rv reflect.Value) (Tag, error) {
	for {
		switch rv.Kind() {
		case reflect.Pointer:
			if rv.IsNil() {
				return nil, fmt.Errorf("nbt: cannot encode nil pointer")
			}
			rv = rv.Elem()
			continue
		case reflect.Interface:
			if rv.IsNil() {
				return nil, fmt.Errorf("nbt: cannot encode nil interface")
			}
			rv = rv.Elem()
			continue
		}
		break
	}

	if rv.CanInterface() {
		if t, ok := rv.Interface().(Tag); ok {
			return t, nil
		}
	}

	switch rv.Kind() {
	case reflect.Bool:
		if rv.Bool() {
			return Byte(1), nil
		}
		return Byte(0), nil
	case reflect.Int8:
		return Byte(rv.Int()), nil
	case reflect.Uint8:
		return Byte(rv.Uint()), nil
	case reflect.Int16:
		return Short(rv.Int()), nil
	case reflect.Int32:
		return Int(rv.Int()), nil
	case reflect.Int64:
		return Long(rv.Int()), nil
	case reflect.Int:
		return Long(rv.Int()), nil
	case reflect.Float32:
		return Float(rv.Float()), nil
	case reflect.Float64:
		return Double(rv.Float()), nil
	case reflect.String:
		return String(rv.String()), nil
	case reflect.Slice:
		return sliceToTag(rv)
	case reflect.Array:
		return sliceToTag(rv.Slice(0, rv.Len()))
	case reflect.Map:
		return mapToCompound(rv)
	case reflect.Struct:
		return structToCompound(rv)
	default:
		return nil, fmt.Errorf("nbt: unsupported type %s", rv.Type())
	}
}

func sliceToTag(rv reflect.Value) (Tag, error) {
	switch rv.Type().Elem().Kind() {
	case reflect.Uint8:
		b := make(ByteArray, rv.Len())
		reflect.Copy(reflect.ValueOf(b), rv)
		return b, nil
	case reflect.Int32:
		a := make(IntArray, rv.Len())
		reflect.Copy(reflect.ValueOf([]int32(a)), rv)
		return a, nil
	case reflect.Int64:
		a := make(LongArray, rv.Len())
		reflect.Copy(reflect.ValueOf([]int64(a)), rv)
		return a, nil
	}

	if rv.Type().Elem() == reflect.TypeOf((*Tag)(nil)).Elem() {
		values := make([]Tag, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			values[i] = rv.Index(i).Interface().(Tag)
		}
		return NewList(values...)
	}

	values := make([]Tag, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		t, err := valueToTag(rv.Index(i))
		if err != nil {
			return nil, fmt.Errorf("nbt: list index %d: %w", i, err)
		}
		values[i] = t
	}
	return NewList(values...)
}

func mapToCompound(rv reflect.Value) (Compound, error) {
	if rv.Type().Key().Kind() != reflect.String {
		return nil, fmt.Errorf("nbt: map key must be string, got %s", rv.Type().Key())
	}
	c := Compound{}
	iter := rv.MapRange()
	for iter.Next() {
		key := iter.Key().String()
		t, err := valueToTag(iter.Value())
		if err != nil {
			return nil, fmt.Errorf("nbt: map key %q: %w", key, err)
		}
		c[key] = t
	}
	return c, nil
}

func structToCompound(rv reflect.Value) (Compound, error) {
	c := Compound{}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		if sf.PkgPath != "" { // unexported
			continue
		}
		name, opts := parseTag(sf)
		if name == "-" {
			continue
		}
		fv := rv.Field(i)
		if opts.omitempty && isEmptyValue(fv) {
			continue
		}
		if sf.Anonymous && name == "" && fv.Kind() == reflect.Struct {
			embedded, err := structToCompound(fv)
			if err != nil {
				return nil, err
			}
			for k, v := range embedded {
				c[k] = v
			}
			continue
		}
		if name == "" {
			name = sf.Name
		}
		t, err := valueToTag(fv)
		if err != nil {
			return nil, fmt.Errorf("nbt: field %s: %w", sf.Name, err)
		}
		if opts.asList {
			t, err = forceList(t)
			if err != nil {
				return nil, fmt.Errorf("nbt: field %s: %w", sf.Name, err)
			}
		}
		c[name] = t
	}
	return c, nil
}

func forceList(t Tag) (Tag, error) {
	switch v := t.(type) {
	case ByteArray:
		values := make([]Tag, len(v))
		for i, b := range v {
			values[i] = Byte(b)
		}
		return NewList(values...)
	case IntArray:
		values := make([]Tag, len(v))
		for i, n := range v {
			values[i] = Int(n)
		}
		return NewList(values...)
	case LongArray:
		values := make([]Tag, len(v))
		for i, n := range v {
			values[i] = Long(n)
		}
		return NewList(values...)
	case List:
		return v, nil
	default:
		return nil, fmt.Errorf("cannot encode %s as list", t.Type())
	}
}

type tagOpts struct {
	omitempty bool
	asList    bool
}

func parseTag(sf reflect.StructField) (name string, opts tagOpts) {
	if key := sf.Tag.Get("nbtkey"); key != "" {
		name = key
	}
	tag := sf.Tag.Get("nbt")
	if tag == "" {
		return name, opts
	}
	parts := strings.Split(tag, ",")
	if name == "" {
		name = parts[0]
	}
	for _, p := range parts[1:] {
		switch p {
		case "omitempty":
			opts.omitempty = true
		case "list":
			opts.asList = true
		}
	}
	return name, opts
}

func isEmptyValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Pointer:
		return v.IsNil()
	}
	return false
}

// fromTag writes an NBT tag into dest.
func fromTag(tag Tag, dest any) error {
	if dest == nil {
		return fmt.Errorf("nbt: Unmarshal(nil)")
	}
	rv := reflect.ValueOf(dest)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("nbt: Unmarshal target must be a non-nil pointer")
	}
	return setTag(rv.Elem(), tag)
}

func setTag(rv reflect.Value, tag Tag) error {
	if !rv.CanSet() && rv.Kind() != reflect.Map {
		return fmt.Errorf("nbt: cannot set %s", rv.Type())
	}

	// *Tag
	if rv.Type() == reflect.TypeOf((*Tag)(nil)).Elem() {
		rv.Set(reflect.ValueOf(tag))
		return nil
	}

	// Concrete Tag types
	if rv.Type().Implements(reflect.TypeOf((*Tag)(nil)).Elem()) ||
		reflect.PointerTo(rv.Type()).Implements(reflect.TypeOf((*Tag)(nil)).Elem()) {
		tv := reflect.ValueOf(tag)
		if !tv.Type().AssignableTo(rv.Type()) {
			return fmt.Errorf("nbt: cannot assign %T to %s", tag, rv.Type())
		}
		rv.Set(tv)
		return nil
	}

	switch rv.Kind() {
	case reflect.Interface:
		if rv.NumMethod() != 0 {
			return fmt.Errorf("nbt: cannot unmarshal into non-empty interface %s", rv.Type())
		}
		rv.Set(reflect.ValueOf(tagToAny(tag)))
		return nil
	case reflect.Pointer:
		if rv.IsNil() {
			rv.Set(reflect.New(rv.Type().Elem()))
		}
		return setTag(rv.Elem(), tag)
	case reflect.Bool:
		b, ok := tag.(Byte)
		if !ok {
			return mismatch(rv.Type(), tag)
		}
		rv.SetBool(b != 0)
		return nil
	case reflect.Int8:
		b, ok := tag.(Byte)
		if !ok {
			return mismatch(rv.Type(), tag)
		}
		rv.SetInt(int64(b))
		return nil
	case reflect.Uint8:
		b, ok := tag.(Byte)
		if !ok {
			return mismatch(rv.Type(), tag)
		}
		rv.SetUint(uint64(uint8(b)))
		return nil
	case reflect.Int16:
		s, ok := tag.(Short)
		if !ok {
			return mismatch(rv.Type(), tag)
		}
		rv.SetInt(int64(s))
		return nil
	case reflect.Int32:
		i, ok := tag.(Int)
		if !ok {
			return mismatch(rv.Type(), tag)
		}
		rv.SetInt(int64(i))
		return nil
	case reflect.Int64, reflect.Int:
		switch t := tag.(type) {
		case Long:
			rv.SetInt(int64(t))
		case Int:
			rv.SetInt(int64(t))
		case Short:
			rv.SetInt(int64(t))
		case Byte:
			rv.SetInt(int64(t))
		default:
			return mismatch(rv.Type(), tag)
		}
		return nil
	case reflect.Float32:
		f, ok := tag.(Float)
		if !ok {
			return mismatch(rv.Type(), tag)
		}
		rv.SetFloat(float64(f))
		return nil
	case reflect.Float64:
		switch t := tag.(type) {
		case Double:
			rv.SetFloat(float64(t))
		case Float:
			rv.SetFloat(float64(t))
		default:
			return mismatch(rv.Type(), tag)
		}
		return nil
	case reflect.String:
		s, ok := tag.(String)
		if !ok {
			return mismatch(rv.Type(), tag)
		}
		rv.SetString(string(s))
		return nil
	case reflect.Slice:
		return setSlice(rv, tag)
	case reflect.Map:
		return setMap(rv, tag)
	case reflect.Struct:
		return setStruct(rv, tag)
	default:
		return fmt.Errorf("nbt: unsupported destination type %s", rv.Type())
	}
}

func setSlice(rv reflect.Value, tag Tag) error {
	switch a := tag.(type) {
	case ByteArray:
		if rv.Type().Elem().Kind() != reflect.Uint8 {
			return mismatch(rv.Type(), tag)
		}
		out := reflect.MakeSlice(rv.Type(), len(a), len(a))
		reflect.Copy(out, reflect.ValueOf([]byte(a)))
		rv.Set(out)
		return nil
	case IntArray:
		if rv.Type().Elem().Kind() != reflect.Int32 {
			return mismatch(rv.Type(), tag)
		}
		out := reflect.MakeSlice(rv.Type(), len(a), len(a))
		reflect.Copy(out, reflect.ValueOf([]int32(a)))
		rv.Set(out)
		return nil
	case LongArray:
		if rv.Type().Elem().Kind() != reflect.Int64 {
			return mismatch(rv.Type(), tag)
		}
		out := reflect.MakeSlice(rv.Type(), len(a), len(a))
		reflect.Copy(out, reflect.ValueOf([]int64(a)))
		rv.Set(out)
		return nil
	case List:
		out := reflect.MakeSlice(rv.Type(), len(a.Values), len(a.Values))
		for i, v := range a.Values {
			if err := setTag(out.Index(i), v); err != nil {
				return fmt.Errorf("nbt: list index %d: %w", i, err)
			}
		}
		rv.Set(out)
		return nil
	case String:
		// Allow decoding string into []byte.
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			b := []byte(a)
			out := reflect.MakeSlice(rv.Type(), len(b), len(b))
			reflect.Copy(out, reflect.ValueOf(b))
			rv.Set(out)
			return nil
		}
	}
	return mismatch(rv.Type(), tag)
}

func setMap(rv reflect.Value, tag Tag) error {
	c, ok := tag.(Compound)
	if !ok {
		return mismatch(rv.Type(), tag)
	}
	if rv.Type().Key().Kind() != reflect.String {
		return fmt.Errorf("nbt: map key must be string")
	}
	if rv.IsNil() {
		rv.Set(reflect.MakeMap(rv.Type()))
	}
	elemType := rv.Type().Elem()
	for k, v := range c {
		elem := reflect.New(elemType).Elem()
		if err := setTag(elem, v); err != nil {
			return fmt.Errorf("nbt: key %q: %w", k, err)
		}
		rv.SetMapIndex(reflect.ValueOf(k), elem)
	}
	return nil
}

func setStruct(rv reflect.Value, tag Tag) error {
	c, ok := tag.(Compound)
	if !ok {
		return mismatch(rv.Type(), tag)
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		if sf.PkgPath != "" {
			continue
		}
		name, _ := parseTag(sf)
		if name == "-" {
			continue
		}
		fv := rv.Field(i)
		if sf.Anonymous && name == "" && fv.Kind() == reflect.Struct {
			if err := setStruct(fv, c); err != nil {
				return err
			}
			continue
		}
		if name == "" {
			name = sf.Name
		}
		child, exists := c[name]
		if !exists {
			continue
		}
		if err := setTag(fv, child); err != nil {
			return fmt.Errorf("nbt: field %s: %w", sf.Name, err)
		}
	}
	return nil
}

func tagToAny(tag Tag) any {
	switch v := tag.(type) {
	case Byte:
		return int8(v)
	case Short:
		return int16(v)
	case Int:
		return int32(v)
	case Long:
		return int64(v)
	case Float:
		return float32(v)
	case Double:
		return float64(v)
	case ByteArray:
		return []byte(v)
	case String:
		return string(v)
	case List:
		out := make([]any, len(v.Values))
		for i, t := range v.Values {
			out[i] = tagToAny(t)
		}
		return out
	case Compound:
		out := make(map[string]any, len(v))
		for k, t := range v {
			out[k] = tagToAny(t)
		}
		return out
	case IntArray:
		return []int32(v)
	case LongArray:
		return []int64(v)
	default:
		return v
	}
}

func mismatch(dst reflect.Type, tag Tag) error {
	return fmt.Errorf("nbt: cannot unmarshal %s into %s", tag.Type(), dst)
}
