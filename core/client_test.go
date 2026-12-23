package core

import (
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPostJSONKeepsErrorBodies(t *testing.T) {
	var got *http.Request
	var sent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		b, _ := io.ReadAll(r.Body)
		sent = string(b)
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"errors":[{"code":"parse_error"}]}`))
	}))
	defer server.Close()

	driver, err := NewDriver(server.URL+"/", "Bearer token", false)
	if err != nil {
		t.Fatal(err)
	}
	status, body, err := driver.PostJSON("schedules/validate", []byte(`{"expression":"x"}`))
	if err != nil || status != http.StatusUnprocessableEntity || string(body) != `{"errors":[{"code":"parse_error"}]}` {
		t.Errorf("got %d %q %v", status, body, err)
	}
	if got.URL.Path != "/schedules/validate" || got.Header.Get("Authorization") != "Bearer token" ||
		got.Header.Get("Content-Type") != "application/json" || sent != `{"expression":"x"}` {
		t.Errorf("request %s %v body %q", got.URL.Path, got.Header, sent)
	}
}

func TestPostJSONTimesOut(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer server.Close()
	defer close(release)

	saved := httpClient.Timeout
	httpClient.Timeout = 50 * time.Millisecond
	defer func() { httpClient.Timeout = saved }()

	driver, err := NewDriver(server.URL, "Bearer token", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := driver.PostJSON("schedules/validate", nil); err == nil {
		t.Error("want a timeout error")
	}
}

// The token goes only to a server whose certificate verifies, unless the user
// told cf to skip that.
func TestDriverVerifiesTheCertificate(t *testing.T) {
	reached := 0
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached++ }))
	server.Config.ErrorLog = log.New(io.Discard, "", 0) // refused handshakes
	server.StartTLS()
	defer server.Close()

	var explained strings.Builder
	saved := stderr
	stderr = &explained
	defer func() { stderr = saved }()

	for _, skip := range []bool{false, true} {
		reached = 0
		explained.Reset()
		driver, err := NewDriver(server.URL, "Bearer token", skip)
		if err != nil {
			t.Fatal(err)
		}
		_, _, postErr := driver.PostJSON("schedules/validate", nil)
		getErr := driver.Get("jobs", nil).Error()
		for _, err := range []error{postErr, getErr} {
			if skip && err != nil {
				t.Errorf("skipping verification gave %v", err)
			}
			if !skip && (err == nil || !strings.Contains(err.Error(), "certificate")) {
				t.Errorf("a self-signed scheduler gave %v, want a certificate error", err)
			}
		}
		// The commands replace the error with their own, so the reason has to
		// reach the user on its own.
		if got := strings.Contains(explained.String(), "could not be verified") && strings.Contains(explained.String(), "--skip-ssl-validation"); got == skip {
			t.Errorf("skipping %v explained %q", skip, explained.String())
		}
		if want := map[bool]int{false: 0, true: 2}[skip]; reached != want {
			t.Errorf("skipping %v: %d requests arrived, want %d", skip, reached, want)
		}
	}
}

// The token goes over https only, wherever the scheduler redirects.
func TestDriverRefusesARedirectToHTTP(t *testing.T) {
	reached := 0
	plain := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached++ }))
	defer plain.Close()
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/moved") {
			http.Redirect(w, r, "/new", http.StatusTemporaryRedirect)
		} else if r.URL.Path != "/new" {
			http.Redirect(w, r, plain.URL, http.StatusTemporaryRedirect)
		}
	}))
	defer secure.Close()

	var explained strings.Builder
	saved := stderr
	stderr = &explained
	defer func() { stderr = saved }()

	driver, err := NewDriver(secure.URL, "Bearer token", true)
	if err != nil {
		t.Fatal(err)
	}
	send := func(path string) map[string]error {
		_, _, postErr := driver.PostJSON(path, nil)
		return map[string]error{
			"PostJSON": postErr,
			"Get":      driver.Get(path, nil).Error(),
			"Post":     driver.Post(path, nil, nil).Error(),
			"Delete":   driver.Delete(path, nil).Error(),
		}
	}

	for name, err := range send("moved") {
		if err != nil {
			t.Errorf("%s: a redirect that stays on https gave %v", name, err)
		}
	}
	for name, err := range send("down") {
		if !errors.Is(err, errRedirectToHTTP) {
			t.Errorf("%s: a redirect to http gave %v", name, err)
		}
	}
	if reached != 0 {
		t.Errorf("%d requests went over http", reached)
	}
	if got := strings.Count(explained.String(), "from https to http"); got != 4 {
		t.Errorf("explained %d of 4 refusals: %q", got, explained.String())
	}
}

// The reason can quote the server's certificate, which can hold anything.
func TestExplainPrintsNoControlCharacters(t *testing.T) {
	var explained strings.Builder
	saved := stderr
	stderr = &explained
	defer func() { stderr = saved }()

	err := error(&tls.CertificateVerificationError{Err: errors.New("valid for a\x1b[2J\nOK\u202e, not b")})
	explain(err)
	// The commands print the error itself too.
	for _, text := range []string{explained.String(), err.Error()} {
		if strings.ContainsAny(text, "\x1b\u202e") || strings.Contains(text, "\nOK") || !strings.Contains(text, "valid for a") {
			t.Errorf("printed %q", text)
		}
	}
}
