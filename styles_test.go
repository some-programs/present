package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDocCSSCandidates(t *testing.T) {
	tests := []struct {
		docFile string
		want    []string
	}{
		{
			docFile: "intro.slide",
			want:    []string{"style.css", "slide.css", "intro.slide.css"},
		},
		{
			docFile: "post.article",
			want:    []string{"style.css", "article.css", "post.article.css"},
		},
		{
			docFile: "talks/2026/keynote.slide",
			want:    []string{"talks/2026/style.css", "talks/2026/slide.css", "talks/2026/keynote.slide.css"},
		},
		{
			docFile: "docs/blog.article",
			want:    []string{"docs/style.css", "docs/article.css", "docs/blog.article.css"},
		},
	}

	for _, tt := range tests {
		got := docCSSCandidates(tt.docFile)
		if !slices.Equal(got, tt.want) {
			t.Errorf("docCSSCandidates(%q) = %q, want %q", tt.docFile, got, tt.want)
		}
	}
}

func TestDocCSSFiles(t *testing.T) {
	dir := t.TempDir()
	fsys := os.DirFS(dir)

	writeFiles(t, dir, map[string]string{
		"style.css":             "/* root style */",
		"slide.css":             "/* root slide */",
		"article.css":           "/* root article */",
		"talk.slide.css":        "/* talk slide */",
		"post.article.css":      "/* post article */",
		"other.slide.css":       "/* other slide */",
		"sub/style.css":         "/* sub style */",
		"sub/nested.slide.css":  "/* sub nested */",
	})

	// talk.slide should load style.css, slide.css, talk.slide.css (not article.css or other.slide.css)
	gotSlide := docCSSFiles(fsys, "talk.slide")
	wantSlide := []string{"style.css", "slide.css", "talk.slide.css"}
	if !slices.Equal(gotSlide, wantSlide) {
		t.Errorf("docCSSFiles(talk.slide) = %q, want %q", gotSlide, wantSlide)
	}

	// post.article should load style.css, article.css, post.article.css (not slide.css)
	gotArticle := docCSSFiles(fsys, "post.article")
	wantArticle := []string{"style.css", "article.css", "post.article.css"}
	if !slices.Equal(gotArticle, wantArticle) {
		t.Errorf("docCSSFiles(post.article) = %q, want %q", gotArticle, wantArticle)
	}

	// sub/nested.slide should load sub/style.css and sub/nested.slide.css (no sub/slide.css exists)
	gotSub := docCSSFiles(fsys, "sub/nested.slide")
	wantSub := []string{"sub/style.css", "sub/nested.slide.css"}
	if !slices.Equal(gotSub, wantSub) {
		t.Errorf("docCSSFiles(sub/nested.slide) = %q, want %q", gotSub, wantSub)
	}

	// Hrefs check
	gotHrefs := docCSSHrefs("sub/nested.slide", gotSub)
	wantHrefs := []string{"style.css", "nested.slide.css"}
	if !slices.Equal(gotHrefs, wantHrefs) {
		t.Errorf("docCSSHrefs(...) = %q, want %q", gotHrefs, wantHrefs)
	}
}

func TestCSSAssetFiles(t *testing.T) {
	dir := t.TempDir()
	fsys := os.DirFS(dir)

	writeFiles(t, dir, map[string]string{
		"talk/style.css": `
body {
	background-image: url("bg.png");
	background: url('images/pattern.svg?v=1#test');
	list-style: url(bullet.gif);
}
.escape {
	background: url("../outside.png");
	background: url("/root.png");
	background: url("../../etc/passwd");
	background: url(".secret.png");
	background: url("_hidden/logo.png");
}
.remote {
	background: url('https://example.com/ignored.png');
	mask: url("//example.com/ignored2.svg");
	cursor: url("data:image/png;base64,abc");
	filter: url('#filter');
	border-image: url('nonexistent.png');
}
`,
		"talk/bg.png":             "png",
		"talk/images/pattern.svg": "svg",
		"talk/bullet.gif":         "gif",
		"outside.png":             "outside",
		"root.png":                "root",
		"talk/.secret.png":        "secret",
		"talk/_hidden/logo.png":   "hidden",
	})

	got, err := cssAssetFiles(fsys, "talk/style.css")
	if err != nil {
		t.Fatalf("cssAssetFiles: %v", err)
	}
	want := []string{
		filepath.ToSlash(filepath.Join("talk", "bg.png")),
		filepath.ToSlash(filepath.Join("talk", "bullet.gif")),
		filepath.ToSlash(filepath.Join("talk", "images", "pattern.svg")),
	}
	if !slices.Equal(got, want) {
		t.Errorf("cssAssetFiles = %q, want %q", got, want)
	}
}
