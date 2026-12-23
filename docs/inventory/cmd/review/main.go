// Command review previews a fictional record in a disposable local inventory.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	inventory "example.com/inventorydemo"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer) error {
	dir, err := os.MkdirTemp("", "inventory-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	a, err := inventory.NewDemoKey()
	if err != nil {
		return err
	}
	b, err := inventory.NewDemoKey()
	if err != nil {
		return err
	}
	d, err := inventory.OpenDemo(dir, a, b)
	if err != nil {
		return err
	}
	defer d.Close()
	s, err := d.SignIn(a)
	if err != nil {
		return err
	}
	draft, err := s.Review(inventory.Record{ID: "demo-01", Label: "Studio tablet"})
	if err != nil {
		return err
	}
	r, err := s.Preview(draft)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "Temporary inventory (deleted on exit)\nID: %s\nLabel: %q\nType APPROVE to save or press Enter to cancel: ", r.ID, r.Label); err != nil {
		return err
	}
	scanner := bufio.NewScanner(in)
	if scanner.Scan() && scanner.Text() == "APPROVE" {
		err = s.Approve(draft)
	} else {
		err = s.Cancel(draft)
	}
	if err != nil {
		return err
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	rows, err := s.List()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Records saved: %d\n", len(rows))
	return err
}
