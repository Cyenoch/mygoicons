// Command catalog regenerates the catalog package's listing.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"

	"github.com/Cyenoch/mygoicons/internal/maint"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "catalog:", err)
		os.Exit(1)
	}
}

func run() error {
	check := flag.Bool("check", false, "check without writing")
	flag.Parse()
	outputs, err := maint.Catalog(".", nil)
	if err != nil {
		return err
	}
	for name, data := range outputs {
		old, err := os.ReadFile(name)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if bytes.Equal(data, old) {
			continue
		}
		if *check {
			return fmt.Errorf("%s is stale", name)
		}
		if err := os.WriteFile(name, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
