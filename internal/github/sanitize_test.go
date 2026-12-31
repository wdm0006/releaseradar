package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const clipboardEscape = "\x1b]52;c;cHduZWQ=\x07"

func hasControl(s string) bool {
	return strings.ContainsAny(s, "\x1b\x07\u009b\u009d")
}

func TestStripControlKeepsTextNewlinesAndTabs(t *testing.T) {
	if got := StripControl("a\tb\nc é 🚀\u009b31m\x7f" + clipboardEscape); got != "a\tb\nc é 🚀31m]52;c;cHduZWQ=" {
		t.Errorf("StripControl = %q", got)
	}
}

func TestParseChangelogEntriesStripsEscapeSequences(t *testing.T) {
	entries := ParseChangelogEntries("## 1.0.0"+clipboardEscape+"\n\nfixed"+clipboardEscape+"\n", "a/b", "")
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if e := entries[0]; hasControl(e.Name+e.TagName+e.Body) || !strings.Contains(e.Body, "fixed") {
		t.Errorf("entry = %+v", e)
	}
}

func TestFetchedTextStripsEscapeSequences(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/releases") {
			_ = json.NewEncoder(w).Encode([]Release{{Name: clipboardEscape, TagName: "v1" + clipboardEscape, Body: "b" + clipboardEscape}})
			return
		}
		_ = json.NewEncoder(w).Encode(RepoInfo{Description: clipboardEscape, Homepage: clipboardEscape, Topics: []string{clipboardEscape}})
	}))
	defer srv.Close()
	withTestServer(t, srv, time.Second)

	releases, err := FetchReleases("a/b")
	if err != nil || len(releases) != 1 {
		t.Fatalf("FetchReleases = %v, %v", releases, err)
	}
	if r := releases[0]; r.Repo != "a/b" || hasControl(r.Name+r.TagName+r.Body) {
		t.Errorf("release = %+v", r)
	}

	info, err := FetchRepoInfo("a/b")
	if err != nil {
		t.Fatal(err)
	}
	if hasControl(info.Description + info.Homepage + info.Topics[0]) {
		t.Errorf("info = %+v", info)
	}
}
