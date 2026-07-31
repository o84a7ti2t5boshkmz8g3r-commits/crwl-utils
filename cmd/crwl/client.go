package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// apiBase is where the CLI sends scans. The scoring engine runs behind this
// API; the CLI never scans locally. Override with CRWL_API_BASE to point at a
// self-hosted backend.
func apiBase() string {
	if v := strings.TrimSpace(os.Getenv("CRWL_API_BASE")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://api.crwl.sh"
}

// get issues a GET against the API and decodes a JSON response into v. A
// non-200 with an {"error": "..."} body is surfaced as that message.
func get(ctx context.Context, path string, q url.Values, v any) error {
	endpoint := apiBase() + path
	if len(q) > 0 {
		endpoint += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "crwl-cli")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach the crwl API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&e)
		if e.Error != "" {
			return fmt.Errorf("%s (status %d)", e.Error, resp.StatusCode)
		}
		return fmt.Errorf("the crwl API returned status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

// scan runs a scan via the API and returns the report.
func scan(ctx context.Context, target string, pages int) (*Report, error) {
	q := url.Values{"url": {target}}
	if pages > 0 {
		q.Set("pages", strconv.Itoa(pages))
	}
	var r Report
	if err := get(ctx, "/v1/scan", q, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// fixFiles runs a scan via the API and returns the report plus the generated
// remedy files.
func fixFiles(ctx context.Context, target string, pages int) (*Report, []FixFile, error) {
	q := url.Values{"url": {target}}
	if pages > 0 {
		q.Set("pages", strconv.Itoa(pages))
	}
	var out struct {
		Report Report    `json:"report"`
		Fixes  []FixFile `json:"fixes"`
	}
	if err := get(ctx, "/v1/fix", q, &out); err != nil {
		return nil, nil, err
	}
	return &out.Report, out.Fixes, nil
}
