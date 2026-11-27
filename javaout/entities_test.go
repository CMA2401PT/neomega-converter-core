package javaout

import (
	"neomega-converter-core/internal/testresources"
	"reflect"
	"testing"

	"celler"
	cellerjava "celler/java"
	"celler/java/region"
	"neomega-converter-core/be2je"
	"neomega-converter-core/be2je/blockentities"
	nbt "neomega-nbt/presets/v1"
)

func TestEntitiesRoundTrip(t *testing.T) {
	source := converted(celler.ChunkPos{X: 2, Z: -3}, 0)
	if Entities(source) != nil {
		t.Fatal("empty entities produced a record")
	}
	frame, ok, err := be2je.ConvertBlockEntity(testresources.BedrockToJavaBlockEntities(), "ItemFrame", blockentities.Input{
		Base:        "minecraft:air []",
		SourceState: `minecraft:frame ["facing_direction"=3]`,
		WorldPos:    celler.BlockPos{X: 32, Y: 1, Z: -48},
		Source:      nbt.Compound{},
	})
	if err != nil || !ok {
		t.Fatalf("frame: %v %v", ok, err)
	}
	source.Entities = []nbt.Compound{frame.Entity}
	document := Entities(source)
	data, err := nbt.EncodeDocument(*document, nbt.EncodingBigEndian)
	if err != nil {
		t.Fatal(err)
	}
	record, err := region.Compress(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	world := openJava(t)
	if err = world.WriteRaw(cellerjava.Overworld, cellerjava.Entities, source.Pos, record); err != nil {
		t.Fatal(err)
	}
	if err = world.Flush(); err != nil {
		t.Fatal(err)
	}
	raw, err := world.ReadRaw(cellerjava.Overworld, cellerjava.Entities, source.Pos)
	if err != nil {
		t.Fatal(err)
	}
	data, err = raw.Decode()
	if err != nil {
		t.Fatal(err)
	}
	got, err := nbt.DecodeDocument(data, nbt.EncodingBigEndian)
	if err != nil || !reflect.DeepEqual(got, *document) {
		t.Fatalf("entities=%v err=%v", got, err)
	}
}
