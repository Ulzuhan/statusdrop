package spaces

import (
	"bytes"
	_ "embed"
	"html/template"
	"slices"
	"strings"
	"time"
)

//go:embed mail.txt
var copyText string

//go:embed mail.html
var mailHTML string
var mailTemplate = template.Must(template.New("message").Parse(mailHTML))
var translations = func() map[string]map[string]string {
	t := map[string]map[string]string{}
	for i, lang := range []string{"es", "en", "fr", "de"} {
		t[lang] = map[string]string{}
		for line := range strings.Lines(strings.TrimSpace(copyText)) {
			fields := strings.Split(strings.TrimSpace(line), "|")
			t[lang][fields[0]] = fields[i+1]
		}
	}
	return t
}()

type Letter struct {
	LogoBase64 string `json:"-"`
	Subject    string `json:"subject"`
	Body       string `json:"body"`
	Text       string `json:"-"`
}
type content struct {
	Logo   template.URL
	Accent string
	Message
	T                                                                  map[string]string
	Heading, Explanation, Action, URL, Manage, Cancel, Foot, Color, At string
}

func Render(m Message, origin string) (Letter, error) {
	t := translations[m.Lang]
	if t == nil {
		return Letter{}, ErrInput
	}
	base := origin + "/s/" + m.Space + "?lang=" + m.Lang
	team := origin + "/app?lang=" + m.Lang + "&space=" + m.Space
	c := content{Message: m, T: t, URL: base, Action: t["viewBoard"], Color: "#08785e", At: time.Unix(m.Created, 0).UTC().Format("2006-01-02 · 15:04 UTC")}
	var logo string
	if d := m.Design; d != nil && m.Token != "" {
		if !hexColor.MatchString(d.Accent) {
			return Letter{}, ErrInput
		}
		c.Accent = d.Accent
		if d.Logo != "" {
			// Only the validated PNG payload from page_design can be embedded.
			if !strings.HasPrefix(d.Logo, pngPrefix) {
				return Letter{}, ErrInput
			}
			if origin == "" {
				c.Logo = template.URL(d.Logo)
			} else {
				c.Logo = template.URL("cid:statusdrop-logo")
				logo = strings.TrimPrefix(d.Logo, pngPrefix)
			}
		}
		if d.Slug != "" {
			c.URL = origin + "/s/" + d.Slug + "?lang=" + m.Lang
		}
	}
	if m.Channel != "" && m.Token == "" {
		c.Foot = t["whyTeam"] + " " + m.Workspace
		c.URL = team + "&view=alertas"
		c.Action = t["notices"]
		if m.Kind == "down" {
			m.Kind = "internal"
		} else if m.Kind == "up" {
			m.Kind = "back"
		}
	} else {
		c.Foot = t["whyMail"] + " " + m.Workspace + "."
		c.Manage = base + "#/manage/" + m.Token
		c.Cancel = base + "#/cancel/" + m.Token
	}
	switch m.Kind {
	case "internal":
		c.Heading = t["internalDown"]
		c.Explanation = t["internalDescription"]
		c.Color = "#bf3547"
	case "slow":
		c.Heading = t["slow"]
		c.Explanation = t["slowText"]
		c.Color = "#a95109"
	case "down":
		c.Heading = t["incidentSubject"]
		c.Explanation = t["problemText"]
		c.Color = "#bf3547"
	case "back", "up":
		c.Heading = t["upTitle"]
		c.Explanation = t["upText"]
	case "invite":
		c.Heading = t["invited"] + " " + m.Workspace
		c.Explanation = t["inviteText"]
		c.Action = t["acceptIt"]
		c.URL = team
		c.Foot = t["ignore"]
	case "test":
		c.Heading = t["testTitle"]
		c.Explanation = t["testBody"]
		c.Color = "#2664bc"
	case "maint":
		c.Heading = t["planned"]
		c.Explanation = t["scheduledText"]
		c.Color = "#2664bc"
	case "confirm":
		c.Heading = t["confirmTitle"]
		c.Explanation = t["confirmText"]
		c.Action = t["confirmIt"]
		c.URL = base + "#/confirm/" + m.Token
		c.Foot = t["ignore"]
		c.Manage = ""
	case "manage":
		c.Heading = t["manageSub"]
		c.Explanation = t["returning"]
		c.Action = t["manageSub"]
		c.URL = c.Manage
		c.Manage = ""
	default:
		return Letter{}, ErrInput
	}
	if origin == "" {
		c.URL = "#"
		if c.Manage != "" {
			c.Manage = "#"
			c.Cancel = "#"
		}
	}
	var buf bytes.Buffer
	if err := mailTemplate.Execute(&buf, c); err != nil {
		return Letter{}, err
	}
	subject := c.Heading
	if m.Monitor != "" && m.Kind != "confirm" && m.Kind != "maint" {
		subject += " · " + m.Monitor
	}
	return Letter{LogoBase64: logo, Subject: subject, Body: buf.String(), Text: strings.Join([]string{c.Workspace + " · " + subject, c.Rule, c.Host, c.Explanation, c.At, c.URL}, "\n")}, nil
}

func (b *Board) Preview(kind, item, lang string) (Letter, error) {
	if b.Settings == nil {
		return Letter{}, ErrDenied
	}
	m := Message{Kind: kind, Space: b.ID, Workspace: b.Name, Lang: lang, Created: b.Now}
	if kind == "internal" || kind == "test" || kind == "back" || kind == "invite" || kind == "slow" {
		m.Channel = "email"
	} else {
		m.Token = "preview"
		if b.Design != nil {
			m.Design = b.Design
			m.Workspace = b.Settings.PublicTitle
		}
	}
	var id, ruleID string
	for _, v := range b.Settings.Alerts.Logs {
		if v.Key == item {
			id = v.ID
			ruleID = v.Rule
			m.Created = v.Created
			break
		}
	}
	ids := b.Settings.Public
	if kind == "maint" {
		for _, w := range b.Settings.Alerts.Slots {
			if (item == "" || item == w.ID) && w.Announce {
				m.Detail = windowDetail(w)
				ids = nil
				for _, mid := range w.IDs {
					if slices.Contains(b.Settings.Public, mid) {
						ids = append(ids, mid)
					}
				}
				break
			}
		}
	}
	if kind != "invite" {
		for _, v := range b.Monitors {
			if m.Channel != "" {
				if id != "" && v.ID != id {
					continue
				}
				m.Monitor = v.Name
				m.Host = v.Target
				for _, r := range b.Settings.Alerts.Rules {
					if (ruleID == "" || r.ID == ruleID) && slices.Contains(r.IDs, v.ID) {
						m.Rule = r.Name
						break
					}
				}
				break
			}
			if !slices.Contains(ids, v.ID) {
				continue
			}
			if m.Monitor != "" {
				m.Monitor += " · "
			}
			m.Monitor += b.Design.label(v.ID, v.Name)
			if kind != "maint" && kind != "confirm" {
				break
			}
		}
	}
	return Render(m, "")
}
