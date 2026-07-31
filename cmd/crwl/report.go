package main

import "time"

// Report mirrors the JSON returned by the crwl API's /v1/scan endpoint. The
// CLI is a thin client: the scoring engine runs behind the API, and this is the
// shape it sends back. Extra fields the API may add are ignored on decode.
type Report struct {
	Target       string        `json:"target"`
	Profile      string        `json:"profile"`
	ScannedAt    time.Time     `json:"scanned_at"`
	Score        int           `json:"score"`
	Grade        string        `json:"grade"`
	PagesScanned int           `json:"pages_scanned"`
	Layers       []LayerScore  `json:"layers"`
	Checks       []CheckResult `json:"checks"`
	Skipped      []string      `json:"skipped,omitempty"`
}

// LayerScore is one readiness layer's rolled-up score (0..100).
type LayerScore struct {
	Layer  string  `json:"layer"`
	Score  int     `json:"score"`
	Weight float64 `json:"weight"`
}

// CheckResult is one check's outcome. Score is the fraction of weight earned,
// in [0,1].
type CheckResult struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Layer    string    `json:"layer"`
	Weight   int       `json:"weight"`
	Score    float64   `json:"score"`
	Findings []Finding `json:"findings,omitempty"`
	Remedy   string    `json:"remedy,omitempty"`
	Bonus    bool      `json:"bonus,omitempty"`
}

// Finding is one observation that explains a check's score.
type Finding struct {
	Severity string `json:"severity"`
	Message  string `json:"message"`
	Detail   string `json:"detail,omitempty"`
}

// Severity values, matching the API.
const (
	sevInfo     = "info"
	sevWarn     = "warn"
	sevCritical = "critical"
)

// FixFile is one generated remedy file returned by /v1/fix.
type FixFile struct {
	Path     string `json:"path"`
	Contents string `json:"contents"`
	Note     string `json:"note"`
}
