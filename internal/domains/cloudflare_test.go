package domains

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fixtureRoundTrip func(*http.Request) (*http.Response, error)

func (f fixtureRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestFirstCNAMEOnly(t *testing.T) {
	for _, tt := range []struct {
		body, want string
		invalid    bool
	}{
		{`{"Status":0,"Answer":[{"name":"s.example.com.","type":5,"data":"Pages.EXAMPLE.net."},{"name":"pages.example.net","type":5,"data":"origin.example.net"}]}`, "pages.example.net", false},
		{`{"Status":0,"Answer":[{"name":"other.example.org.","type":5,"data":"pages.example.net"}]}`, "", false},
		{`{"Status":3}`, "", false},
		{`{"Status":2}`, "", true},
		{`{}`, "", true},
	} {
		c := cloudflare{token: "private", client: &http.Client{Transport: fixtureRoundTrip(func(req *http.Request) (*http.Response, error) {
			if req.URL.Host != "cloudflare-dns.com" || req.URL.Query().Get("type") != "CNAME" || req.URL.Query().Get("name") != "s.example.com" || req.Header.Get("Authorization") != "" {
				t.Error("unexpected DNS query")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tt.body))}, nil
		})}}
		name, e := c.Destination(t.Context(), "s.example.com")
		if name != tt.want || (e != nil) != tt.invalid {
			t.Fatalf("%s %v", name, e)
		}
	}
}
func TestVerifyResponseOverTLS(t *testing.T) {
	a := Binding{Space: "a", Host: "a.example.org"}
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != ProbePath || r.Host != a.Host || r.TLS == nil {
			t.Error("unexpected probe")
		}
		_, _ = io.WriteString(w, routingKey(a.Space, a.Host))
	}))
	defer s.Close()
	if err := probe(t.Context(), a, s.Client(), s.URL); err != nil {
		t.Fatal(err)
	}
	if err := probe(t.Context(), Binding{Space: "b", Host: a.Host}, s.Client(), s.URL); err == nil {
		t.Fatal("accepted another page")
	}
}
