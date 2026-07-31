package main

import (
	"fmt"
	"io"
	"strings"
)

// ANSI colour codes, used only when output is an interactive terminal.
const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	dim    = "\033[2m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	cyan   = "\033[36m"
)

type painter struct{ on bool }

func (p painter) c(code, s string) string {
	if !p.on {
		return s
	}
	return code + s + reset
}

func gradeColor(g string) string {
	switch g {
	case "A", "B":
		return green
	case "C", "D":
		return yellow
	default:
		return red
	}
}

func sevColor(s string) string {
	switch s {
	case sevCritical:
		return red
	case sevWarn:
		return yellow
	default:
		return dim
	}
}

func renderReport(w io.Writer, r *Report, color bool) {
	p := painter{on: color}
	renderHeader(w, r, p)

	// Per-check lines, in the order the report already sorted them in.
	fmt.Fprintln(w)
	for _, c := range r.Checks {
		mark, code := status(c.Score, c.Bonus)
		fmt.Fprintf(w, "  %s %s %s\n",
			p.c(code, fmt.Sprintf("%-5s", mark)),
			titlePad(c.Title),
			p.c(dim, fmt.Sprintf("[%s]", c.Layer)),
		)
		for _, f := range c.Findings {
			fmt.Fprintf(w, "      %s %s%s\n",
				p.c(sevColor(f.Severity), bullet(f.Severity)),
				f.Message,
				detail(f.Detail, p),
			)
		}
		// A missing scored check is a fix; a missing bonus is an optional add.
		if c.Score < 1 && c.Remedy != "" {
			label := "fix"
			if c.Bonus {
				label = "add"
			}
			fmt.Fprintf(w, "      %s %s\n", p.c(cyan, label), p.c(dim, c.Remedy))
		}
	}

	if len(r.Skipped) > 0 {
		fmt.Fprintf(w, "\n  %s\n", p.c(dim, fmt.Sprintf("not applicable to a %s site: %s", r.Profile, strings.Join(r.Skipped, ", "))))
	}
	fmt.Fprintln(w)
}

// renderHeader prints the identity line, the score line, and the layer bars:
// the part of the report that answers "how ready is this site" at a glance.
func renderHeader(w io.Writer, r *Report, p painter) {
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  %s  %s\n", p.c(bold, "crwl"), p.c(dim, r.Target))
	fmt.Fprintf(w, "  %s %s   %s %s %s\n",
		p.c(bold+gradeColor(r.Grade), fmt.Sprintf("%d/100", r.Score)),
		p.c(gradeColor(r.Grade), "grade "+r.Grade),
		p.c(dim, "profile "+r.Profile),
		p.c(dim, fmt.Sprintf("%d page(s)", r.PagesScanned)),
		p.c(dim, r.ScannedAt.Format("2006-01-02 15:04 MST")),
	)

	fmt.Fprintln(w)
	for _, l := range r.Layers {
		fmt.Fprintf(w, "  %-10s %s %3d\n", titleCase(l.Layer), bar(l.Score, p), l.Score)
	}
}

// renderSummary prints the header plus one line of check counts, for a quick
// look or a CI log where the full per-check detail would be noise.
func renderSummary(w io.Writer, r *Report, color bool) {
	p := painter{on: color}
	renderHeader(w, r, p)

	var pass, warn, fail, bonusEarned, bonusTotal int
	for _, c := range r.Checks {
		if c.Bonus {
			bonusTotal++
			if c.Score >= 1 {
				bonusEarned++
			}
			continue
		}
		switch {
		case c.Score >= 1:
			pass++
		case c.Score > 0:
			warn++
		default:
			fail++
		}
	}

	warnCode, failCode := dim, dim
	if warn > 0 {
		warnCode = yellow
	}
	if fail > 0 {
		failCode = red
	}
	fmt.Fprintf(w, "\n  %s   %s   %s   %s\n\n",
		p.c(green, fmt.Sprintf("%d passed", pass)),
		p.c(warnCode, fmt.Sprintf("%d warned", warn)),
		p.c(failCode, fmt.Sprintf("%d failed", fail)),
		p.c(dim, fmt.Sprintf("bonus %d/%d earned", bonusEarned, bonusTotal)),
	)
}

// status maps a check's score to a short marker and colour. Bonus checks are
// additive-only: a missing one never counts against the grade, so it is shown
// as a neutral "BONUS" (dim when unearned), never a red FAIL that would read as
// a real problem.
func status(score float64, bonus bool) (mark, color string) {
	if bonus {
		switch {
		case score >= 1:
			return "BONUS", green
		case score > 0:
			return "BONUS", yellow
		default:
			return "BONUS", dim
		}
	}
	switch {
	case score >= 1:
		return "PASS", green
	case score > 0:
		return "WARN", yellow
	default:
		return "FAIL", red
	}
}

func bullet(s string) string {
	switch s {
	case sevCritical:
		return "x"
	case sevWarn:
		return "!"
	default:
		return "-"
	}
}

func detail(d string, p painter) string {
	if d == "" {
		return ""
	}
	return "  " + p.c(dim, "("+d+")")
}

// bar renders a 20-cell progress bar for a 0..100 score.
func bar(score int, p painter) string {
	const width = 20
	filled := score * width / 100
	if filled > width {
		filled = width
	}
	code := green
	switch {
	case score < 60:
		code = red
	case score < 80:
		code = yellow
	}
	return p.c(code, strings.Repeat("#", filled)) + p.c(dim, strings.Repeat(".", width-filled))
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func titlePad(s string) string {
	const width = 32
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}
