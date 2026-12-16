package services

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"

	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/spaces"
)

type intercept func(*http.Request) (*http.Response, error)

func (i intercept) RoundTrip(r *http.Request) (*http.Response, error) { return i(r) }
func TestWorkspaceDestinations(t *testing.T) {
	t.Setenv("STATUSDROP_SMTP_ADDR", "")
	sender, err := NewWorkspaceSender("https://status.example", false)
	if err != nil || sender.EmailEnabled() {
		t.Fatal("mail must be opt-in")
	}
	var target string
	sender.client = &http.Client{Transport: intercept(func(r *http.Request) (*http.Response, error) {
		target = r.URL.Host
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
			t.Fatal("expected JSON POST")
		}
		if target == "discord.com" && body["allowed_mentions"] == nil || target == "api.telegram.org" && body["chat_id"] != "456" || target == "hooks.example" && body["event"] != "test" {
			t.Fatal("incorrect payload")
		}
		return &http.Response{StatusCode: 204, Body: http.NoBody}, nil
	})}
	for _, test := range []struct{ k, v, want string }{
		{"telegram", "123:example/456", "api.telegram.org"},
		{"discord", "https://discord.com/api/webhooks/123/456", "discord.com"},
		{"webhook", "https://hooks.example/endpoint", "hooks.example"},
	} {
		err := sender.Send(t.Context(), spaces.Message{Channel: test.k, Destination: test.v, Kind: "test", Lang: "es"})
		if err != nil || target != test.want {
			t.Fatal(test.k, err)
		}
	}
	for _, kind := range []string{"email", "other"} {
		if sender.Send(t.Context(), spaces.Message{Channel: kind, Kind: "test", Lang: "fr"}) == nil {
			t.Fatal("unexpected success")
		}
	}
}

func TestWorkspaceSMTP(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	t.Setenv("STATUSDROP_SMTP_ADDR", listener.Addr().String())
	t.Setenv("STATUSDROP_SMTP_FROM", "status@example.org")
	t.Setenv("STATUSDROP_SMTP_USER", "")
	if _, err = NewWorkspaceSender("http://localhost", false); err == nil {
		t.Fatal("accepted insecure public origin")
	}
	sender, err := NewWorkspaceSender("http://localhost", true)
	if err != nil {
		t.Fatal(err)
	}
	data := make(chan string, 1)
	go func() {
		conn, e := listener.Accept()
		if e != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
		fmt.Fprint(conn, "220 localhost\r\n")
		scan := bufio.NewScanner(conn)
		for scan.Scan() {
			switch scan.Text() {
			case "DATA":
				fmt.Fprint(conn, "354 send\r\n")
				var raw strings.Builder
				for scan.Scan() && scan.Text() != "." {
					raw.WriteString(scan.Text())
				}
				data <- raw.String()
			case "QUIT":
				fmt.Fprint(conn, "221 end\r\n")
				return
			}
			fmt.Fprint(conn, "250 ok\r\n")
		}
	}()
	m := spaces.Message{Channel: "email", Destination: "reader@example.org", Workspace: "Space", Kind: "confirm", Lang: "fr", Token: "test"}
	if err = sender.Send(t.Context(), m); err != nil {
		t.Fatal(err)
	}
	if raw := <-data; !strings.Contains(raw, "To: reader@example.org") || !strings.Contains(raw, "text/html") || !strings.Contains(raw, "Confirmez") {
		t.Fatal("incorrect mail")
	}
	if err = sender.email(t.Context(), "bad\ncc:x", spaces.Letter{}); err == nil {
		t.Fatal("header injection")
	}
}

func TestInlineLogo(t *testing.T) {
	var buf bytes.Buffer
	mustWrite := writeLetter(&buf, spaces.Letter{Body: "<p>Hello</p>", LogoBase64: "QUJD"})
	if mustWrite != nil {
		t.Fatal(mustWrite)
	}
	m, e := mail.ReadMessage(&buf)
	if e != nil {
		t.Fatal(e)
	}
	kind, p, e := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if e != nil || kind != "multipart/related" {
		t.Fatal(kind, e)
	}
	r := multipart.NewReader(m.Body, p["boundary"])
	part, e := r.NextPart()
	if e != nil {
		t.Fatal(e)
	}
	body, e := io.ReadAll(part)
	if e != nil || string(body) != "<p>Hello</p>" {
		t.Fatal(e)
	}
	part, e = r.NextPart()
	if e != nil || part.Header.Get("Content-ID") != "<statusdrop-logo>" {
		t.Fatal(e)
	}
}
