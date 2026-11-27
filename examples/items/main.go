// 在本目录运行 go generate，再运行 go run . 查询生成的物品表。
package main

//go:generate python3 ../../resourcegen/generate.py --lock ../mappings.lock.json --topic items --out generated

import (
	"fmt"
	"log"
	"os"

	"neomega-converter-core/mapping/items"
)

func main() {
	data, err := os.ReadFile("generated/items.json.gz")
	if err != nil {
		log.Fatal(err)
	}
	table, err := items.Open(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(table.IDs.ToJava("bed", 14))
}
