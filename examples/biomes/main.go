// 在本目录运行 go generate，再运行 go run . 查询生成的群系表。
package main

//go:generate python3 ../../resourcegen/generate.py --lock ../mappings.lock.json --topic biomes --out generated

import (
	"fmt"
	"log"
	"os"

	"neomega-converter-core/mapping/biomes"
)

func main() {
	data, err := os.ReadFile("generated/biomes.json.gz")
	if err != nil {
		log.Fatal(err)
	}
	table, err := biomes.Open(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(table.JavaName(1))
}
