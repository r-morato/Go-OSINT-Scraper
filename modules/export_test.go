package modules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReportMarksUnverifiablePlatforms(t *testing.T) {
	out := filepath.Join(t.TempDir(), "report.txt")
	u := UsernameResult{Username: "jack", Platforms: []PlatformCheck{
		{Platform: "GitHub", URL: "https://github.com/jack", Found: true},
		{Platform: "X", URL: "https://x.com/jack", Unverifiable: true},
	}}
	if err := ExportResults(DomainResult{}, u, out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	report := string(b)
	for _, line := range strings.Split(report, "\n") {
		if strings.Contains(line, "x.com/jack") && !strings.Contains(line, "Unverifiable") {
			t.Errorf("X line should say Unverifiable, not Found/Not Found: %q", line)
		}
	}
	if !strings.Contains(report, "Found") {
		t.Errorf("GitHub should still be Found:\n%s", report)
	}
}
