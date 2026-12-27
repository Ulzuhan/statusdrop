package handlers

import (
	"embed"
	"encoding/json"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
)

//go:embed assets/header-*.html assets/labels.json assets/kc
var navigation embed.FS

var captions = func() map[string]map[string]string {
	raw, err := navigation.ReadFile("assets/labels.json")
	if err != nil {
		panic(err)
	}
	var values map[string]map[string]string
	if err := json.Unmarshal(raw, &values); err != nil {
		panic(err)
	}
	return values
}()

func navigationFiles() http.Handler {
	root, err := fs.Sub(navigation, "assets/kc")
	if err != nil {
		panic(err)
	}
	return http.StripPrefix("/static/kc/", http.FileServer(http.FS(root)))
}

type preferences struct {
	language, mode, filter string
	text                   map[string]string
	explicit               bool
}

func navigationPreferences(r *http.Request) preferences {
	q := r.URL.Query()
	lang := q.Get("lang")
	if _, ok := captions[lang]; !ok {
		lang = "en"
	}
	mode := q.Get("kc_theme")
	if mode != "dark" && mode != "light" {
		mode = "system"
	}
	filter := q.Get("visibility")
	if filter != "public" && filter != "internal" {
		filter = ""
	}
	return preferences{lang, mode, filter, captions[lang], q.Has("lang") || q.Has("kc_theme")}
}

// Only fixed presentation options can
// reach a link, never arbitrary fields from the incoming request.
func (p preferences) query(lang, mode string) string {
	q := url.Values{"lang": {lang}, "kc_theme": {mode}}
	if p.filter != "" {
		q.Set("visibility", p.filter)
	}
	return "?" + html.EscapeString(q.Encode())
}

func (p preferences) themeCSS(css string) string {
	switch p.mode {
	case "light":
		return strings.ReplaceAll(css, "@media(prefers-color-scheme:dark)", "@media not all")
	case "dark":
		return strings.ReplaceAll(css, "@media(prefers-color-scheme:dark)", "@media all")
	default:
		return css
	}
}

func (h *Handler) writeHeader(b *strings.Builder, p preferences, sso bool, actions string) {
	raw, err := navigation.ReadFile("assets/header-" + p.language + ".html")
	if err != nil {
		panic(err)
	}
	before, rest, _ := strings.Cut(string(raw), "@@begin@@")
	switcher, after, _ := strings.Cut(rest, "@@end@@")
	if !h.cfg.FooterLinks {
		switcher = ""
	}
	q := url.Values{}
	if sso {
		q.Set("sso", "1")
	}
	if p.explicit || p.language != "en" || p.mode != "system" {
		q.Set("lang", p.language)
		q.Set("kc_theme", p.mode)
	}
	dest := ""
	if len(q) > 0 {
		dest = "/?" + html.EscapeString(q.Encode())
	}
	dashboard := p.path("/app")
	brand := dashboard
	if h.spaces == nil {
		// Standalone boards can link to the hosted app without exposing a dead local route.
		brand = p.path("/")
		dashboard = "https://status.kaicorplabs.com" + dashboard
	}
	// Only the two validated presentation choices leave the board. Never copy
	// visibility, the original query string or the sign-in flag into shortcuts.
	labsHint, accountHint := "", ""
	if p.explicit || p.language != "en" || p.mode != "system" {
		labsHint = "?kc_theme=" + p.mode
		accountHint = "?lang=" + p.language + "&amp;kc_theme=" + p.mode
	}
	slots := []string{"@@labs-hint@@", labsHint, "@@account-hint@@", accountHint, "@@oneleft-theme@@", p.mode, "@@destination@@", dest, "@@actions@@", actions,
		"@@dashboard@@", dashboard, "@@public-status@@", p.path("/")}
	for lang := range captions {
		slots = append(slots, "@@locale-"+lang+"@@", p.query(lang, p.mode))
	}
	for _, mode := range []string{"system", "light", "dark"} {
		current := ""
		if mode == p.mode {
			current = " aria-current=\"page\""
		}
		slots = append(slots, "@@mode-"+mode+"@@", p.query(p.language, mode), "@@current-"+mode+"@@", current)
	}
	after = strings.Replace(after, `href="/" class="kn-brand"`, `href="`+brand+`" class="kn-brand"`, 1)
	b.WriteString(strings.NewReplacer(slots...).Replace(before + switcher + after))
}
