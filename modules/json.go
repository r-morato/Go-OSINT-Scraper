package modules

import (
	"encoding/json"
	"io"
	"time"
)

// JSONReport is the machine-readable form of a scan, written by --json.
// Sections that weren't scanned are left out, as are empty fields, so the
// output stays easy to pipe into jq or another tool. A field ending in
// "_error" means that check couldn't run; it isn't the same as "nothing found".
type JSONReport struct {
	Generated string          `json:"generated"`
	Domain    *DomainResult   `json:"domain,omitempty"`
	Username  *UsernameResult `json:"username,omitempty"`
}

// NewJSONReport builds the report for whatever was scanned.
func NewJSONReport(domain DomainResult, username UsernameResult, now time.Time) JSONReport {
	r := JSONReport{Generated: now.UTC().Format(time.RFC3339)}
	if domain.Domain != "" {
		r.Domain = &domain
	}
	if username.Username != "" {
		r.Username = &username
	}
	return r
}

// WriteJSON writes the report as indented JSON followed by a newline.
func WriteJSON(w io.Writer, report JSONReport) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // keep URLs and harvested text readable
	return enc.Encode(report)
}
