package domains

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

type cloudflare struct {
	base, target, token string
	client              *http.Client
}

var errProvider = errors.New("custom domain provider unavailable")
var idPattern = regexp.MustCompile("^[a-fA-F0-9]{32}$")

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// Open is opt-in. No DNS or API access at startup. Credentials stay in the backend.
func Open(db *sql.DB, grants map[string]string) (*Manager, error) {
	target := strings.ToLower(os.Getenv("STATUSDROP_DOMAIN_TARGET"))
	zone := strings.ToLower(os.Getenv("STATUSDROP_DOMAIN_ZONE"))
	zoneID := os.Getenv("STATUSDROP_CF_ZONE_ID")
	path := os.Getenv("STATUSDROP_CF_TOKEN_FILE")
	host, e := Normalize(target)
	if e != nil || target != host || !idPattern.MatchString(zoneID) || zone == "" || !strings.HasSuffix(target, "."+zone) || path == "" {
		return nil, errors.New("invalid custom domain configuration")
	}
	secret, err := os.ReadFile(path)
	if err != nil || len(bytes.TrimSpace(secret)) == 0 {
		return nil, errors.New("custom domain token unavailable")
	}
	provider := &cloudflare{
		base:  "https://api.cloudflare.com/client/v4/zones/" + zoneID + "/custom_hostnames",
		token: strings.TrimSpace(string(secret)), target: target,
		client: &http.Client{Timeout: 5 * time.Second, CheckRedirect: noRedirect},
	}
	return New(db, provider, target, zone, grants)
}

func (c *cloudflare) call(ctx context.Context, method, path string, body, out any) error {
	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return errProvider
		}
		payload = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, payload)
	if err != nil {
		return errProvider
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return errProvider
	}
	defer resp.Body.Close()
	var data struct {
		Success bool
		Result  json.RawMessage
		Errors  []struct{ Code int }
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&data) != nil {
		return errProvider
	}
	if resp.StatusCode == 404 && strings.HasPrefix(path, "/") && len(data.Errors) > 0 {
		return ErrGone
	}
	if resp.StatusCode/100 != 2 || !data.Success {
		return errProvider
	}
	if out != nil && (len(data.Result) == 0 || string(data.Result) == "null" || json.Unmarshal(data.Result, out) != nil) {
		return errProvider
	}
	return nil
}
func (c *cloudflare) Capacity(ctx context.Context) (Quota, error) {
	var origin struct{ Status string }
	if err := c.call(ctx, "GET", "/fallback_origin", nil, &origin); err != nil || origin.Status != "active" {
		return Quota{}, errProvider
	}
	q := Quota{Used: -1}
	if err := c.call(ctx, "GET", "/quota", nil, &q); err != nil || q.Used < 0 || q.Allocated < 1 || q.HardCap < 1 {
		return Quota{}, errProvider
	}
	return q, nil
}

type cfHost struct {
	ID, Hostname, Status string
	SSL                  struct{ Status string }
}

func (c *cloudflare) Create(ctx context.Context, host string) (string, error) {
	var found []cfHost
	if err := c.call(ctx, "GET", "?hostname="+url.QueryEscape(host), nil, &found); err != nil {
		return "", errProvider
	}
	if len(found) != 0 {
		return "", ErrTaken
	}
	payload := map[string]any{"hostname": host, "ssl": map[string]string{"method": "http", "type": "dv"}}
	var r cfHost
	if err := c.call(ctx, "POST", "", payload, &r); err != nil || !idPattern.MatchString(r.ID) || r.Hostname != host {
		return "", errProvider
	}
	return r.ID, nil
}
func (c *cloudflare) Status(ctx context.Context, b Binding) (string, string, error) {
	if !idPattern.MatchString(b.Remote) {
		return "", "", errProvider
	}
	var r cfHost
	if err := c.call(ctx, "GET", "/"+b.Remote, nil, &r); err != nil {
		return "", "", err
	}
	if r.Hostname != b.Host || r.ID != b.Remote {
		return "", "", errProvider
	}
	return r.Status, r.SSL.Status, nil
}
func (c *cloudflare) Delete(ctx context.Context, b Binding) error {
	if _, _, err := c.Status(ctx, b); err != nil {
		return err
	}
	return c.call(ctx, "DELETE", "/"+b.Remote, nil, nil)
}

func (c *cloudflare) Owns(ctx context.Context, b Binding) (bool, error) {
	names, e := net.DefaultResolver.LookupTXT(ctx, "_statusdrop."+b.Host+".")
	if e != nil {
		return false, lookupError(e)
	}
	for _, txt := range names {
		if txt == b.Token {
			return true, nil
		}
	}
	return false, nil
}
func lookupError(err error) error {
	var de *net.DNSError
	if errors.As(err, &de) && de.IsNotFound {
		return nil
	}
	return errProvider
}

// Query the CNAME itself. LookupCNAME follows chains and can hide the first hop.
func (c *cloudflare) Destination(ctx context.Context, host string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://cloudflare-dns.com/dns-query?type=CNAME&name="+url.QueryEscape(host), nil)
	if err != nil {
		return "", errProvider
	}
	req.Header.Set("Accept", "application/dns-json")
	resp, err := c.client.Do(req)
	if err != nil {
		return "", errProvider
	}
	defer resp.Body.Close()
	var data struct {
		Status *int
		Answer []struct {
			Name, Data string
			Type       int
		}
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&data) != nil || data.Status == nil {
		return "", errProvider
	}
	if *data.Status != 0 && *data.Status != 3 {
		return "", errProvider
	}
	for _, a := range data.Answer {
		if a.Type == 5 && strings.EqualFold(strings.TrimSuffix(a.Name, "."), host) {
			return strings.ToLower(strings.TrimSuffix(a.Data, ".")), nil
		}
	}
	return "", nil
}

// Keep the verified host in TLS and HTTP while dialing only the configured provider target.
// Never follow redirects, resolve a user-supplied address for the connection or forward credentials.
func (c *cloudflare) Probe(ctx context.Context, b Binding) error {
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", c.target+".")
	if err != nil {
		return errProvider
	}
	tr := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		d := net.Dialer{Timeout: 2 * time.Second}
		for _, ip := range ips {
			ip = ip.Unmap()
			if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			conn, e := d.DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), "443"))
			if e == nil {
				return conn, nil
			}
		}
		return nil, errProvider
	}}
	return probe(ctx, b, &http.Client{Transport: tr, Timeout: 5 * time.Second, CheckRedirect: noRedirect}, "https://"+b.Host)
}

const ProbePath = "/.well-known/statusdrop"

func probe(ctx context.Context, b Binding, client *http.Client, origin string) error {
	req, e := http.NewRequestWithContext(ctx, "GET", origin+ProbePath, nil)
	if e != nil {
		return errProvider
	}
	req.Host = b.Host
	req.Header.Set("Cache-Control", "no-cache")
	r, e := client.Do(req)
	if e != nil {
		return errProvider
	}
	defer r.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(r.Body, 128))
	if e != nil || r.StatusCode != 200 || string(raw) != routingKey(b.Space, b.Host) {
		return fmt.Errorf("domain route mismatch")
	}
	return nil
}
