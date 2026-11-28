package web

import (
	"regexp"
	"testing"
)

// Every remote script/stylesheet must be pinned with Subresource Integrity.
func TestRemoteAssetsHaveSRI(t *testing.T) {
	html, err := Templates.ReadFile("templates/index.html")
	if err != nil {
		t.Fatal(err)
	}
	tags := regexp.MustCompile(`(?s)<(script|link)\b[^>]*https://[^>]*>`).FindAll(html, -1)
	if len(tags) == 0 {
		t.Fatal("expected remote assets in index.html")
	}
	for _, tag := range tags {
		if !regexp.MustCompile(`integrity="sha(384|512)-[A-Za-z0-9+/=]+"`).Match(tag) ||
			!regexp.MustCompile(`crossorigin="anonymous"`).Match(tag) {
			t.Errorf("missing SRI/crossorigin: %s", tag)
		}
	}
}
