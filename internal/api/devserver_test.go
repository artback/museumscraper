package api

import (
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"museum/internal/models"
	"museum/internal/postgres"
)

// A manual browser-testing server. It is skipped in CI (no DEVSERVER set) and
// exists only so the map's basemap behaviour can be watched in a real browser
// against the real handler without a database.
//
// Run:
//
//	DEVSERVER=1 \
//	DEVSERVER_URL_FILE=/tmp/devsrv-url \
//	DEVSERVER_STOP_FILE=/tmp/devsrv-stop \
//	go test -run TestDevServer -timeout 25m ./internal/api/
//
// It writes the server URL to URL_FILE, serves until STOP_FILE appears, then
// passes and the server closes.
func TestDevServer_ServesTheAppForBrowserTests(t *testing.T) {
	if os.Getenv("DEVSERVER") == "" {
		t.Skip("set DEVSERVER=1 to run the manual browser-test server")
	}

	c := &fakeCatalogue{nearby: []postgres.Hit{
		{ID: 1, Museum: models.Museum{Name: "Louvre Museum", Country: "France", Latitude: 48.86, Longitude: 2.33, Website: "https://louvre.fr"}},
		{ID: 2, Museum: models.Museum{Name: "Musee d'Orsay", Country: "France", Latitude: 48.86, Longitude: 2.32, Website: "https://musee-orsay.fr"}},
		{ID: 3, Museum: models.Museum{Name: "Rijksmuseum", Country: "Netherlands", Latitude: 52.36, Longitude: 4.88, Website: "https://rijksmuseum.nl"}},
	}}

	srv := httptest.NewServer(NewServer(c).Routes())
	defer srv.Close()

	urlFile := os.Getenv("DEVSERVER_URL_FILE")
	stopFile := os.Getenv("DEVSERVER_STOP_FILE")
	if urlFile == "" || stopFile == "" {
		t.Fatal("DEVSERVER_URL_FILE and DEVSERVER_STOP_FILE are required")
	}
	if err := os.WriteFile(urlFile, []byte(srv.URL), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Log("serving " + srv.URL + " until " + stopFile + " appears")

	deadline := time.Now().Add(20 * time.Minute)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(stopFile); err == nil {
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatal("dev server timed out")
}