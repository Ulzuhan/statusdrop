package services

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"os"
	"strings"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/spaces"
	"github.com/google/uuid"
)

type WorkspaceSender struct {
	client                                   *http.Client
	origin, addr, host, from, user, password string
	local                                    bool
}

func NewWorkspaceSender(origin string, dev bool) (*WorkspaceSender, error) {
	s := &WorkspaceSender{client: safeNoRedirectClient, origin: origin, addr: os.Getenv("STATUSDROP_SMTP_ADDR"), from: os.Getenv("STATUSDROP_SMTP_FROM"), user: os.Getenv("STATUSDROP_SMTP_USER"), password: os.Getenv("STATUSDROP_SMTP_PASSWORD")}
	if s.addr == "" {
		return s, nil
	}
	host, _, err := net.SplitHostPort(s.addr)
	from, e := mail.ParseAddress(s.from)
	if err != nil || e != nil || from.Address != s.from || strings.ContainsAny(s.from, "\r\n") || host == "" || !dev && !strings.HasPrefix(origin, "https://") {
		return nil, errors.New("invalid SMTP settings or public URL")
	}
	s.host = host
	s.local = dev && net.ParseIP(host).IsLoopback()
	return s, nil
}
func (s *WorkspaceSender) EmailEnabled() bool { return s.addr != "" }
func (s *WorkspaceSender) Send(ctx context.Context, m spaces.Message) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	letter, err := spaces.Render(m, s.origin)
	if err != nil {
		return err
	}
	if m.Channel == "email" {
		return s.email(ctx, m.Destination, letter)
	}
	url := m.Destination
	var payload any
	switch m.Channel {
	case "telegram":
		token, chat, _ := strings.Cut(url, "/")
		url = "https://api.telegram.org/bot" + token + "/sendMessage"
		payload = map[string]any{"chat_id": chat, "text": letter.Text, "disable_web_page_preview": true}
	case "discord":
		payload = map[string]any{"content": letter.Text, "allowed_mentions": map[string]any{"parse": []string{}}}
	case "webhook":
		payload = map[string]any{"event": m.Kind, "space": m.Workspace, "rule": m.Rule, "monitor": m.Monitor, "timestamp": m.Created, "text": letter.Text}
	default:
		return spaces.ErrInput
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return errors.New("delivery rejected")
	}
	return nil
}

func (s *WorkspaceSender) email(ctx context.Context, to string, letter spaces.Letter) error {
	if !s.EmailEnabled() {
		return errors.New("mail disabled")
	}
	if strings.ContainsAny(to+letter.Subject, "\r\n") {
		return spaces.ErrInput
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err = conn.SetDeadline(deadline); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return err
	}
	defer client.Close()
	if !s.local {
		if err = client.StartTLS(&tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if s.user != "" {
		if err = client.Auth(smtp.PlainAuth("", s.user, s.password, s.host)); err != nil {
			return err
		}
	}
	if err = client.Mail(s.from); err != nil {
		return err
	}
	if err = client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	_, domain, _ := strings.Cut(s.from, "@")
	_, err = fmt.Fprintf(w, "From: StatusDrop <%s>\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@%s>\r\nMIME-Version: 1.0\r\n", s.from, to, mime.QEncoding.Encode("UTF-8", letter.Subject), time.Now().UTC().Format(time.RFC1123Z), uuid.NewString(), domain)
	if err != nil {
		return err
	}
	if err = writeLetter(w, letter); err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	_ = client.Quit()
	return nil
}

// Inline images avoid a remote request from the subscriber's mail client.
func writeLetter(w io.Writer, letter spaces.Letter) error {
	var related *multipart.Writer
	var part io.Writer = w
	if letter.LogoBase64 != "" {
		related = multipart.NewWriter(w)
		if _, err := fmt.Fprintf(w, "Content-Type: multipart/related; boundary=\"%s\"\r\n\r\n", related.Boundary()); err != nil {
			return err
		}
		var err error
		part, err = related.CreatePart(textproto.MIMEHeader{"Content-Type": {"text/html; charset=UTF-8"}, "Content-Transfer-Encoding": {"quoted-printable"}})
		if err != nil {
			return err
		}
	} else if _, err := io.WriteString(w, "Content-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n"); err != nil {
		return err
	}
	enc := quotedprintable.NewWriter(part)
	if _, err := enc.Write([]byte(letter.Body)); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	if related != nil {
		image, err := related.CreatePart(textproto.MIMEHeader{"Content-Type": {"image/png"}, "Content-Transfer-Encoding": {"base64"}, "Content-ID": {"<statusdrop-logo>"}, "Content-Disposition": {"inline"}})
		if err != nil {
			return err
		}
		for start := 0; start < len(letter.LogoBase64); start += 76 {
			data := letter.LogoBase64[start:min(start+76, len(letter.LogoBase64))]
			if _, err := io.WriteString(image, data+"\r\n"); err != nil {
				return err
			}
		}
		return related.Close()
	}
	return nil
}
