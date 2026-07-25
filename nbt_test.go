package nbt_test

import (
	"bytes"
	"compress/gzip"
	"reflect"
	"testing"

	"github.com/lc-official/go-nbt"
)

// hello world uncompressed NBT from wiki.vg
var helloWorldNBT = []byte{
	0x0a, 0x00, 0x0b,
	0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x20, 0x77, 0x6f, 0x72, 0x6c, 0x64,
	0x08, 0x00, 0x04,
	0x6e, 0x61, 0x6d, 0x65,
	0x00, 0x09,
	0x42, 0x61, 0x6e, 0x61, 0x6e, 0x72, 0x61, 0x6d, 0x61,
	0x00,
}

func TestHelloWorldDecode(t *testing.T) {
	name, c, err := nbt.DecodeCompound(helloWorldNBT)
	if err != nil {
		t.Fatal(err)
	}
	if name != "hello world" {
		t.Fatalf("name = %q, want %q", name, "hello world")
	}
	s, ok := c.GetString("name")
	if !ok || s != "Bananrama" {
		t.Fatalf("name tag = %q ok=%v", s, ok)
	}
}

func TestHelloWorldRoundTrip(t *testing.T) {
	data, err := nbt.MarshalNamed("hello world", nbt.Compound{
		"name": nbt.String("Bananrama"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, helloWorldNBT) {
		t.Fatalf("encoded mismatch\ngot  %x\nwant %x", data, helloWorldNBT)
	}
}

func TestAllTagTypesRoundTrip(t *testing.T) {
	original := nbt.Compound{
		"byte":   nbt.Byte(127),
		"short":  nbt.Short(32767),
		"int":    nbt.Int(2147483647),
		"long":   nbt.Long(9223372036854775807),
		"float":  nbt.Float(0.5),
		"double": nbt.Double(0.25),
		"bytes":  nbt.ByteArray{1, 2, 3},
		"string": nbt.String("hello"),
		"ints":   nbt.IntArray{1, 2, 3},
		"longs":  nbt.LongArray{4, 5, 6},
		"list":   nbt.MustList(nbt.Long(11), nbt.Long(12)),
		"nested": nbt.Compound{
			"a": nbt.String("b"),
		},
	}

	data, err := nbt.MarshalNamed("Level", original)
	if err != nil {
		t.Fatal(err)
	}
	name, got, err := nbt.DecodeCompound(data)
	if err != nil {
		t.Fatal(err)
	}
	if name != "Level" {
		t.Fatalf("name = %q", name)
	}
	if !reflect.DeepEqual(got, original) {
		t.Fatalf("round trip mismatch\ngot  %#v\nwant %#v", got, original)
	}
}

func TestGzipRoundTrip(t *testing.T) {
	c := nbt.Compound{"x": nbt.Int(42)}
	data, err := nbt.MarshalCompress(c, nbt.Gzip)
	if err != nil {
		t.Fatal(err)
	}
	if nbt.DetectCompression(data) != nbt.Gzip {
		t.Fatal("expected gzip")
	}
	var out nbt.Compound
	if err := nbt.UnmarshalAuto(data, &out); err != nil {
		t.Fatal(err)
	}
	if v, _ := out.GetInt("x"); v != 42 {
		t.Fatalf("got %v", v)
	}
}

func TestZlibRoundTrip(t *testing.T) {
	c := nbt.Compound{"y": nbt.String("ok")}
	data, err := nbt.MarshalCompress(c, nbt.Zlib)
	if err != nil {
		t.Fatal(err)
	}
	if nbt.DetectCompression(data) != nbt.Zlib {
		t.Fatal("expected zlib")
	}
	name, out, err := nbt.DecodeCompoundAuto(data)
	if err != nil {
		t.Fatal(err)
	}
	if name != "" {
		t.Fatalf("name = %q", name)
	}
	if s, _ := out.GetString("y"); s != "ok" {
		t.Fatalf("got %q", s)
	}
}

func TestNetworkNBT(t *testing.T) {
	c := nbt.Compound{"hp": nbt.Float(20)}
	data, err := nbt.MarshalNetwork(c)
	if err != nil {
		t.Fatal(err)
	}
	// Network root: type + payload (no name)
	if data[0] != byte(nbt.TypeCompound) {
		t.Fatalf("type byte = %d", data[0])
	}
	var out nbt.Compound
	if err := nbt.UnmarshalNetwork(data, &out); err != nil {
		t.Fatal(err)
	}
	if f, _ := out.GetFloat("hp"); f != 20 {
		t.Fatalf("got %v", f)
	}
}

func TestStructMarshal(t *testing.T) {
	type Pos struct {
		X    int32  `nbt:"x"`
		Y    int32  `nbt:"y"`
		Z    int32  `nbt:"z"`
		Name string `nbt:"name,omitempty"`
	}
	in := Pos{X: 1, Y: 64, Z: -3, Name: "spawn"}
	data, err := nbt.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Pos
	if err := nbt.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Fatalf("got %+v want %+v", out, in)
	}
}

func TestEmptyList(t *testing.T) {
	c := nbt.Compound{"empty": nbt.List{ElemType: nbt.TypeEnd}}
	data, err := nbt.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	_, got, err := nbt.DecodeCompound(data)
	if err != nil {
		t.Fatal(err)
	}
	l, ok := got.GetList("empty")
	if !ok || len(l.Values) != 0 {
		t.Fatalf("got %#v", l)
	}
}

func TestBigtestLike(t *testing.T) {
	byteArray := make(nbt.ByteArray, 1000)
	for n := 0; n < 1000; n++ {
		byteArray[n] = byte((n*n*255 + n*7) % 100)
	}
	level := nbt.Compound{
		"nested compound test": nbt.Compound{
			"egg": nbt.Compound{
				"name":  nbt.String("Eggbert"),
				"value": nbt.Float(0.5),
			},
			"ham": nbt.Compound{
				"name":  nbt.String("Hampus"),
				"value": nbt.Float(0.75),
			},
		},
		"intTest":    nbt.Int(2147483647),
		"byteTest":   nbt.Byte(127),
		"stringTest": nbt.String("HELLO WORLD THIS IS A TEST STRING ÅÄÖ!"),
		"listTest (long)": nbt.MustList(
			nbt.Long(11), nbt.Long(12), nbt.Long(13), nbt.Long(14), nbt.Long(15),
		),
		"doubleTest": nbt.Double(0.49312871321823148),
		"floatTest":  nbt.Float(0.49823147058486938),
		"longTest":   nbt.Long(9223372036854775807),
		"listTest (compound)": nbt.MustList(
			nbt.Compound{
				"created-on": nbt.Long(1264099775885),
				"name":       nbt.String("Compound tag #0"),
			},
			nbt.Compound{
				"created-on": nbt.Long(1264099775885),
				"name":       nbt.String("Compound tag #1"),
			},
		),
		"byteArrayTest (the first 1000 values of (n*n*255+n*7)%100, starting with n=0 (0, 62, 34, 16, 8, ...))": byteArray,
		"shortTest": nbt.Short(32767),
	}

	raw, err := nbt.MarshalNamed("Level", level)
	if err != nil {
		t.Fatal(err)
	}
	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	name, got, err := nbt.DecodeCompoundAuto(gzBuf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if name != "Level" {
		t.Fatalf("name = %q", name)
	}
	if v, _ := got.GetInt("intTest"); v != 2147483647 {
		t.Fatalf("intTest = %v", v)
	}
	if v, _ := got.GetShort("shortTest"); v != 32767 {
		t.Fatalf("shortTest = %v", v)
	}
	ba, ok := got.GetByteArray("byteArrayTest (the first 1000 values of (n*n*255+n*7)%100, starting with n=0 (0, 62, 34, 16, 8, ...))")
	if !ok || len(ba) != 1000 || ba[0] != 0 || ba[1] != 62 {
		t.Fatalf("byteArrayTest bad: ok=%v len=%d", ok, len(ba))
	}
}

func TestMapAny(t *testing.T) {
	data, err := nbt.Marshal(map[string]any{
		"a": int32(1),
		"b": "hi",
		"c": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := nbt.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out["a"] != int32(1) || out["b"] != "hi" || out["c"] != int8(1) {
		t.Fatalf("got %#v", out)
	}
}
