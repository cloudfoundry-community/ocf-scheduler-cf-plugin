package core

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/ess/hype"
)

type Driver struct {
	baseURL     string
	raw         *hype.Driver
	token       string
	accept      *hype.Header
	contentType *hype.Header
	auth        *hype.Header
	userAgent   *hype.Header
}

var Client *Driver

// httpClient matches hype's 20 s timeout, so a hung scheduler fails
// instead of hanging the command.
var httpClient = &http.Client{Timeout: 20 * time.Second}

var errRedirectToHTTP = errors.New("refused a redirect from https to http")

// stderr is where the user sees why a request failed. Tests replace it.
var stderr io.Writer = os.Stderr

// transport carries every request. hype offers no other way to configure its
// client than http.DefaultTransport.
var transport = http.DefaultTransport.(*http.Transport)

// httpsStays refuses to follow a redirect from https to http, which would send
// the user's token without encryption.
type httpsStays struct{}

func (httpsStays) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != "https" && req.Response != nil && req.Response.Request.URL.Scheme == "https" {
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, errRedirectToHTTP
	}
	return transport.RoundTrip(req)
}

// NewDriver builds a client for the scheduler at baseURL, whose certificate it
// verifies unless skipSSLValidation is set.
func NewDriver(baseURL string, token string, skipSSLValidation bool) (*Driver, error) {
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: skipSSLValidation}
	http.DefaultTransport = httpsStays{}

	raw, err := hype.New(baseURL)
	if err != nil {
		return nil, err
	}

	d := &Driver{
		baseURL,
		raw,
		token,
		hype.NewHeader("Accept", "application/json"),
		hype.NewHeader("Content-Type", "application/json"),
		hype.NewHeader("Authorization", token),
		hype.NewHeader("User-Agent", "ocf-scheduler-cf-plugin"),
	}

	return d, nil
}

// explain tells the user when a request was stopped to protect the token. Many
// commands answer any error with "Could not find" or "Could not get".
func explain(err error) {
	var refused *tls.CertificateVerificationError
	if errors.As(err, &refused) {
		// The reason can quote the server's certificate, and the commands
		// print it too: keep control characters off the terminal.
		refused.Err = errors.New(strings.Map(func(r rune) rune {
			if unicode.IsPrint(r) {
				return r
			}
			return '?'
		}, refused.Err.Error()))
		fmt.Fprintf(stderr, "The certificate of the Scheduler API could not be verified: %v\n"+
			"If a private CA signed it, this machine has to trust that CA. For testing only, cf api or cf login with --skip-ssl-validation turns the check off; someone on the network can then take your password and token.\n", refused.Err)
	}
	if errors.Is(err, errRedirectToHTTP) {
		fmt.Fprintln(stderr, "The Scheduler API redirected from https to http. The plugin did not follow, because your token would be sent without encryption.")
	}
}

func (driver *Driver) Token() string {
	return driver.token
}

func (driver *Driver) Delete(path string, params hype.Params) hype.Response {
	response := driver.
		raw.
		Delete(path, params).
		WithHeaderSet(driver.accept, driver.contentType, driver.auth).
		Response()
	explain(response.Error())

	return response
}

func (driver *Driver) Get(path string, params hype.Params) hype.Response {
	raw := driver.raw
	get := raw.Get(path, params)
	withHeaders := get.WithHeaderSet(driver.accept, driver.contentType, driver.auth)
	response := withHeaders.Response()
	explain(response.Error())

	return response
}

func (driver *Driver) Post(path string, params hype.Params, data []byte) hype.Response {
	response := driver.
		raw.
		Post(path, params, data).
		WithHeaderSet(driver.accept, driver.contentType, driver.auth).
		Response()
	explain(response.Error())

	return response
}

// PostJSON posts data and returns the status and body whatever the status.
// hype drops the body of a non-2xx response; the validation errors are in it.
func (driver *Driver) PostJSON(path string, data []byte) (int, []byte, error) {
	url := strings.TrimRight(driver.baseURL, "/") + "/" + path
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return 0, nil, err
	}
	for _, header := range []*hype.Header{driver.accept, driver.contentType, driver.auth, driver.userAgent} {
		req.Header.Set(header.Name, header.Value)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		explain(err)
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, body, err
}
