package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	plugin_models "code.cloudfoundry.org/cli/v8/plugin/models"
	"code.cloudfoundry.org/cli/v8/plugin/pluginfakes"
)

// The tests run each command in its own process, as cf does, because the exit
// code is what they check.
func TestMain(m *testing.M) {
	if args := os.Getenv("TEST_PLUGIN_ARGS"); args != "" {
		new(OCFScheduler).Run(fakeCF(os.Getenv("TEST_CF")), strings.Split(args, "|"))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeCF(state string) *pluginfakes.FakeCliConnection {
	cf := new(pluginfakes.FakeCliConnection)
	cf.HasAPIEndpointReturns(state != "no api", nil)
	cf.ApiEndpointReturns("http://api.example.com", nil)
	cf.IsLoggedInReturns(state != "logged out", nil)
	cf.AccessTokenReturns("bearer token", nil)
	cf.UserEmailReturns("user", nil)
	cf.CliCommandWithoutTerminalOutputReturns([]string{`{"resources":[{"guid":"app-guid","name":"app"}]}`}, nil)
	space := plugin_models.Space{}
	space.Guid, space.Name = "space-guid", "space"
	var err error
	if state == "no space" {
		err = errors.New("no space targeted")
	}
	cf.GetCurrentSpaceReturns(space, err)
	return cf
}

// exitCode runs the plugin against a scheduler that answers with handler.
func exitCode(t *testing.T, cf string, handler http.HandlerFunc, args ...string) (int, string) {
	t.Helper()
	server := httptest.NewServer(handler)
	defer server.Close()

	command := exec.Command(os.Args[0])
	command.Stdin = strings.NewReader("n\n")
	// As a proxy, the server also answers for scheduler.example.com.
	command.Env = append(os.Environ(), "TEST_PLUGIN_ARGS="+strings.Join(args, "|"), "TEST_CF="+cf,
		"HTTP_PROXY="+server.URL, "http_proxy="+server.URL, "NO_PROXY=", "no_proxy=")
	output, err := command.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return command.ProcessState.ExitCode(), string(output)
}

// working is a scheduler with one job and one call, both called a.
func working(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost:
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"guid":"guid","name":"a"}`)
	case r.URL.Path == "/jobs" || r.URL.Path == "/calls":
		fmt.Fprint(w, `{"resources":[{"guid":"guid","name":"a","app_guid":"app-guid"}]}`)
	default:
		fmt.Fprint(w, `{"resources":[]}`)
	}
}

func failing(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
}

// readOnly finds the job or call, then refuses to do anything with it.
func readOnly(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && (r.URL.Path == "/jobs" || r.URL.Path == "/calls") {
		working(w, r)
		return
	}
	failing(w, r)
}

func none(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"resources":[]}`) }

func TestExitCodes(t *testing.T) {
	commands := []struct {
		args  string
		named bool // works on a job or call that has to exist
		lists bool // takes no arguments
	}{
		{args: "create-job|app|a|true"},
		{args: "run-job|a", named: true},
		{args: "schedule-job|a|* * * * *", named: true},
		{args: "jobs", lists: true},
		{args: "job-schedules", lists: true},
		{args: "job-history|a", named: true},
		{args: "delete-job|-f|a", named: true},
		{args: "delete-job-schedule|-f|a|guid", named: true},
		{args: "create-call|app|a|https://app.example.com"},
		{args: "run-call|a", named: true},
		{args: "schedule-call|a|* * * * *", named: true},
		{args: "calls", lists: true},
		{args: "call-schedules", lists: true},
		{args: "call-history|a", named: true},
		{args: "delete-call|-f|a", named: true},
		{args: "delete-call-schedule|-f|a|guid", named: true},
		{args: "scheduler-time-zones", lists: true},
	}

	for _, tt := range commands {
		args := strings.Split(tt.args, "|")
		check := func(name string, want int, cf string, handler http.HandlerFunc, args ...string) {
			t.Run(args[0]+"/"+name, func(t *testing.T) {
				t.Parallel()
				if got, output := exitCode(t, cf, handler, args...); got != want {
					t.Errorf("exit code %d, want %d. Output:\n%s", got, want, output)
				}
			})
		}

		check("works", 0, "", working, args...)
		check("scheduler fails", 1, "", failing, args...)
		check("logged out", 1, "logged out", working, args...)
		check("no api", 1, "no api", working, args...)
		if !tt.lists {
			check("wrong arguments", 1, "", working, args[0])
		}
		if tt.named || strings.HasSuffix(args[0], "-schedules") {
			check("refused", 1, "", readOnly, args...)
		}
		if tt.named {
			check("not found", 1, "", none, args...)
		}
		if args[0] != "scheduler-time-zones" {
			check("no space", 1, "no space", working, args...)
		}
	}
}

func TestExitCodesOfOptions(t *testing.T) {
	for _, args := range []string{
		"create-job|-k|much|app|a|true",
		"create-job|-m|much|app|a|true",
		"create-job|-l|much|app|a|true",
		"schedule-job|-t|a zone|a|* * * * *",
		"schedule-call|-t|a zone|a|* * * * *",
	} {
		if got, output := exitCode(t, "", working, strings.Split(args, "|")...); got != 1 {
			t.Errorf("%s: exit code %d, want 1. Output:\n%s", args, got, output)
		}
	}
}

// cf itself turns this into 1, as it does with every failure of a plugin.
func TestUnknownOptionExitsTwo(t *testing.T) {
	if got, output := exitCode(t, "", working, "delete-job", "--nope", "a"); got != 2 {
		t.Errorf("exit code %d, want 2. Output:\n%s", got, output)
	}
}

// Answering no to the question is not a failure.
func TestDecliningADeleteExitsZero(t *testing.T) {
	for _, args := range []string{"delete-job|-p|a", "delete-call|-p|a", "delete-job-schedule|-p|a|guid", "delete-call-schedule|-p|a|guid"} {
		if got, output := exitCode(t, "", readOnly, strings.Split(args, "|")...); got != 0 {
			t.Errorf("%s: exit code %d, want 0. Output:\n%s", args, got, output)
		}
	}
}

// cf runs the plugin with this message before it uninstalls or replaces it,
// and reports an error when the plugin fails.
func TestUninstallExitsZero(t *testing.T) {
	for _, cf := range []string{"", "logged out", "no api", "no space"} {
		if got, output := exitCode(t, cf, failing, "CLI-MESSAGE-UNINSTALL"); got != 0 || output != "" {
			t.Errorf("%q: exit code %d, output %q; want 0 and nothing", cf, got, output)
		}
	}
}
