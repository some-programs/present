package main

import (
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

// docCSSCandidates returns the candidate style sheet paths for docFile in its
// directory, in the order they should be loaded: style.css first, then slide.css
// or article.css depending on the document type, and finally <name>.<ext>.css.
func docCSSCandidates(docFile string) []string {
	dir := path.Dir(docFile)
	base := path.Base(docFile)
	var candidates []string
	candidates = append(candidates, path.Clean(path.Join(dir, "style.css")))
	switch path.Ext(docFile) {
	case ".slide":
		candidates = append(candidates, path.Clean(path.Join(dir, "slide.css")))
	case ".article":
		candidates = append(candidates, path.Clean(path.Join(dir, "article.css")))
	}
	candidates = append(candidates, path.Clean(path.Join(dir, base+".css")))
	return slices.Compact(candidates)
}

// docCSSFiles returns the existing style sheet files in fsys for docFile, in
// the order of docCSSCandidates.
func docCSSFiles(fsys fs.FS, docFile string) []string {
	var files []string
	for _, candidate := range docCSSCandidates(docFile) {
		fi, err := fs.Stat(fsys, candidate)
		if err == nil && !fi.IsDir() {
			files = append(files, candidate)
		}
	}
	return files
}

// docCSSHrefs returns the URLs to link to the style sheet files from docFile.
// Since all candidate style sheets live in the same directory as docFile, each
// href is the base name of the style sheet.
func docCSSHrefs(docFile string, cssFiles []string) []string {
	var hrefs []string
	for _, f := range cssFiles {
		hrefs = append(hrefs, path.Base(f))
	}
	return hrefs
}

// cssURLRE matches url(...) declarations in CSS.
var cssURLRE = regexp.MustCompile(`(?i)url\(\s*(?:'([^']*)'|"([^"]*)"|([^'")\s]*))\s*\)`)

// isHiddenPath reports whether any path component starts with '.' or '_'.
func isHiddenPath(p string) bool {
	for _, part := range strings.Split(p, "/") {
		if strings.HasPrefix(part, ".") || strings.HasPrefix(part, "_") {
			return true
		}
	}
	return false
}

// cssAssetFiles returns the paths in fsys of local files referenced by url(...)
// declarations in the style sheet at cssFile. It uses fs.Sub on cssFile's
// directory to restrict asset access strictly to its subtree.
func cssAssetFiles(fsys fs.FS, cssFile string) ([]string, error) {
	data, err := fs.ReadFile(fsys, cssFile)
	if err != nil {
		return nil, err
	}
	matches := cssURLRE.FindAllSubmatch(data, -1)
	if len(matches) == 0 {
		return nil, nil
	}
	dir := path.Dir(cssFile)
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		return nil, err
	}
	var assets []string
	for _, m := range matches {
		raw := string(m[1])
		if raw == "" {
			raw = string(m[2])
		}
		if raw == "" {
			raw = string(m[3])
		}
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.HasPrefix(raw, "#") || strings.HasPrefix(raw, "//") {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" {
			continue
		}
		ref := path.Clean(u.Path)
		if !fs.ValidPath(ref) || isHiddenPath(ref) {
			continue
		}
		if fi, err := fs.Stat(sub, ref); err == nil && !fi.IsDir() {
			assets = append(assets, path.Clean(path.Join(dir, ref)))
		}
	}
	slices.Sort(assets)
	return slices.Compact(assets), nil
}
