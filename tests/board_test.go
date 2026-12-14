package tests

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ulzuhan/statusdrop/internal/database"
)

func TestBoardSnapshotAndFallback(t *testing.T) {
	r, _, db := testRouterDev(t)
	const name = "Test <strong> & \"monitor\""
	m, err := database.CreateMonitorWithVisibility(db, name, "http", "https://example.org/no-public-target", 30, 1)
	if err != nil {
		t.Fatal(err)
	}
	private, err := database.CreateMonitorWithVisibility(db, "Internal only", "tcp", "localhost:6543", 30, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ lang, heading, formError string }{
		{"en", "Awaiting data", "Invalid input. Check the form fields."},
		{"es", "Sin datos todavía", "Revisa los campos del formulario."},
		{"fr", "En attente de données", "Vérifiez les champs du formulaire."},
		{"de", "Noch keine Daten", "Bitte prüfe die Eingaben."},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			query := "?kc_theme=dark&lang=" + tc.lang
			page := getBody(t, r, "/"+query, nil)
			if strings.Contains(page, private.ID) || strings.Contains(page, private.Name) || strings.Contains(page, m.Target) || strings.Contains(page, private.Target) {
				t.Fatal("public document contains an internal monitor or probe target")
			}
			_, attr, ok := strings.Cut(page, `data-snapshot="`)
			encoded, markup, end := strings.Cut(attr, `"`)
			var snapshot struct {
				Monitors []struct{ ID, Name, Status string }
			}
			if !ok || !end || json.Unmarshal([]byte(html.UnescapeString(encoded)), &snapshot) != nil || len(snapshot.Monitors) != 1 {
				t.Fatal("invalid public snapshot")
			}
			got := snapshot.Monitors[0]
			if got.ID != m.ID || got.Name != name || got.Status != "no_data" {
				t.Fatal("inconsistent snapshot")
			}
			if !strings.Contains(markup, html.EscapeString(name)) || !strings.Contains(markup, tc.heading) || strings.Contains(markup, name) {
				t.Fatal("inconsistent HTML fallback")
			}
			admin := getBody(t, r, "/admin"+query+"&err=invalid_input", nil)
			if !strings.Contains(admin, `action="/admin/ui/monitors`+html.EscapeString(query)+`"`) || !strings.Contains(admin, `role="alert">`+tc.formError) {
				t.Fatal("missing localized error or form action")
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+query+"&sso=1", nil))
			if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/admin"+query {
				t.Fatalf("unexpected redirect %d %q", rec.Code, rec.Header().Get("Location"))
			}
		})
	}
}
