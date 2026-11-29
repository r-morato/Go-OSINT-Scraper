package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"go-osint-scraper/modules"
)

func withFlags(t *testing.T, json bool, output string) {
	t.Helper()
	oldJSON, oldOutput := jsonOutput, outputPath
	jsonOutput, outputPath = json, output
	t.Cleanup(func() { jsonOutput, outputPath = oldJSON, oldOutput })
}

func TestJSONModeWritesOnlyJSONAndNoReportFile(t *testing.T) {
	report := filepath.Join(t.TempDir(), "osint_report.txt")
	withFlags(t, true, report)

	var stdout bytes.Buffer
	u := modules.UsernameResult{Username: "johndoe", Platforms: []modules.PlatformCheck{{Platform: "GitHub", Found: true}}}
	if err := writeResults(&stdout, modules.DomainResult{}, u, false); err != nil {
		t.Fatal(err)
	}

	var out modules.JSONReport
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("stdout must be pure JSON: %v\n%s", err, stdout.String())
	}
	if out.Username == nil || out.Username.Username != "johndoe" || out.Domain != nil {
		t.Errorf("unexpected report: %+v", out)
	}
	if _, err := os.Stat(report); !os.IsNotExist(err) {
		t.Error("--json without --output must not write the default report file")
	}
}

func TestJSONModeStillWritesReportWhenOutputIsGiven(t *testing.T) {
	report := filepath.Join(t.TempDir(), "scan.txt")
	withFlags(t, true, report)

	var stdout bytes.Buffer
	if err := writeResults(&stdout, modules.DomainResult{Domain: "example.com"}, modules.UsernameResult{}, true); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(stdout.Bytes()) {
		t.Errorf("stdout must stay pure JSON: %s", stdout.String())
	}
	if _, err := os.Stat(report); err != nil {
		t.Errorf("explicit --output should still be written: %v", err)
	}
}

func TestNormalModeUnchanged(t *testing.T) {
	report := filepath.Join(t.TempDir(), "osint_report.txt")
	withFlags(t, false, report)

	var stdout bytes.Buffer
	if err := writeResults(&stdout, modules.DomainResult{}, modules.UsernameResult{Username: "johndoe"}, false); err != nil {
		t.Fatal(err)
	}
	if json.Valid(stdout.Bytes()) || !bytes.Contains(stdout.Bytes(), []byte("Full results saved to")) {
		t.Errorf("normal mode should print the human summary: %q", stdout.String())
	}
	if _, err := os.Stat(report); err != nil {
		t.Errorf("normal mode writes the report by default: %v", err)
	}
}
