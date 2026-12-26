// This test is compiled against the Finance Tracker v1.3.0 source on macOS.
package app

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestLegacyMacReleaseUpdate(t *testing.T) {
	asset := os.Getenv("LEGACY_UPDATE_ASSET")
	archive, err := os.ReadFile(asset)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/Simon3Ragusa/FinanceTracker/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"tag_name":"v2.1.1"}`)
	})
	mux.HandleFunc("/Simon3Ragusa/FinanceTracker/releases/download/v2.1.1/SHA256SUMS", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%x  FinanceTracker-mac.zip\n", sha256.Sum256(archive))
	})
	mux.HandleFunc("/Simon3Ragusa/FinanceTracker/releases/download/v2.1.1/FinanceTracker-mac.zip", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, asset)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	Version, Mode = "1.3.0", "window"
	githubAPI, githubDownload = server.URL, server.URL
	a := &App{}
	if version, err := a.Update(); err != nil || version != "2.1.1" {
		t.Fatalf("Update() = %q, %v", version, err)
	}
}
