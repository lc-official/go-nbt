# go-nbt

Minecraft **Named Binary Tag (NBT)** library for Go — Java Edition big-endian format.

## Features

- All 13 NBT tag types (including IntArray / LongArray)
- Binary encode / decode (`Marshal` / `Unmarshal`, streaming `Encoder` / `Decoder`)
- Gzip / zlib compression with auto-detect
- Network NBT (unnamed root, Java 1.20.2+)
- SNBT (stringified NBT / Mojangson) parse & stringify
- Struct tags similar to `encoding/json`

## Install

```bash
go get github.com/lc-official/go-nbt
```

## Quick start

```go
package main

import (
	"fmt"

	"github.com/lc-official/go-nbt"
)

func main() {
	c := nbt.Compound{
		"name": nbt.String("Steve"),
		"health": nbt.Float(20),
		"pos": nbt.IntArray{0, 64, 0},
	}

	data, err := nbt.MarshalNamed("player", c)
	if err != nil {
		panic(err)
	}

	name, out, err := nbt.DecodeCompound(data)
	if err != nil {
		panic(err)
	}
	fmt.Println(name, out.String())
}
```

### Gzip (level.dat style)

```go
data, _ := nbt.MarshalCompress(c, nbt.Gzip)

var decoded nbt.Compound
_ = nbt.UnmarshalAuto(data, &decoded)
```

### Struct tags

```go
type Player struct {
	Name   string  `nbt:"name"`
	Health float32 `nbt:"health"`
	Ignored int    `nbt:"-"`
	Empty  string  `nbt:"empty,omitempty"`
}

data, _ := nbt.Marshal(Player{Name: "Alex", Health: 20})
var p Player
_ = nbt.Unmarshal(data, &p)
```

### SNBT

```go
c, _ := nbt.ParseCompoundSNBT(`{id:"minecraft:stone",Count:64b}`)
fmt.Println(nbt.SNBT(c))
```

## API overview

| Function | Purpose |
|---|---|
| `Marshal` / `Unmarshal` | Named root binary NBT |
| `MarshalNetwork` / `UnmarshalNetwork` | Unnamed root (protocol) |
| `MarshalCompress` / `UnmarshalAuto` | With gzip/zlib |
| `DecodeCompound` | Decode root compound + name |
| `ParseSNBT` / `SNBT` | Stringified NBT |
| `NewEncoder` / `NewDecoder` | Streaming IO |

## Tag types

| ID | Type | Go type |
|---|---|---|
| 0 | TAG_End | (internal) |
| 1 | TAG_Byte | `Byte` / `int8` / `bool` |
| 2 | TAG_Short | `Short` / `int16` |
| 3 | TAG_Int | `Int` / `int32` |
| 4 | TAG_Long | `Long` / `int64` |
| 5 | TAG_Float | `Float` / `float32` |
| 6 | TAG_Double | `Double` / `float64` |
| 7 | TAG_Byte_Array | `ByteArray` / `[]byte` |
| 8 | TAG_String | `String` / `string` |
| 9 | TAG_List | `List` / `[]T` |
| 10 | TAG_Compound | `Compound` / `map` / `struct` |
| 11 | TAG_Int_Array | `IntArray` / `[]int32` |
| 12 | TAG_Long_Array | `LongArray` / `[]int64` |

## License

MIT
