// Package domains maps verified custom hostnames to public workspaces only.
package domains

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
)

const schema = `
CREATE TABLE IF NOT EXISTS public_domain (
 space_id TEXT PRIMARY KEY REFERENCES space(id),
 host TEXT NOT NULL, token TEXT NOT NULL, remote TEXT NOT NULL,
 stage TEXT NOT NULL, issue TEXT NOT NULL, revision TEXT NOT NULL,
 created INTEGER NOT NULL, due INTEGER NOT NULL, live INTEGER NOT NULL,
 checked INTEGER NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS reserved_host ON public_domain(host) WHERE stage!='txt';
CREATE INDEX IF NOT EXISTS domain_schedule ON public_domain(due);`

var (
	ErrDenied = errors.New("denied")
	ErrInput  = errors.New("invalid")
	ErrTaken  = errors.New("taken")
	ErrStale  = errors.New("conflict")
	ErrPage   = errors.New("emptyPage")
	ErrBusy   = errors.New("busy")
	ErrGone   = errors.New("gone")
)

type Binding struct {
	Space    string `json:"-"`
	Host     string `json:"host"`
	Token    string `json:"token,omitempty"`
	Remote   string `json:"-"`
	Stage    string `json:"stage"`
	Issue    string `json:"issue,omitempty"`
	Revision string `json:"revision"`
	Created  int64  `json:"created"`
	Due      int64  `json:"-"`
	Live     bool   `json:"live"`
	Checked  int64  `json:"checked"`
}
type State struct {
	Binding
	Target    string `json:"target"`
	Local     bool   `json:"local"`
	URL       string `json:"url,omitempty"`
	Published bool   `json:"published"`
}
type Command struct {
	Action     string `json:"action"`
	Host       string `json:"host"`
	Revision   string `json:"revision"`
	Simulation string `json:"simulation"`
}
type Quota struct {
	Used      int  `json:"used"`
	Allocated int  `json:"allocated"`
	HardCap   int  `json:"hard_cap"`
	Exceeded  bool `json:"exceeded"`
}
type Provider interface {
	Owns(context.Context, Binding) (bool, error)
	Destination(context.Context, string) (string, error)
	Capacity(context.Context) (Quota, error)
	Create(context.Context, string) (string, error)
	Status(context.Context, Binding) (string, string, error)
	Probe(context.Context, Binding) error
	Delete(context.Context, Binding) error
}

// Implemented only by the local test harness. A live provider never accepts test commands.
type Simulator interface {
	Simulate(Binding, string) error
	PreviewURL(string) string
}
type Manager struct {
	db           *sql.DB
	provider     Provider
	target, zone string
	grants       map[string]string
	gate         sync.Mutex
}

func New(db *sql.DB, provider Provider, target, zone string, grants map[string]string) (*Manager, error) {
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Manager{db: db, provider: provider, target: target, zone: zone, grants: grants}, nil
}

// ApprovedHost is empty unless the operator granted this workspace a specific hostname.
func (m *Manager) ApprovedHost(space string) string {
	return m.grants[space]
}

func Normalize(host string) (string, error) {
	name, err := idna.Lookup.ToASCII(strings.TrimSpace(host))
	name = strings.TrimSuffix(strings.ToLower(name), ".")
	if err != nil || len(name) > 241 || name == "" || strings.HasSuffix(name, ".") || strings.Contains(name, "..") || net.ParseIP(name) != nil {
		return "", ErrInput
	}
	for _, label := range strings.Split(name, ".") {
		if len(label) == 0 || len(label) > 63 {
			return "", ErrInput
		}
	}
	root, err := publicsuffix.EffectiveTLDPlusOne(name)
	if err != nil || root == name {
		return "", ErrInput
	}
	ext := name[strings.LastIndexByte(name, '.')+1:]
	if strings.Trim(ext, "0123456789") == "" {
		return "", ErrInput
	}
	return name, nil
}
func (m *Manager) validate(s string) (string, error) {
	host, e := Normalize(s)
	if e != nil {
		return "", e
	}
	if host == m.zone || strings.HasSuffix(host, "."+m.zone) || host == m.target {
		return "", ErrTaken
	}
	if _, local := m.provider.(Simulator); local {
		if !strings.HasSuffix(host, ".example") {
			return "", ErrInput
		}
	} else if _, icann := publicsuffix.PublicSuffix(host); !icann {
		return "", ErrInput
	}
	return host, nil
}
func (m *Manager) read(space string) (Binding, error) {
	b := Binding{Space: space}
	err := m.db.QueryRow("SELECT host,token,remote,stage,issue,revision,created,due,live,checked FROM public_domain WHERE space_id=?", space).Scan(&b.Host, &b.Token, &b.Remote, &b.Stage, &b.Issue, &b.Revision, &b.Created, &b.Due, &b.Live, &b.Checked)
	if errors.Is(err, sql.ErrNoRows) {
		return Binding{Space: space, Stage: "new"}, nil
	}
	return b, err
}
func (m *Manager) save(b *Binding, delay time.Duration) error {
	if b.Stage == "new" {
		_, err := m.db.Exec("DELETE FROM public_domain WHERE space_id=?", b.Space)
		return err
	}
	b.Revision = uuid.NewString()
	b.Due = time.Now().Add(delay).Unix()
	_, err := m.db.Exec(`INSERT INTO public_domain(space_id,host,token,remote,stage,issue,revision,created,due,live,checked)
 VALUES (?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(space_id) DO UPDATE SET
 host=excluded.host,token=excluded.token,remote=excluded.remote,stage=excluded.stage,issue=excluded.issue,
 revision=excluded.revision,created=excluded.created,due=excluded.due,live=excluded.live,checked=excluded.checked`,
		b.Space, b.Host, b.Token, b.Remote, b.Stage, b.Issue, b.Revision, b.Created, b.Due, b.Live, b.Checked)
	return err
}
func (m *Manager) state(space string, published bool) (State, error) {
	b, err := m.read(space)
	s := State{Binding: b, Target: m.target, Published: published}
	sim, local := m.provider.(Simulator)
	s.Local = local
	if b.Stage != "txt" && b.Stage != "reverify" {
		s.Token = ""
	}
	if b.Stage == "ready" && time.Since(time.Unix(b.Checked, 0)) > 30*time.Minute {
		s.Stage = "issuing"
		s.Issue = "api"
	}
	if s.Stage == "ready" && published {
		s.URL = "https://" + b.Host + "/"
		if local {
			s.URL = sim.PreviewURL(b.Host)
		}
	}
	return s, err
}

func (m *Manager) Do(ctx context.Context, owner, space string, c *Command) (State, error) {
	approved := m.ApprovedHost(space)
	if approved == "" {
		return State{}, ErrDenied
	}
	var published bool
	err := m.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM scope WHERE space_id=s.id AND published=1) FROM space s WHERE id=? AND owner=?`, space, owner).Scan(&published)
	if err != nil || owner == "" {
		return State{}, ErrDenied
	}
	if c == nil {
		return m.state(space, published)
	}
	if !m.gate.TryLock() {
		return State{}, ErrBusy
	}
	defer m.gate.Unlock()
	b, err := m.read(space)
	if err != nil {
		return State{}, err
	}
	if c.Revision != b.Revision {
		return State{}, ErrStale
	}
	if !published && c.Action != "remove" {
		return State{}, ErrPage
	}
	ctx, cancel := context.WithTimeout(ctx, 9*time.Second)
	defer cancel()
	switch c.Action {
	case "start":
		if b.Stage != "new" {
			return State{}, ErrStale
		}
		host, e := m.validate(c.Host)
		if e != nil {
			return State{}, e
		}
		if host != approved {
			return State{}, ErrDenied
		}
		var n int
		if e = m.db.QueryRow("SELECT count(*) FROM public_domain WHERE host=? AND stage!='txt'", host).Scan(&n); e != nil {
			return State{}, e
		}
		if n > 0 {
			return State{}, ErrTaken
		}
		b = Binding{Space: space, Host: host, Stage: "txt", Token: "sd-verify=" + uuid.NewString(), Created: time.Now().Unix()}
		err = m.save(&b, 48*time.Hour)
	case "check":
		if b.Stage == "new" || b.Stage == "removing" {
			return State{}, ErrStale
		}
		if c.Simulation != "" {
			sim, ok := m.provider.(Simulator)
			if !ok || sim.Simulate(b, c.Simulation) != nil {
				return State{}, ErrInput
			}
		}
		err = m.reconcile(ctx, &b)
	case "remove":
		if b.Stage == "new" {
			return State{}, ErrStale
		}
		err = m.remove(ctx, &b)
	default:
		return State{}, ErrInput
	}
	if err != nil {
		return State{}, err
	}
	return m.state(space, published)
}

func (m *Manager) remove(ctx context.Context, b *Binding) error {
	if b.Remote != "" {
		b.Stage = "removing"
		if err := m.save(b, time.Minute); err != nil {
			return err
		}
		if err := m.provider.Delete(ctx, *b); err != nil && !errors.Is(err, ErrGone) {
			b.Issue = "api"
			return m.save(b, time.Minute)
		}
	}
	b.Stage = "new"
	return m.save(b, 0)
}

func (m *Manager) reconcile(ctx context.Context, b *Binding) error {
	if b.Stage == "removing" || (!b.Live && time.Since(time.Unix(b.Created, 0)) >= 48*time.Hour) {
		return m.remove(ctx, b)
	}
	retry := func(issue string) error {
		b.Issue = issue
		delay := time.Minute
		if b.Stage == "txt" {
			delay = time.Until(time.Unix(b.Created, 0).Add(48 * time.Hour))
		}
		if b.Stage == "issuing" && issue == "" {
			delay = 20 * time.Second
		}
		return m.save(b, delay)
	}
	if b.Stage == "reverify" {
		ok, err := m.provider.Owns(ctx, *b)
		if err != nil {
			return retry("api")
		}
		if !ok {
			return retry("miss")
		}
		b.Stage = "dns"
		b.Issue = ""
		return m.save(b, time.Minute)
	}
	if b.Stage == "txt" {
		// An earlier request must not provision after an operator changes the grant.
		if m.ApprovedHost(b.Space) != b.Host {
			return retry("review")
		}
		ok, err := m.provider.Owns(ctx, *b)
		if err != nil {
			return retry("api")
		}
		if !ok {
			return retry("miss")
		}
		var other, total int
		err = m.db.QueryRow("SELECT count(*),count(CASE WHEN host=? THEN 1 END) FROM public_domain WHERE stage!='txt'", b.Host).Scan(&total, &other)
		if err != nil {
			return err
		}
		if other > 0 {
			return retry("taken")
		}
		if total >= 10 {
			return retry("quota")
		}
		q, err := m.provider.Capacity(ctx)
		if err != nil {
			return retry("api")
		}
		if q.Exceeded || q.Used < 0 || q.Used >= min(q.Allocated, q.HardCap, 100) {
			return retry("quota")
		}
		// Reserve locally before creating a provider resource. Never claim an unrelated hostname.
		b.Stage = "creating"
		b.Issue = ""
		if err = m.save(b, time.Minute); err != nil {
			return err
		}
		remote, err := m.provider.Create(ctx, b.Host)
		if err != nil || remote == "" {
			if errors.Is(err, ErrTaken) {
				b.Stage = "txt"
				return retry("taken")
			}
			return retry("review")
		}
		b.Remote = remote
		b.Stage = "dns"
		b.Checked = time.Now().Unix()
		return m.save(b, time.Minute)
	}
	if b.Stage == "creating" {
		return retry("review")
	}
	target, err := m.provider.Destination(ctx, b.Host)
	if err != nil {
		return retry("api")
	}
	if target != m.target {
		b.Stage = "dns"
		if b.Live {
			return retry("lost")
		}
		if target == "" {
			return retry("pending")
		}
		return retry("wrong")
	}
	// After a DNS change require the owner's independent proof again.
	if b.Live && b.Stage == "dns" {
		valid, e := m.provider.Owns(ctx, *b)
		if e != nil {
			return retry("api")
		}
		if !valid {
			b.Stage = "reverify"
			b.Token = "sd-verify=" + uuid.NewString()
			return retry("miss")
		}
	}
	host, tls, err := m.provider.Status(ctx, *b)
	if errors.Is(err, ErrGone) {
		b.Stage = "dns"
		return retry("review")
	}
	if err != nil {
		return retry("api")
	}
	b.Stage = "issuing"
	if host != "active" {
		b.Stage = "validating"
	}
	if host != "active" || tls != "active" {
		if strings.Contains(tls, "failed") || strings.Contains(tls, "blocked") || host == "blocked" || host == "moved" {
			return retry("blocked")
		}
		return retry("")
	}
	if err = m.provider.Probe(ctx, *b); err != nil {
		b.Stage = "routing"
		return retry("origin")
	}
	b.Live = true
	b.Stage = "ready"
	b.Issue = ""
	b.Checked = time.Now().Unix()
	return m.save(b, 5*time.Minute)
}
func (m *Manager) Run(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if !m.gate.TryLock() {
			continue
		}
		var space string
		if m.db.QueryRow("SELECT space_id FROM public_domain WHERE due<=? ORDER BY due LIMIT 1", time.Now().Unix()).Scan(&space) == nil {
			if b, err := m.read(space); err == nil {
				c, cancel := context.WithTimeout(ctx, 12*time.Second)
				_ = m.reconcile(c, &b)
				cancel()
			}
		}
		m.gate.Unlock()
	}
}
func routingKey(space, host string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(space+"\n"+host)))
}

// Resolve only a previously bound host. The probe path may be served before the first activation.
func (m *Manager) Resolve(host string, probe bool) (string, string, error) {
	if h, _, e := net.SplitHostPort(host); e == nil {
		host = h
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if _, local := m.provider.(Simulator); local {
		host = strings.TrimSuffix(host, ".localhost")
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return "", "", ErrDenied
	}
	var space, stage string
	var checked int64
	err := m.db.QueryRow(`SELECT space_id,stage,checked FROM public_domain WHERE host=? AND remote!='' AND stage IN ('ready','dns','issuing','validating','routing') AND EXISTS (SELECT 1 FROM scope WHERE space_id=public_domain.space_id AND published=1)`, host).Scan(&space, &stage, &checked)
	if err != nil || m.ApprovedHost(space) != host || (!probe && (stage != "ready" || time.Since(time.Unix(checked, 0)) > 30*time.Minute)) {
		return "", "", ErrDenied
	}
	return space, routingKey(space, host), nil
}
