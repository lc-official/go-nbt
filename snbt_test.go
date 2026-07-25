package nbt_test

import (
	"testing"

	"github.com/lc-official/go-nbt"
)

func TestSNBTRoundTrip(t *testing.T) {
	cases := []string{
		`{}`,
		`{name:"Steve"}`,
		`{hp:20.0f,count:64b,id:"minecraft:stone"}`,
		`{pos:[I;1,2,3]}`,
		`{data:[B;1B,2B,3B]}`,
		`{longs:[L;1L,2L]}`,
		`{list:[1,2,3]}`,
		`{nested:{a:1b,b:true}}`,
		`{uuid:[I;-1,0,1,2]}`,
	}
	for _, s := range cases {
		tag, err := nbt.ParseSNBT(s)
		if err != nil {
			t.Fatalf("parse %q: %v", s, err)
		}
		c, ok := tag.(nbt.Compound)
		if !ok {
			t.Fatalf("%q is not compound", s)
		}
		// Re-parse our own SNBT output
		out := nbt.SNBT(c)
		tag2, err := nbt.ParseSNBT(out)
		if err != nil {
			t.Fatalf("reparse %q -> %q: %v", s, out, err)
		}
		data1, err := nbt.Marshal(tag)
		if err != nil {
			t.Fatal(err)
		}
		data2, err := nbt.Marshal(tag2)
		if err != nil {
			t.Fatal(err)
		}
		if string(data1) != string(data2) {
			t.Fatalf("binary mismatch for %q\nsnbt1=%s\nsnbt2=%s", s, nbt.SNBT(tag), nbt.SNBT(tag2))
		}
	}
}

func TestParseSNBTValues(t *testing.T) {
	c, err := nbt.ParseCompoundSNBT(`{Health:20.0f,Count:1b,CustomName:"Bob",Items:[{id:"stone",Count:64b}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if f, ok := c.GetFloat("Health"); !ok || f != 20 {
		t.Fatalf("Health=%v ok=%v", f, ok)
	}
	if b, ok := c.GetByte("Count"); !ok || b != 1 {
		t.Fatalf("Count=%v", b)
	}
	if s, ok := c.GetString("CustomName"); !ok || s != "Bob" {
		t.Fatalf("CustomName=%q", s)
	}
	list, ok := c.GetList("Items")
	if !ok || len(list.Values) != 1 {
		t.Fatalf("Items=%#v", list)
	}
	item := list.Values[0].(nbt.Compound)
	if id, _ := item.GetString("id"); id != "stone" {
		t.Fatalf("id=%q", id)
	}
}

func TestSNBTStringEscapes(t *testing.T) {
	tag, err := nbt.ParseSNBT(`{msg:"say \"hi\"\nnext"}`)
	if err != nil {
		t.Fatal(err)
	}
	c := tag.(nbt.Compound)
	s, _ := c.GetString("msg")
	if s != "say \"hi\"\nnext" {
		t.Fatalf("got %q", s)
	}
}
