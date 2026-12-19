package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"pantauharta/catalog"
	"time"
)

func main() {
	write := flag.Bool("write", false, "persist reviewed additions (default is dry-run)")
	target := flag.String("target", "data/catalog.json", "catalog file")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/catalog-import [-write] reviewed-batch.json")
		os.Exit(1)
	}
	input, e := os.ReadFile(flag.Arg(0))
	if e == nil {
		var result catalog.ImportResult
		result, e = catalog.Import(*target, input, *write, time.Now())
		if e == nil {
			json.NewEncoder(os.Stdout).Encode(result)
			return
		}
	}
	fmt.Fprintln(os.Stderr, e)
	os.Exit(1)
}
