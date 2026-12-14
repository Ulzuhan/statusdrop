package handlers

import (
	_ "embed"
	"net/http"
	"strings"

	"github.com/Ulzuhan/statusdrop/internal/auth"
)

// The KaiCorp Labs chrome: the app switcher in the header and the family
// links in the footer, with LinkUp's markup and classes. They show only when
// KAICORP_FOOTER_LINKS is set. No script is required: the switcher is a native
// popover, and the browser reports its expanded state to assistive tech.

//go:embed assets/kaicorp-mark.png
var kaicorpMark []byte

type kcTool struct {
	name, url string
}

// Legacy footer links. The shared selector is generated independently.
var kcTools = []kcTool{
	{"TabUp", "https://tabup.kaicorplabs.com"},
	{"QR-Forge", "https://qr.kaicorplabs.com"},
	{"DocDrop", "https://docdrop.kaicorplabs.com"},
	{"SecretDrop", "https://secret.kaicorplabs.com"},
	{"Pixelforge", "https://pixel.kaicorplabs.com"},
	{"LinkUp", "https://link.kaicorplabs.com"},
	{"TripPanel", "https://trippanel.kaicorplabs.com"},
	{"StatusDrop", ""},
}

const (
	kcAccountURL = "https://account.kaicorplabs.com/"
	kcHomeURL    = "https://kaicorplabs.com/"
)

// chromeCSS is shared by every page: colour tokens for light and dark, the
// account actions and the footer.
const chromeCSS = `:root{color-scheme:light dark;--line:#e5e7eb;--line-2:#d1d5db;--bg-2:#fff;--bg-3:#f3f4f6;--text:#222;--text-2:#555;--text-3:#6b7280;--accent:#2563eb;--accent-soft:rgba(37,99,235,.1);--font-mono:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}` +
	`@media(prefers-color-scheme:dark){:root{--line:#333;--line-2:#444;--bg-2:#1b1b1b;--bg-3:#262626;--text:#e0e0e0;--text-2:#aaa;--text-3:#8f8f8f;--accent:#60a5fa;--accent-soft:rgba(96,165,250,.14)}}` +
	`.board{margin:2rem auto;padding:0 1rem}.board h1.brand{margin:0 0 1.5rem;font-size:1.5rem}` +
	`.kn .kn-controls>.admin{display:inline-flex;align-items:center;padding:0 12px;min-height:40px;border:1px solid var(--kn-line);border-radius:9px}.kn .admin svg{display:none}` +
	`.kn .profile .kn-pop{right:0;padding:6px;width:210px}.kn .profile strong{display:block;overflow-wrap:anywhere;padding:10px}.kn .profile button{width:100%}` +
	`@media(max-width:640px){.kn .kn-controls>.admin{padding:0 10px;min-width:44px;justify-content:center}.kn .admin span{display:none}.kn .admin svg{display:block}}` +
	`.ftr{margin-top:2.5rem;padding-top:1rem;border-top:1px solid var(--line);font-size:.8rem;color:var(--text-2)}` +
	`.ftr-inner{display:flex;flex-direction:column;align-items:center;gap:.75rem;text-align:center}` +
	`.ftr a{color:var(--text-2);text-decoration:none}.ftr a:hover{color:var(--text);text-decoration:underline}` +
	`.ftr a:focus-visible{outline:2px solid var(--accent);outline-offset:2px;border-radius:2px}` +
	`.ftr-by{display:inline-flex;align-items:center;gap:.5rem;flex:none;white-space:nowrap}.ftr-by img{width:18px;height:18px;border-radius:4px}.ftr-by strong{font-weight:600;color:var(--text)}` +
	`.ftr-nav{display:flex;flex-wrap:wrap;align-items:center;justify-content:center;gap:.35rem 1rem}` +
	`@media (min-width:640px){.ftr-inner{flex-direction:row;justify-content:space-between;text-align:left}.ftr-nav{justify-content:flex-end}}` +
	`.ftr-current{color:var(--text);font-weight:600;text-decoration:underline;text-decoration-thickness:2px;text-underline-offset:4px}` +
	`.ftr-sep{color:var(--line-2);user-select:none}` +
	`.page-links{display:flex;gap:1rem;flex-wrap:wrap;margin-top:2.5rem;font-size:.85rem}.page-links a{color:var(--text-2)}`

// writeFooter closes the page with the KaiCorp Labs credit and, when the
// family chrome is on, the other tools with StatusDrop marked as current.
func (h *Handler) writeFooter(b *strings.Builder, p preferences) {
	t := messages[p.language]
	home := kcHomeURL
	if p.language != "en" {
		home += p.language + "/"
	}
	b.WriteString(`<footer class="ftr"><div class="ftr-inner">` +
		`<a href="` + home + `" class="ftr-by"><img src="/static/kaicorp-mark.png" alt="" width="18" height="18"><span>` + t["by"] + ` <strong>KaiCorp Labs</strong></span></a>`)
	if h.cfg.FooterLinks {
		b.WriteString(`<nav class="ftr-nav" aria-label="` + t["family"] + `">`)
		for _, t := range kcTools {
			if t.url == "" {
				b.WriteString(`<span class="ftr-current" aria-current="page">` + t.name + `</span>`)
				continue
			}
			b.WriteString(`<a href="` + p.path(t.url) + `">` + t.name + `</a>`)
		}
		b.WriteString(`<span class="ftr-sep" aria-hidden="true">·</span>` +
			`<a href="` + kcAccountURL + `">` + t["accountLink"] + `</a><a href="` + home + `privacy/">` + t["privacy"] + `</a></nav>`)
	}
	b.WriteString(`</div></footer>`)
}

// hasSessionCookie says whether the browser carries a session, without
// checking it against the provider: enough to ask the other tools for SSO,
// and cheap enough for every visit to the public page.
func hasSessionCookie(r *http.Request) bool {
	c, err := r.Cookie(auth.SessionCookieName)
	return err == nil && c.Value != ""
}

func (h *Handler) kaicorpMark(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(kaicorpMark)
	}
}
