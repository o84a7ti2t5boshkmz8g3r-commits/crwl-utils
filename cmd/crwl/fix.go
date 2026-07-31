package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// runFix implements `crwl fix <url>`: ask the API to scan the site and return
// a ready-to-commit file for each failing check, then write them to disk.
func runFix(args []string) int {
	fs := flag.NewFlagSet("fix", flag.ExitOnError)
	var (
		outDir  = fs.String("out", "crwl-out", "directory to write generated files into")
		pages   = fs.Int("pages", 0, "maximum pages to crawl (0 = all discovered)")
		timeout = fs.Duration("timeout", 120*time.Second, "overall timeout for the request")
		dryRun  = fs.Bool("dry-run", false, "list what would be generated without writing files")
	)
	fs.Usage = func() {
		fmt.Fprint(os.Stderr, `crwl fix - generate ready-to-commit fixes for a site

Usage:
  crwl fix [flags] <url|host>

Examples:
  crwl fix example.com
  crwl fix example.com -out ./public --dry-run

Flags:
`)
		fs.PrintDefaults()
	}
	_ = fs.Parse(args)

	var target string
	rest := fs.Args()
	for len(rest) > 0 {
		if target != "" {
			fmt.Fprintln(os.Stderr, "crwl: provide exactly one target")
			fs.Usage()
			return 1
		}
		target = rest[0]
		_ = fs.Parse(rest[1:])
		rest = fs.Args()
	}
	if target == "" {
		fs.Usage()
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	sp := newSpinner("scanning " + target)
	sp.start()
	report, files, err := fixFiles(ctx, target, *pages)
	sp.finish()
	if err != nil {
		fmt.Fprintf(os.Stderr, "crwl: %v\n", err)
		return 1
	}

	fmt.Printf("\n  %s  %d/100 (%s), profile %s, %d page(s) scanned\n\n",
		report.Target, report.Score, report.Grade, report.Profile, report.PagesScanned)

	if len(files) == 0 {
		fmt.Println("  nothing to generate: the applicable checks already pass.")
		return 0
	}

	if *dryRun {
		fmt.Printf("  would generate %d file(s) (dry run):\n", len(files))
		for _, f := range files {
			fmt.Printf("    %s\n      %s\n", f.Path, f.Note)
		}
		return 0
	}

	for _, f := range files {
		dest := filepath.Join(*outDir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "crwl: %v\n", err)
			return 1
		}
		if err := os.WriteFile(dest, []byte(f.Contents), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "crwl: %v\n", err)
			return 1
		}
		fmt.Printf("  wrote %s\n      %s\n", dest, f.Note)
	}
	fmt.Printf("\n  %d file(s) written to %s/\n", len(files), *outDir)
	return 0
}
