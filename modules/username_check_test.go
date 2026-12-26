package modules

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProfileURLEscapesUsername(t *testing.T) {
	cases := map[string]string{
		"johndoe":        "https://github.com/johndoe",
		"john.doe_99":    "https://github.com/john.doe_99",
		"torvalds/linux": "https://github.com/torvalds%2Flinux",
		"foo?tab=repos":  "https://github.com/foo%3Ftab=repos",
		"foo#bar":        "https://github.com/foo%23bar",
		"a b":            "https://github.com/a%20b",
	}
	for in, want := range cases {
		if got := profileURL("https://github.com/%s", in); got != want {
			t.Errorf("profileURL(%q) = %q, want %q", in, got, want)
		}
	}
}

// A username containing "/" must not reach a different page on the site and
// get reported as found.
func TestStatusCodeCheckDoesNotFollowSlashIntoAnotherPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only a real profile path and a repo-style path exist on this fake site.
		switch r.URL.EscapedPath() {
		case "/torvalds", "/torvalds/linux":
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	check := statusCodeCheck(srv.URL + "/%s")

	if got := check("torvalds"); !got.Found || got.Error != "" {
		t.Errorf("real user: got %+v, want found", got)
	}
	if got := check("torvalds/linux"); got.Found {
		t.Errorf("username with a slash was reported as found: %+v", got)
	}
	if got := check("torvalds?tab=repos"); got.Found {
		t.Errorf("username with a query string was reported as found: %+v", got)
	}
}

// Only a 404 (or 410) means "not found". A block page, rate limit or server
// error must say "couldn't tell", not a confident "not found".
func TestStatusCodeCheckOnlyTrustsOKAndNotFound(t *testing.T) {
	status := map[string]int{
		"/real": http.StatusOK, "/gone": http.StatusNotFound, "/deleted": http.StatusGone,
		"/blocked": http.StatusForbidden, "/limited": http.StatusTooManyRequests, "/broken": http.StatusBadGateway,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status[r.URL.Path])
	}))
	defer srv.Close()
	check := statusCodeCheck(srv.URL + "/%s")

	if got := check("real"); !got.Found || got.Error != "" {
		t.Errorf("200: got %+v, want found", got)
	}
	for _, name := range []string{"gone", "deleted"} {
		if got := check(name); got.Found || got.Error != "" {
			t.Errorf("%s: got %+v, want a clean not found", name, got)
		}
	}
	for _, name := range []string{"blocked", "limited", "broken"} {
		if got := check(name); got.Found || got.Error == "" {
			t.Errorf("%s (HTTP %d): got %+v, want an undetermined result with an error", name, status["/"+name], got)
		}
	}
}

func TestRedditCheckUsesTheJSONAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.EscapedPath() {
		case "/user/spez/about.json":
			w.Write([]byte(`{"kind": "t2", "data": {"name": "spez"}}`))
		case "/user/nobody/about.json":
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"message": "Not Found", "error": 404}`))
		case "/user/blocked/about.json":
			w.WriteHeader(http.StatusForbidden)
		default: // a block page served with 200
			w.Write([]byte(`<html>whoa there, pardner!</html>`))
		}
	}))
	defer srv.Close()
	old := redditAboutURL
	redditAboutURL = srv.URL + "/user/%s/about.json"
	defer func() { redditAboutURL = old }()

	if got := redditCheck("spez"); !got.Found || got.Error != "" || got.URL != "https://www.reddit.com/user/spez" {
		t.Errorf("real user: got %+v", got)
	}
	if got := redditCheck("nobody"); got.Found || got.Error != "" {
		t.Errorf("missing user should be a clean not found: %+v", got)
	}
	for _, name := range []string{"blocked", "weird"} {
		if got := redditCheck(name); got.Found || got.Error == "" {
			t.Errorf("%s: want undetermined with an error, got %+v", name, got)
		}
	}
	if got := redditCheck("a/b"); got.URL != "https://www.reddit.com/user/a%2Fb" {
		t.Errorf("username must be escaped in the profile URL: %q", got.URL)
	}
}

func TestXIsReportedAsUnverifiable(t *testing.T) {
	got := xCheck("jack")
	if got.Found || got.Error != "" || !got.Unverifiable || got.URL != "https://x.com/jack" {
		t.Errorf("got %+v", got)
	}
}

func TestVariationsUseOnlyVerifiablePlatforms(t *testing.T) {
	names := map[string]bool{}
	for _, p := range reliablePlatformDefs() {
		names[p.Name] = true
	}
	if names["X"] || !names["Reddit"] || !names["GitHub"] {
		t.Errorf("reliable platforms: %v", names)
	}
}
