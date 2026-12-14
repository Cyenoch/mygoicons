package main

import (
	"github.com/Cyenoch/mygoicons/catalog"
	"github.com/Cyenoch/mygoicons/catalog/lucidesvg"
)

func main() {
	println(len(catalog.Lucide().Icons))
	println(lucidesvg.Source("search"))
}
