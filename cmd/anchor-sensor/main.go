package main

import (
	"anchor.example.com/anchor/internal/recon"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func main() {
	consent := flag.Bool("consent", false, "print local OS, architecture and CPU count")
	flag.Parse()
	if !*consent {
		fmt.Fprintln(os.Stderr, "explicit consent required")
		os.Exit(2)
	}
	if err := json.NewEncoder(os.Stdout).Encode(recon.Local()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
