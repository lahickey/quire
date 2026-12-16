package serve

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/lahickey/quire/bundle"
)

func TestRedirect(t *testing.T) {
	hosts := map[string]Host{
		"www.example.com": {To: "https://example.com"},
		"old.example.com": {To: "https://example.com/docs"},
		"was.example.com": {To: "https://example.com/docs", Home: "https://example.com/about"},
	}
	for _, c := range []struct{ method, url, want string }{
		{"GET", "https://www.example.com/a?b=1", "https://example.com/a?b=1"},
		{"GET", "https://www.elsewhere.com/a", ""},
		{"GET", "https://old.example.com/", "https://example.com/docs"},
		{"GET", "https://old.example.com/?q=1", "https://example.com/docs?q=1"},
		{"POST", "https://old.example.com/look", "https://example.com/docs/look"},
		{"GET", "https://was.example.com/?q=1", "https://example.com/about?q=1"},
		{"GET", "https://was.example.com/look", "https://example.com/docs/look"},
		{"GET", "/docs/?x=1", "/docs?x=1"},
		{"POST", "/docs/", ""},
		{"GET", "/", ""},
	} {
		got, _ := Redirect(httptest.NewRequest(c.method, c.url, nil), hosts)
		if got != c.want {
			t.Errorf("%s %s: redirected to %q, want %q", c.method, c.url, got, c.want)
		}
	}
}

func TestPages(t *testing.T) {
	renders := 0
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		renders++
		http.SetCookie(w, &http.Cookie{Name: "id", Value: "first-visitor"})
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write(bytes.Repeat([]byte("page "), 200))
	})
	p := NewPages(1<<20, false)
	get := func(h http.Handler, coding, inm string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/a", nil)
		r.Header.Set("Accept-Encoding", coding)
		r.Header.Set("If-None-Match", inm)
		w := httptest.NewRecorder()
		p.Cached(h.ServeHTTP)(w, r)
		return w
	}
	first := get(page, "br", "")
	again := get(page, "br", "")
	if renders != 1 {
		t.Errorf("rendered %d times for one path and coding", renders)
	}
	if again.Header().Get("Set-Cookie") != "" {
		t.Error("a cached page replayed one visitor's cookie to the next")
	}
	if gz := get(page, "gzip", ""); renders != 2 || gz.Header().Get("ETag") == first.Header().Get("ETag") {
		t.Error("the coding is not part of the cache key and the ETag")
	}
	if w := get(page, "br", first.Header().Get("ETag")); w.Code != http.StatusNotModified {
		t.Errorf("a matching ETag got %d, want 304", w.Code)
	}
	missing := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	n := p.Len()
	get(missing, "br", "")
	if p.Len() != n {
		t.Error("a 404 was stored")
	}
}

func TestAcceptEncoding(t *testing.T) {
	for header, want := range map[string]string{
		"":                  "",
		"gzip":              "gzip",
		"br":                "br",
		"gzip, deflate, br": "br",
		"gzip;q=0, br":      "br",
		"br;q=0, gzip":      "gzip",
		"br;q=0, gzip;q=0":  "",
		"*":                 "br",
		"identity":          "",
		"GZIP":              "gzip",
	} {
		r := httptest.NewRequest("GET", "/", nil)
		if header != "" {
			r.Header.Set("Accept-Encoding", header)
		}
		if got := accepted(r, codings...); got != want {
			t.Errorf("accepted(%q) = %q, want %q", header, got, want)
		}
	}
}

func TestEvictsByBytes(t *testing.T) {
	entry := func(n int) []byte { return make([]byte, n) }
	c := newCache(300, func(b []byte) int { return len(b) })
	c.put("a", entry(100))
	c.put("b", entry(100))
	c.put("c", entry(100))
	if c.used != 300 {
		t.Fatalf("used %d, want 300", c.used)
	}
	c.get("a")
	c.put("d", entry(100))
	if c.used > 300 {
		t.Errorf("used %d, over budget", c.used)
	}
	for key, want := range map[string]bool{"a": true, "b": false, "c": true, "d": true} {
		if _, got := c.get(key); got != want {
			t.Errorf("%q cached = %v, want %v", key, got, want)
		}
	}
	c.put("huge", entry(400))
	if _, ok := c.get("huge"); ok || c.used > 300 {
		t.Errorf("oversized entry admitted (used %d)", c.used)
	}
}

func TestFiles(t *testing.T) {
	const name = "0123456789abcdef0123456789abcdef.webp"
	const clip = "0123456789abcdef0123456789abcdee.mp4"
	b, err := bundle.Open(fstest.MapFS{
		name: {Data: []byte("webp")},
		clip: {Data: []byte("mp4")},
		bundle.JournalFile: {Data: bundle.EncodeJournal([]bundle.Record{
			bundle.Record{Name: "a.jpg", Kind: bundle.KindPicture, Files: []bundle.File{{Name: name, Size: 4}}}.WithPicture(bundle.PictureMeta{Type: "image/webp", Widths: []int{64}}),
			{Name: "a.mp4", Kind: bundle.KindFile, Type: "video/mp4", Files: []bundle.File{{Name: clip, Size: 3}}},
		})},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := Files(b, 0, 0, false)
	for file, want := range map[string]int{
		name:                                    http.StatusOK,
		clip:                                    http.StatusOK,
		"fedcba9876543210fedcba9876543210.webp": http.StatusNotFound,
		"../../etc/passwd":                      http.StatusNotFound,
	} {
		r := httptest.NewRequest("GET", "/_quire/img/x", nil)
		r.SetPathValue("file", file)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: %d, want %d", file, w.Code, want)
		}
	}
}
