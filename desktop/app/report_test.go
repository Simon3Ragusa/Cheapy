package app

import (
	"strings"
	"testing"
)

func TestReportText(t *testing.T) {
	got, err := reportText(ReportIn{Description: "  L'export non trova\r\nle spese  ", Technical: true}, "1.2.0", "darwin/arm64", "it")
	want := ReportMarker + "\nL'export non trova\nle spese\n---\nVersione 1.2.0 · darwin/arm64 · lingua it"
	if err != nil || got != want {
		t.Errorf("text:\n%q\nwant\n%q (%v)", got, want, err)
	}
	if got, _ := reportText(ReportIn{Description: "Qualcosa non va qui"}, "1.2.0", "x", "it"); strings.Contains(got, "1.2.0") {
		t.Errorf("technical details without consent: %q", got)
	}
	if _, err := reportText(ReportIn{Description: " corto "}, "", "", ""); err == nil {
		t.Error("too short accepted")
	}
	if _, err := reportText(ReportIn{Description: strings.Repeat("è", ReportMaxLen+1)}, "", "", ""); err == nil {
		t.Error("too long accepted")
	}
}

func TestReportsEnabled(t *testing.T) {
	defer func(v string) { ReportBot = v }(ReportBot)
	for name, want := range map[string]bool{"": false, "CheapyReportsBot": true, "ft_reports_bot": true,
		"someone": false, "bad name_bot": false, "@ft_bot": false, "ab_bot": true} {
		ReportBot = name
		if reportsEnabled() != want {
			t.Errorf("%q: %v", name, !want)
		}
	}
	ReportBot = ""
	if err := (&App{}).ReportProblem(ReportIn{Description: "una descrizione lunga"}); err == nil {
		t.Error("sent with reports off")
	}
}
