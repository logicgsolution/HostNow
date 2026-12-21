package server

import (
	"bytes"
	"html/template"
	"math"
	"net/http"
	"strconv"

	"hostnow/core/internal/auth"
	"hostnow/core/internal/brand"
)

var welcomePage = template.Must(template.New("welcome").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Name}}</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#f6f6f0;color:#142b29;font-family:system-ui,sans-serif;display:grid;min-height:100vh;min-height:100dvh;place-items:center}
main{width:min(100%,460px);padding:16px}article{--accent:{{.Accent}};--ink:{{.Ink}};border-radius:22px;overflow:hidden;background:white;box-shadow:0 8px 48px #12332a11;text-align:center}
.banner{text-align:left}.cover{height:160px;background:var(--accent);position:relative;overflow:hidden}
.cover:before,.cover:after{content:"";position:absolute;width:260px;height:260px;border-radius:50%;border:30px solid #ffffff25;transform:rotate(-12deg);top:-104px;right:-90px}
.cover:after{width:170px;height:170px;left:-100px;top:40px;border-width:40px}
.cover img{position:relative;width:100%;height:100%;object-fit:cover;z-index:1}
section{padding:0 28px 32px;position:relative;z-index:2}.logo{display:inline-grid;place-items:center;width:88px;height:88px;overflow:hidden;vertical-align:top;margin-top:-44px;border-radius:24px;border:5px solid #fff;background:var(--accent);color:var(--ink);font-size:34px;font-weight:700}
.logo img{width:100%;height:100%;object-fit:contain;background:white;min-width:0;min-height:0}
h1{font-size:1.6rem;line-height:1.3;margin:18px 0 10px}p{white-space:pre-line;line-height:1.65;color:#526662;margin:0}section{overflow-wrap:anywhere}a{display:block;text-align:center;padding:15px;background:var(--accent);color:var(--ink);font-weight:650;border-radius:12px;text-decoration:none;margin-top:25px}
</style></head><body><main><article class="{{.Layout}}"><div class="cover">{{if .Cover}}<img src="/_hostnow/welcome/cover" alt="">{{end}}</div>
<section><div class="logo">{{if .Logo}}<img src="/_hostnow/welcome/logo" alt="">{{else}}{{.Letter}}{{end}}</div>
<h1 dir="auto">{{.Name}}</h1><p dir="auto">{{.Message}}</p><a href="/">{{.Button}}</a></section></article></main><script src="/_hostnow/welcome/table.js"></script></body></html>`))

func mountWelcome(mux *http.ServeMux, m *auth.Manager, b *brand.Brand) {
	if len(b.Accent) != 7 || b.Name == "" {
		mux.HandleFunc("/join", m.HandleJoin)
		return
	}
	color, err := strconv.ParseUint(b.Accent[1:], 16, 32)
	if err != nil {
		mux.HandleFunc("/join", m.HandleJoin)
		return
	}
	linear := func(x uint64) float64 {
		c := float64(x&255) / 255
		if c <= .04045 {
			return c / 12.92
		}
		return math.Pow((c+.055)/1.055, 2.4)
	}
	ink := "#ffffff"
	if .2126*linear(color>>16)+.7152*linear(color>>8)+.0722*linear(color) > .179 {
		ink = "#000000"
	}
	var page bytes.Buffer
	err = welcomePage.Execute(&page, struct {
		*brand.Brand
		Ink, Letter string
	}{b, ink, string([]rune(b.Name)[0])})
	if err != nil {
		mux.HandleFunc("/join", m.HandleJoin)
		return
	}
	mux.HandleFunc("/join", m.HandleWelcomeJoin)
	asset := func(path, mime string, src []byte) {
		mux.Handle("GET /_hostnow/welcome"+path, m.RequireGuestSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "private, no-store")
			w.Header().Set("Content-Type", mime)
			_, _ = w.Write(src)
		})))
	}
	asset("", "text/html; charset=utf-8", page.Bytes())
	asset("/table.js", "application/javascript; charset=utf-8", []byte(`if(location.hash.startsWith("#table="))document.querySelector("a").hash=location.hash;`))
	if len(b.Logo) > 0 {
		asset("/logo", "image/png", b.Logo)
	}
	if len(b.Cover) > 0 {
		asset("/cover", "image/jpeg", b.Cover)
	}
}
