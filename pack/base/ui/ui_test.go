package ui

import (
	"context"
	"testing"

	"github.com/lahickey/quire/model"
)

func TestNavActive(t *testing.T) {
	for _, c := range []struct {
		path, href string
		want       bool
	}{
		{"/", "/", true}, {"/a", "/", false},
		{"/project", "/project", true}, {"/project/x", "/project", true}, {"/projects", "/project", false},
	} {
		if navActive(c.path, c.href) != c.want {
			t.Errorf("navActive(%q, %q) = %t", c.path, c.href, !c.want)
		}
	}
}

func TestExternal(t *testing.T) {
	ctx := model.WithChrome(context.Background(), &model.Chrome{BaseURL: "https://example.com"})
	for url, want := range map[string]bool{
		"https://example.com":       false,
		"https://www.example.com/a": false,
		"https://notexample.com":    true,
		"https://github.com/x":      true,
		"/docs":                     false,
		"mailto:a@example.com":      false,
	} {
		if external(ctx, url) != want {
			t.Errorf("external(%q) = %t", url, !want)
		}
	}
	if !external(context.Background(), "https://example.com") {
		t.Error("a full link from a site with no address stayed in the tab")
	}
}
