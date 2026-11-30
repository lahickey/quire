package model

import (
	"slices"
	"testing"
	"time"
)

func TestTags(t *testing.T) {
	tags := Tags{"lang": {"go", "c"}, "gfx": {" Vulkan "}}
	doc := func(tags ...string) []Document { return []Document{{Slug: "a", Meta: Meta{Tags: tags}}} }
	col, err := Collect(Spec{ID: "x", Tags: tags}, doc("Go", "vulkan"), false)
	if err != nil {
		t.Fatal(err)
	}
	if got := col.Tags(col.Docs()[0]); got[0].Kind != "lang" || got[1].Kind != "gfx" {
		t.Errorf("kinds %v", got)
	}
	if _, err := Collect(Spec{ID: "x", Tags: tags}, doc("golang"), false); err == nil {
		t.Error("a tag outside the vocabulary loaded")
	}
}

func TestExtraIsReadStrictly(t *testing.T) {
	type product struct {
		Links []Link `yaml:"links"`
	}
	docs := []Document{{Slug: "a", Meta: Meta{Extra: map[string]any{"links": []any{map[string]any{"label": "Site", "url": "/x"}}}}}}
	col, err := Collect(Spec{ID: "x"}, docs, false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := col.Extra[product]()
	if err != nil || len(got["a"].Links) != 1 || got["a"].Links[0].URL != "/x" {
		t.Fatalf("extra %+v, %v", got, err)
	}
	if _, err := col.Extra[struct{}](); err == nil {
		t.Error("a key the type does not have was read")
	}
}

func TestLadderIsTheMaster(t *testing.T) {
	for _, c := range []struct {
		master int
		want   []int
	}{
		{2400, []int{64, 128, 232, 408, 680, 1096, 1704, 2400}},
		{1704, []int{64, 128, 232, 408, 680, 1096, 1704}},
		{1100, []int{64, 128, 232, 408, 680, 1100}},
		{50, []int{50}},
	} {
		got := Ladder(c.master)
		if !slices.Equal(got, c.want) {
			t.Errorf("Ladder(%d) = %v, want %v", c.master, got, c.want)
		}
		if slices.Max(got) != c.master {
			t.Errorf("Ladder(%d) tops at %d, not the master", c.master, slices.Max(got))
		}
	}
}

func TestDefaultOrderIsPriorityThenNewestThenSlug(t *testing.T) {
	newer := Date{Time: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)}
	docs := []Document{{Slug: "b"}, {Slug: "new", Meta: Meta{Date: newer}}, {Slug: "a"}, {Slug: "up", Meta: Meta{Priority: 1}}}
	for range 2 {
		col, err := Collect(Spec{ID: "x"}, slices.Clone(docs), false)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, d := range col.Docs() {
			got = append(got, d.Slug)
		}
		if want := []string{"up", "new", "a", "b"}; !slices.Equal(got, want) {
			t.Errorf("read as %v, sorted %v, want %v", docs, got, want)
		}
		slices.Reverse(docs)
	}
}
