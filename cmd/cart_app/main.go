package main

import (
	"flag"
	"fmt"
	"log"
)

const (
	expectedFlagsCnt = 3
)

func main() {

	userId := flag.Uint64("user", 0, "userId for add item to cart")
	skuId := flag.Uint64("sku", 0, "skuId for add item to cart")
	skuCount := flag.Uint64("count", 0, "count items")

	flag.Parse()

	flags := flag.NFlag()
	if flags != 3 {
		log.Fatalf("unexpected count of args: %d, want: %d", flags, expectedFlagsCnt)
	}

	fmt.Printf("userId: %d, skuId: %d, skuCount: %d\n", *userId, *skuId, *skuCount)
}
