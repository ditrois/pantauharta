// elhkpn-fetch stages one public LHKPN HTML announcement for human review.
// It neither submits searches nor imports candidates into the public catalogue.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"pantauharta/sources/elhkpn"
	"time"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("elhkpn-fetch", flag.ContinueOnError)
	flags.SetOutput(stderr)
	source := flags.String("url", "", "explicit public report URL; defaults to the landing page for an access check")
	input := flags.String("html", "", "offline HTML saved through the normal access flow; requires -url")
	save := flags.Bool("save", false, "save an unreviewed candidate (default: dry-run, no files)")
	output := flags.String("out", "", "new candidate JSON path; requires -save; never overwrites")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 1
	}
	if flags.NArg() != 0 || *save != (*output != "") || (*input != "" && *source == "") {
		fmt.Fprintln(stderr, "Use -save with -out together. Offline -html requires its exact -url. No positional arguments.")
		return 1
	}
	if *source == "" {
		*source = elhkpn.LandingURL
	}
	if _, err := elhkpn.PublicURL(*source); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var result elhkpn.Result
	var err error
	if *input != "" {
		var file *os.File
		file, err = os.Open(*input)
		if err == nil {
			var body []byte
			body, err = io.ReadAll(io.LimitReader(file, elhkpn.MaxBytes+1))
			_ = file.Close()
			if err == nil {
				result, err = elhkpn.Parse(body, *source, time.Now())
			}
		}
	} else {
		result, err = elhkpn.NewFetcher().Fetch(context.Background(), *source, time.Now())
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	// A safe summary only: never print raw HTML, hidden tokens or personal inputs.
	summary := map[string]any{"state": result.State, "reason": result.Reason, "sourceUrl": result.SourceURL,
		"contentSha256": result.SHA256, "processedAt": result.ProcessedAt, "fetchedAt": result.FetchedAt, "acquisition": result.Acquisition, "coverage": result.Coverage,
		"candidateCount": len(result.Candidates), "requiresReview": true, "dryRun": !*save}
	if result.State != "candidates" {
		_ = json.NewEncoder(stdout).Encode(summary)
		return 2
	}
	if *save {
		if err := elhkpn.Stage(*output, result); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		summary["savedTo"] = *output
	}
	if err := json.NewEncoder(stdout).Encode(summary); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
