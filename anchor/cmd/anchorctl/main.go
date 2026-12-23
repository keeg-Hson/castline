package main

import (
	"anchor.example.com/anchor/internal/anchor"
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "mint" {
		fmt.Fprintln(os.Stderr, "usage: anchorctl mint (local demo only)")
		os.Exit(2)
	}
	t, e := anchor.Mint(5 * time.Minute)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	fmt.Println(t.Value)
}
