// 在本目录运行 go generate，再运行 go run . 查询生成的旗帜图案表。
package main

//go:generate python3 ../../resourcegen/generate.py --lock ../mappings.lock.json --topic patterns --out generated

import (
	"fmt"
	"log"
	"os"

	"neomega-converter-core/mapping/bannerpatterns"
)

func main() {
	data, err := os.ReadFile("generated/patterns.json.gz")
	if err != nil {
		log.Fatal(err)
	}
	table, err := bannerpatterns.Open(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(table.JavaName("bo"))
}
