// 在本目录运行 go generate，再运行 go run . 查询生成的实体表。
package main

//go:generate python3 ../../resourcegen/generate.py --lock ../mappings.lock.json --topic entities --out generated

import (
	"fmt"
	"log"
	"os"

	"neomega-converter-core/mapping/entities"
)

func main() {
	data, err := os.ReadFile("generated/entities.json.gz")
	if err != nil {
		log.Fatal(err)
	}
	table, err := entities.Open(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(table.Names.HasBedrockID("chicken"))
}
