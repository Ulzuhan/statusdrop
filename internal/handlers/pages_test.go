package handlers

import (
	"strings"
	"testing"
)

func TestMessageCatalogs(t *testing.T) {
	for _, lang := range []string{"en", "es", "fr", "de"} {
		catalog := messages[lang]
		if len(catalog) == 0 || len(catalog) != len(messages["en"]) {
			t.Errorf("incomplete %s catalog", lang)
		}
		for k := range messages["en"] {
			if strings.TrimSpace(catalog[k]) == "" {
				t.Errorf("missing %s.%s", lang, k)
			}
		}
	}
}

func TestSummaryRequiresMeasurements(t *testing.T) {
	good := monitorStatus{Status: "operational", Active: true}
	missing := monitorStatus{Status: "no_data", Active: true}
	paused := monitorStatus{Status: "paused"}
	for _, tc := range []struct {
		rows        []monitorStatus
		open        int
		title, icon string
	}{
		{nil, 0, "titleEmpty", "⚪"},
		{[]monitorStatus{missing}, 0, "titleNone", "⚪"},
		{[]monitorStatus{{Status: "no_data", Active: true, Up24h: 1}}, 0, "noRecent", "⚪"},
		{[]monitorStatus{paused}, 0, "titlePaused", "⚪"},
		{[]monitorStatus{good, paused}, 0, "titlePartial", "⚪"},
		{[]monitorStatus{good, missing}, 0, "titlePartial", "⚪"},
		{[]monitorStatus{good, good}, 0, "titleGood", "🟢"},
		{[]monitorStatus{paused}, 1, "titleIssue", "🔴"},
		{[]monitorStatus{missing, paused}, 2, "titleIssues", "🔴"},
	} {
		title, icon := summary(tc.rows, tc.open)
		if title != tc.title || icon != tc.icon {
			t.Errorf("got (%s, %s), want (%s, %s)", title, icon, tc.title, tc.icon)
		}
	}
}
