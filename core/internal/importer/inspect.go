package importer

import (
	"bytes"
	"errors"
	"html"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/tdewolff/parse/v2"
	markup "github.com/tdewolff/parse/v2/html"
	"github.com/tdewolff/parse/v2/js"
)

// Advisory only. Never execute scripts, fetch URLs or return source snippets.
// Structural package and permission checks in Stage remain mandatory.
type Finding struct {
	File string `json:"file"`
	Code string `json:"code"`
	Line int    `json:"line,omitempty"`
}
type Inspection struct {
	DefaultManifest bool      `json:"default_manifest,omitempty"`
	Pages           int       `json:"pages"`
	Scripts         int       `json:"scripts"`
	SDK             bool      `json:"sdk"`
	Findings        []Finding `json:"findings"`
	Partial         bool      `json:"partial"`
}

var externalCall = regexp.MustCompile(`(?i)(?:(?:fetch|import|WebSocket|EventSource|importScripts|sendBeacon)\s*\(|\b(?:from|import)\s+)\s*["'` + "\x60" + `](?:https?:|wss?:)?//`)
var cssURL = regexp.MustCompile(`(?i)url\(\s*['"]?([^)'"]+)|@import\s+['"]([^'"]+)`)
var viewportWidth = regexp.MustCompile(`(?i)(?:^|[,;\s])width\s*=\s*device-width(?:$|[,;\s])`)
var sdkUse = regexp.MustCompile(`\bHostNow\s*\.\s*(?:rt|store|session|newKey)\b`)

func (r *Inspection) add(file, code string, line int) {
	f := Finding{file, code, line}
	for _, old := range r.Findings {
		if f == old {
			return
		}
	}
	if len(r.Findings) >= 32 {
		r.Partial = true
		return
	}
	r.Findings = append(r.Findings, f)
}

func (r *Inspection) asset(tree fs.FS, file, ref string) {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.HasPrefix(ref, "#") {
		return
	}
	u, err := url.Parse(ref)
	if err != nil {
		r.add(file, "invalid_path", 0)
		return
	}
	if u.IsAbs() || u.Host != "" || strings.HasPrefix(ref, "//") {
		r.add(file, "external", 0)
		return
	}
	if u.Path == "/_hostnow/NotoSansThai.woff2" {
		return
	}
	if u.Path == "/_hostnow/sdk.js" {
		return
	}
	base, _, _ := strings.Cut(file, "/")
	dir := strings.TrimPrefix(path.Dir(file), base)
	target := u.Path
	if !strings.HasPrefix(target, "/") {
		target = path.Join("/", dir, target)
	}
	name := path.Join(base, path.Clean(target))
	if stat, err := fs.Stat(tree, name); err != nil || !stat.Mode().IsRegular() {
		r.add(file, "missing_asset", 0)
	}
}

func (r *Inspection) page(tree fs.FS, file string, b []byte) {
	r.Pages++
	lex := markup.NewLexer(parse.NewInputBytes(b))
	var tag string
	var attrs map[string]string
	mobile, script := false, false
	for {
		kind, _ := lex.Next()
		switch kind {
		case markup.ErrorToken:
			if lex.Err() != io.EOF {
				r.add(file, "markup", 0)
			}
			if !mobile {
				r.add(file, "viewport", 0)
			}
			return
		case markup.StartTagToken:
			tag = strings.ToLower(string(lex.Text()))
			attrs = map[string]string{}
		case markup.AttributeToken:
			k := strings.ToLower(string(lex.AttrKey()))
			v := html.UnescapeString(strings.Trim(string(lex.AttrVal()), "'\""))
			attrs[k] = v
			if strings.HasPrefix(k, "on") {
				r.add(file, "inline", 0)
			}
		case markup.StartTagCloseToken, markup.StartTagVoidToken:
			if tag == "meta" && strings.EqualFold(attrs["name"], "viewport") && viewportWidth.MatchString(attrs["content"]) {
				mobile = true
			}
			if tag == "script" {
				typ := strings.ToLower(attrs["type"])
				if src, err := url.Parse(strings.TrimSpace(attrs["src"])); err == nil && src.Scheme == "" && src.Host == "" && src.Path == "/_hostnow/sdk.js" && (typ == "" || typ == "module" || strings.Contains(typ, "javascript")) {
					r.SDK = true
				}
				script = attrs["src"] == "" && (typ == "" || typ == "module" || strings.Contains(typ, "javascript"))
			}
			if tag == "link" && strings.Contains(strings.ToLower(attrs["rel"]), "stylesheet") {
				r.asset(tree, file, attrs["href"])
			}
			if v, ok := attrs["src"]; ok {
				r.asset(tree, file, v)
			}
			for _, key := range []string{"href", "action", "formaction", "poster", "data"} {
				if ref := strings.TrimSpace(attrs[key]); ref != "" {
					if u, err := url.Parse(ref); err == nil && (u.Host != "" || strings.HasPrefix(ref, "//") || strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https")) {
						r.add(file, "external", 0)
					}
				}
			}
			if tag == "base" {
				r.add(file, "invalid_path", 0)
			}
		case markup.TextToken:
			if script && len(bytes.TrimSpace(lex.Text())) > 0 {
				r.add(file, "inline", 0)
			}
		case markup.EndTagToken:
			script = false
		}
	}
}

func (r *Inspection) javascript(file string, b []byte) {
	defer func() {
		if recover() != nil {
			r.Partial = true
			r.add(file, "skipped", 0)
		}
	}()
	r.Scripts++
	if externalCall.Match(b) {
		r.add(file, "external", 0)
	}
	if _, err := js.Parse(parse.NewInputBytes(b), js.Options{}); err != nil {
		var detail *parse.Error
		if errors.As(err, &detail) {
			r.add(file, "syntax", detail.Line)
		} else {
			r.add(file, "syntax", 0)
		}
	}
}

func Inspect(preview *ImportPreview) *Inspection {
	if preview == nil || preview.ConfigOnly {
		return nil
	}
	r := &Inspection{DefaultManifest: preview.DefaultManifest, Findings: []Finding{}}
	root, err := os.OpenRoot(preview.TempDir)
	if err != nil {
		r.Partial = true
		return r
	}
	defer root.Close()
	tree := root.FS()
	budget := int64(4 << 20)
	foundSDK := false
	for _, base := range []string{"public", "admin"} {
		if _, err := fs.Stat(tree, base); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		r.SDK = false
		uses := ""
		err = fs.WalkDir(tree, base, func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			ext := strings.ToLower(path.Ext(file))
			switch ext {
			case ".html", ".htm", ".css", ".mjs", ".js":
			default:
				return nil
			}
			info, err := d.Info()
			if err != nil || info.Size() > budget || info.Size() > 512<<10 {
				r.Partial = true
				r.add(file, "skipped", 0)
				return nil
			}
			budget -= info.Size()
			b, err := fs.ReadFile(tree, file)
			if err != nil {
				return err
			}
			switch ext {
			case ".js", ".mjs":
				if uses == "" && sdkUse.Match(b) {
					uses = file
				}
				r.javascript(file, b)
			case ".css":
				for i, m := range cssURL.FindAllSubmatch(b, 257) {
					if i == 256 {
						r.Partial = true
						break
					}
					if len(m[1]) > 0 {
						r.asset(tree, file, string(m[1]))
					} else {
						r.asset(tree, file, string(m[2]))
					}
				}
			default:
				r.page(tree, file, b)
			}
			return nil
		})
		if err != nil {
			r.Partial = true
		}
		if uses != "" && !r.SDK {
			r.add(uses, "sdk", 0)
		}
		foundSDK = foundSDK || r.SDK
	}
	r.SDK = foundSDK
	return r
}
