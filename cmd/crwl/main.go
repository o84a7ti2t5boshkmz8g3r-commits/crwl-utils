// Command crwl scores a site or API on how ready it is for AI agents. It is a
// thin client over the crwl API (set CRWL_API_BASE to self-host): it sends the
// target, receives the report, and renders it. It exits 0 when the score meets
// the threshold, 2 when it is below, and 1 on a usage or request error, so it
// drops cleanly into CI.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "fix" {
		os.Exit(runFix(os.Args[2:]))
	}
	os.Exit(run())
}

func run() int {
	var (
		asJSON  = flag.Bool("json", false, "print the report as JSON instead of the terminal view")
		out     = flag.String("o", "", "also save the report to a file (JSON if the name ends in .json, else text)")
		minPass = flag.Int("min", 0, "minimum score (0-100) to exit 0; below this exits 2")
		pages   = flag.Int("pages", 0, "maximum pages to crawl (0 = all discovered; 1 = homepage only)")
		timeout = flag.Duration("timeout", 120*time.Second, "overall timeout for the scan request")
		noColor = flag.Bool("no-color", false, "disable ANSI colour in the terminal report")
		summary = flag.Bool("summary", false, "print only the score, layer bars, and check counts")
	)
	flag.Usage = usage
	flag.Parse()

	// Go's flag package stops at the first non-flag argument, so flags after the
	// target would be ignored. Re-parse around the positional so the target can
	// appear anywhere on the line (crwl example.com -o r.json works).
	var target string
	rest := flag.Args()
	for len(rest) > 0 {
		if target != "" {
			fmt.Fprintln(os.Stderr, "crwl: provide exactly one target")
			usage()
			return 1
		}
		target = rest[0]
		flag.CommandLine.Parse(rest[1:])
		rest = flag.Args()
	}
	if target == "" {
		usage()
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	// Scan via the API in the background so we can animate a spinner while it runs.
	sp := newSpinner("scanning " + target)
	sp.start()
	type res struct {
		report *Report
		err    error
	}
	ch := make(chan res, 1)
	go func() {
		r, err := scan(ctx, target, *pages)
		ch <- res{r, err}
	}()
	out0 := <-ch
	sp.finish()

	if out0.err != nil {
		fmt.Fprintf(os.Stderr, "crwl: %v\n", out0.err)
		return 1
	}
	report := out0.report

	// Primary output to stdout.
	if *asJSON {
		if err := writeJSON(os.Stdout, report); err != nil {
			fmt.Fprintf(os.Stderr, "crwl: %v\n", err)
			return 1
		}
	} else if *summary {
		renderSummary(os.Stdout, report, !*noColor && isTerminalFile(os.Stdout))
	} else {
		renderReport(os.Stdout, report, !*noColor && isTerminalFile(os.Stdout))
	}

	// Optional save to a file, in addition to the view above.
	if *out != "" {
		if err := saveReport(*out, report, *asJSON); err != nil {
			fmt.Fprintf(os.Stderr, "crwl: %v\n", err)
			return 1
		}
		fmt.Fprintf(os.Stderr, "report saved to %s\n", *out)
	}

	if report.Score < *minPass {
		return 2
	}
	return 0
}

func writeJSON(w *os.File, report *Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

// saveReport writes the report to path. It emits JSON when -json was set or the
// filename ends in .json, otherwise the plain (uncoloured) terminal view.
func saveReport(path string, report *Report, asJSON bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if asJSON || strings.HasSuffix(strings.ToLower(path), ".json") {
		return writeJSON(f, report)
	}
	renderReport(f, report, false)
	return nil
}

func usage() {
	fmt.Fprint(os.Stderr, `crwl - score a site or API on how ready it is for AI agents

Usage:
  crwl [flags] <url|host>

Examples:
  crwl example.com
  crwl https://example.com --json -o report.json
  crwl example.com --pages 50          # crawl up to 50 pages
  crwl example.com --min 80            # exit 2 if score < 80 (CI gate)
  crwl example.com --summary           # just the score and layer bars

Flags:
`)
	flag.PrintDefaults()
}

// isTerminalFile reports whether f is a character device, so we only animate or
// colour when a human is watching.
func isTerminalFile(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}
