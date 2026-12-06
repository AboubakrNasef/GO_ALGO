package main

import (
	rec "algo.net/recursive"
	"github.com/domonda/go-pretty"
)

func main() {
	x := rec.StringAnagram("abcd")
	pretty.Print(x)
}
