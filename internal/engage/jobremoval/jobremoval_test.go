package jobremoval

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestParseJobRef(t *testing.T) {
	const slug = "senior-go-engineer-acme-bwbio6jg"
	for _, in := range []string{
		slug,
		"  " + slug + "\n",
		"https://hiremetoday.ca/jobs/" + slug,
		"https://hiremetoday.ca/jobs/" + slug + "/",
		"https://hiremetoday.ca/jobs/" + slug + "/copies?ref=x#top",
		"http://www.hiremetoday.ca/jobs/" + slug,
		"hiremetoday.ca/jobs/" + slug,
		"hiremetoday.ca/jobs/" + slug + "?ref=x",
		"hiremetoday.ca/jobs/" + slug + "#apply",
		"/jobs/" + slug,
		"https://hiremetoday.ca/jobs/SENIOR-GO-ENGINEER-ACME-BWBIO6JG",
	} {
		if got, ok := ParseJobRef(in); !ok || got != slug {
			t.Errorf("ParseJobRef(%q) = %q, %v", in, got, ok)
		}
	}
	for _, in := range []string{
		"", "short", "https://hiremetoday.ca/companies/acme", "https://hiremetoday.ca/", "../../etc/passwd",
		"https://hiremetoday.ca/jobs/", "bad slug with spaces", "drop;table",
	} {
		if got, ok := ParseJobRef(in); ok {
			t.Errorf("ParseJobRef(%q) = %q, want refused", in, got)
		}
	}
}

func TestCloudflarePurgeByPrefix(t *testing.T) {
	var path, auth, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, auth = r.URL.Path, r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = w.Write([]byte(`{"success":true,"errors":[]}`))
	}))
	defer srv.Close()
	p := &cloudflarePurger{zoneID: "z1", token: "tok", host: "hiremetoday.ca", base: srv.URL, http: &http.Client{Timeout: time.Second}}
	if err := p.PurgeJob(context.Background(), "a-job-bwbio6jg"); err != nil {
		t.Fatal(err)
	}
	if path != "/zones/z1/purge_cache" || auth != "Bearer tok" || body != `{"prefixes":["hiremetoday.ca/jobs/a-job-bwbio6jg"]}` {
		t.Fatalf("path %q auth %q body %s", path, auth, body)
	}
}

func TestCloudflarePurgeReportsFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"success":false,"errors":[{"message":"no"}]}`))
	}))
	defer srv.Close()
	p := &cloudflarePurger{zoneID: "z1", token: "tok", host: "hiremetoday.ca", base: srv.URL, http: &http.Client{Timeout: time.Second}}
	if err := p.PurgeJob(context.Background(), "a-job-bwbio6jg"); err == nil {
		t.Fatal("want an error")
	}
}

func TestPurgerFromEnvNeedsEverything(t *testing.T) {
	t.Setenv("CLOUDFLARE_ZONE_ID", "z1")
	t.Setenv("CLOUDFLARE_PURGE_TOKEN", "")
	t.Setenv("FRONTEND_ORIGIN", "https://hiremetoday.ca")
	if PurgerFromEnv() != nil {
		t.Fatal("no token must mean no purger")
	}
	t.Setenv("CLOUDFLARE_PURGE_TOKEN", "tok")
	p, ok := PurgerFromEnv().(*cloudflarePurger)
	if !ok || p.host != "hiremetoday.ca" {
		t.Fatalf("got %+v", p)
	}
}
