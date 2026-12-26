package modules

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func decode(t *testing.T, d DomainResult, u UsernameResult) map[string]any {
	t.Helper()
	var buf bytes.Buffer
	when := time.Date(2026, 11, 29, 13, 0, 0, 0, time.FixedZone("BST", 3600))
	if err := WriteJSON(&buf, NewJSONReport(d, u, when)); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(buf.String(), "}\n") {
		t.Errorf("output should end with a newline for shell use: %q", buf.String()[buf.Len()-5:])
	}
	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, buf.String())
	}
	return out
}

func TestJSONReportDomainFields(t *testing.T) {
	out := decode(t, DomainResult{
		Domain:      "example.com",
		DNSRecords:  []string{"93.184.216.34"},
		TLSError:    "certificate expired",
		Subdomains:  []SubdomainCheck{{Name: "www.example.com", Found: true}, {Name: "dev.example.com", Found: false}},
		GeoIPs:      []GeoIPInfo{{IP: "93.184.216.34", Country: "United States"}},
		OpenPorts:   []int{80, 443},
		SocialLinks: []string{"https://example.com/?a=1&b=2"},
	}, UsernameResult{})

	if out["generated"] != "2026-11-29T12:00:00Z" {
		t.Errorf("generated should be UTC RFC 3339, got %v", out["generated"])
	}
	if _, ok := out["username"]; ok {
		t.Error("username section should be left out when no --user was given")
	}
	d := out["domain"].(map[string]any)
	for _, key := range []string{"domain", "dns_records", "tls_error", "subdomains", "geoip", "open_ports", "social_links"} {
		if _, ok := d[key]; !ok {
			t.Errorf("missing %q in %v", key, d)
		}
	}
	for _, key := range []string{"mx_records", "whois", "whois_error", "headers"} {
		if _, ok := d[key]; ok {
			t.Errorf("empty field %q should be left out", key)
		}
	}
	subs := d["subdomains"].([]any)
	if miss := subs[1].(map[string]any); miss["found"] != false {
		t.Errorf("found=false must be kept, got %v", miss)
	}
	if got := d["social_links"].([]any)[0]; got != "https://example.com/?a=1&b=2" {
		t.Errorf("URLs should not be HTML-escaped, got %v", got)
	}
}

func TestJSONReportUsernameFields(t *testing.T) {
	out := decode(t, DomainResult{}, UsernameResult{
		Username: "johndoe",
		Platforms: []PlatformCheck{
			{Platform: "GitHub", URL: "https://github.com/johndoe", Found: true},
			{Platform: "GitLab", URL: "https://gitlab.com/johndoe", Error: "could not determine (HTTP 429)"},
			{Platform: "X", URL: "https://x.com/johndoe", Unverifiable: true},
		},
		Variations:       []string{"johndoe1"},
		VariationMatches: []VariationMatch{{Username: "johndoe1", Platform: "GitHub", URL: "https://github.com/johndoe1"}},
	})

	if _, ok := out["domain"]; ok {
		t.Error("domain section should be left out when no --domain was given")
	}
	u := out["username"].(map[string]any)
	platforms := u["platforms"].([]any)
	gitlab := platforms[1].(map[string]any)
	if gitlab["found"] != false || gitlab["error"] != "could not determine (HTTP 429)" {
		t.Errorf("undetermined result should keep found=false and its error: %v", gitlab)
	}
	if x := platforms[2].(map[string]any); x["unverifiable"] != true || x["found"] != false {
		t.Errorf("X should be marked unverifiable, not found: %v", x)
	}
	if _, ok := platforms[0].(map[string]any)["unverifiable"]; ok {
		t.Error("unverifiable should be left out for normal checks")
	}
	if m := u["variation_matches"].([]any)[0].(map[string]any); m["username"] != "johndoe1" || m["platform"] != "GitHub" {
		t.Errorf("variation match fields: %v", m)
	}
}
