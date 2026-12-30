package terraformtest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/databricks/databricks-sdk-go/config"
	testconfig "github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"
)

const (
	liveJourney    = "testdata/live/group.yaml"
	liveGroupsPath = "/api/2.0/preview/scim/v2/Groups"
)

var liveVariables = testconfig.Variables{"name_prefix": testconfig.StringVariable("live")}

func TestRunLiveGroupLifecycle(t *testing.T) {
	var executionIDs []string
	for _, run := range []string{"first", "second"} {
		t.Run(run, func(t *testing.T) {
			groups, server := newGroupServer(t)
			var executionID string
			RunLive(t, liveJourney, LiveTarget{
				Host:          server.URL,
				Variables:     liveVariables,
				OnExecutionID: func(id string) { executionID = id },
			})
			executionIDs = append(executionIDs, executionID)
			require.Equal(t, liveServerLog{
				Writes: []string{"POST " + liveGroupsPath, "PUT " + liveGroupsPath + "/group-1", "DELETE " + liveGroupsPath + "/group-1"},
				Names:  []string{"live-" + executionID, "live-" + executionID + "-renamed"},
			}, groups.log())
			require.Zero(t, groups.count())
		})
	}
	// A -run filter can select one run, which has nothing to compare.
	if len(executionIDs) == 2 {
		require.NotEqual(t, executionIDs[0], executionIDs[1])
	}
}

// The caller picks the execution ID, creates a group named with it before the
// run, and passes the server's ID for it, which a persistent import adopts.
func TestRunLiveImportsSeededGroup(t *testing.T) {
	groups, server := newGroupServer(t)
	const executionID = "seeded01"
	groupID := groups.seed("live-" + executionID)
	var reported string
	RunLive(t, "testdata/live/group_import.yaml", LiveTarget{
		Host:          server.URL,
		ExecutionID:   executionID,
		Variables:     testconfig.Variables{"name_prefix": testconfig.StringVariable("live"), "group_id": testconfig.StringVariable(groupID)},
		OnExecutionID: func(id string) { reported = id },
	})
	require.Equal(t, executionID, reported)
	require.Equal(t, liveServerLog{
		Writes: []string{"PUT " + liveGroupsPath + "/group-1", "DELETE " + liveGroupsPath + "/group-1"},
		Names:  []string{"live-seeded01-renamed"},
	}, groups.log())
	require.Zero(t, groups.count())
}

func TestLiveTargetExecutionID(t *testing.T) {
	for _, tc := range []struct {
		name, executionID, want, wantErr string
	}{
		{name: "caller's ID", executionID: "seeded01", want: "seeded01"},
		{name: "longest", executionID: strings.Repeat("a", 32), want: strings.Repeat("a", 32)},
		{name: "too long", executionID: strings.Repeat("a", 33), wantErr: `LiveTarget.ExecutionID "` + strings.Repeat("a", 33) + `" must be 1 to 32 lowercase ASCII letters and digits`},
		{name: "uppercase", executionID: "Seeded01", wantErr: `LiveTarget.ExecutionID "Seeded01" must be 1 to 32 lowercase ASCII letters and digits`},
		{name: "hyphen", executionID: "seeded-01", wantErr: `LiveTarget.ExecutionID "seeded-01" must be 1 to 32 lowercase ASCII letters and digits`},
		{name: "blank", executionID: " ", wantErr: `LiveTarget.ExecutionID " " must be 1 to 32 lowercase ASCII letters and digits`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LiveTarget{ExecutionID: tc.executionID}.executionID()
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
	// Without a caller's ID, each run gets a fresh one of the same form.
	first, err := LiveTarget{}.executionID()
	require.NoError(t, err)
	second, err := LiveTarget{}.executionID()
	require.NoError(t, err)
	require.Regexp(t, `^[0-9a-f]{16}$`, first)
	require.NotEqual(t, first, second)
}

// Failed runs end the test with t.Fatal, so they run in a subprocess whose
// output also shows what destroy left on the server.
func TestRunLiveStopsAtFailureAndDestroys(t *testing.T) {
	contents, err := os.ReadFile(liveJourney)
	require.NoError(t, err)
	journey := string(contents)
	created := []string{"POST " + liveGroupsPath, "DELETE " + liveGroupsPath + "/group-1"}
	for _, tc := range []struct {
		name, journey, check, failure string
		writes                        []string
	}{
		{
			name:   "check after create passes",
			check:  "live-<id>",
			writes: []string{"POST " + liveGroupsPath, "PUT " + liveGroupsPath + "/group-1", "DELETE " + liveGroupsPath + "/group-1"},
		},
		{
			name:    "check after create fails",
			check:   "another-name",
			failure: `step 1 (create): databricks_group.this: want display name "another-name", server has "live-`,
			writes:  created,
		},
		{
			name:    "wrong plan action",
			journey: strings.Replace(journey, "actions: [update]", "actions: [create]", 1),
			failure: "step 2 (rename): resource databricks_group.this: expected actions [create], got [update]",
			writes:  created,
		},
		{
			name:    "fixture calls",
			journey: strings.Replace(journey, "    state:\n", "    calls:\n      - request: {method: GET, path: /unused}\n        response: {status: 200}\n    state:\n", 1),
			failure: "live endpoint mode does not support step 1 (create) calls, which need the local fixture server",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.journey == "" {
				tc.journey = journey
			}
			path := filepath.Join(t.TempDir(), "live.yaml")
			require.NoError(t, os.WriteFile(path, []byte(tc.journey), 0600))
			output, err := liveSubprocess(t, path, tc.check)
			summary := fmt.Sprintf("live server writes: %q, groups left: 0", tc.writes)
			require.Contains(t, output, summary)
			if tc.failure == "" {
				require.NoError(t, err, output)
				return
			}
			require.Error(t, err, output)
			require.Contains(t, output, tc.failure)
		})
	}
}

func TestLoadLiveDefinitionRejectsFixtureFeatures(t *testing.T) {
	const journey = "version: 1\nsteps:\n  - name: create\n    config: 'provider \"databricks\" {}'\n    calls: []\n"
	const call = "  calls:\n    - request: {method: GET, path: /unused}\n      response: {status: 200}\n"
	for _, tc := range []struct {
		name, extra, want string
	}{
		{name: "empty calls", extra: "destroy:\n  calls: []\n"},
		{name: "step calls", extra: "  - name: read\n    config: 'provider \"databricks\" {}'\n    calls:\n      - request: {method: GET, path: /unused}\n        response: {status: 200}\n", want: "step 2 (read) calls"},
		{name: "destroy calls", extra: "destroy:\n" + call, want: "destroy calls"},
		{name: "initial state", extra: "initial_state:\n  checkpoint: missing.tfstate\n", want: "initial_state"},
		{name: "ordered calls", extra: "enforce_call_order: true\n", want: "enforce_call_order"},
		{name: "host metadata", extra: "host_metadata:\n  workspace_id: \"1\"\n", want: "host_metadata"},
		{name: "recording setup", extra: "recording:\n  environment_template: 'provider \"databricks\" {}'\n", want: "recording"},
		{name: "several", extra: "enforce_call_order: true\ndestroy:\n" + call, want: "enforce_call_order, destroy calls"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "live.yaml")
			require.NoError(t, os.WriteFile(path, []byte(journey+tc.extra), 0600))
			_, err := loadLiveDefinition(path, LiveProvider{})
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, "live endpoint mode does not support "+tc.want+", which need the local fixture server")
		})
	}
}

func TestLiveTargetVariables(t *testing.T) {
	for _, tc := range []struct {
		name    string
		target  LiveTarget
		want    testconfig.Variables
		wantErr string
	}{
		{
			name:   "adds execution ID",
			target: LiveTarget{Host: "https://example.com", Variables: liveVariables},
			want: testconfig.Variables{
				"name_prefix":          testconfig.StringVariable("live"),
				"tf_test_execution_id": testconfig.StringVariable("run-id"),
			},
		},
		{
			name:   "no caller variables",
			target: LiveTarget{Host: "https://example.com"},
			want:   testconfig.Variables{"tf_test_execution_id": testconfig.StringVariable("run-id")},
		},
		{
			name:    "missing host",
			target:  LiveTarget{},
			wantErr: "LiveTarget.Host is required",
		},
		{
			name:    "host with path",
			target:  LiveTarget{Host: "https://gateway.example.com/sandbox"},
			wantErr: errInvalidLiveHost.Error(),
		},
		{
			name:    "host without scheme",
			target:  LiveTarget{Host: "example.com"},
			wantErr: errInvalidLiveHost.Error(),
		},
		{
			name:    "plain http to a remote host",
			target:  LiveTarget{Host: "http://example.com"},
			wantErr: errInvalidLiveHost.Error(),
		},
		{
			name:   "plain http to a loopback address",
			target: LiveTarget{Host: "http://127.0.0.1:8080"},
			want:   testconfig.Variables{"tf_test_execution_id": testconfig.StringVariable("run-id")},
		},
		{
			name:   "plain http to an IPv6 loopback address",
			target: LiveTarget{Host: "http://[::1]:8080"},
			want:   testconfig.Variables{"tf_test_execution_id": testconfig.StringVariable("run-id")},
		},
		{
			name:   "plain http to localhost",
			target: LiveTarget{Host: "http://localhost:8080"},
			want:   testconfig.Variables{"tf_test_execution_id": testconfig.StringVariable("run-id")},
		},
		{
			name:    "host with encoded path",
			target:  LiveTarget{Host: "https://example.com/%2F"},
			wantErr: errInvalidLiveHost.Error(),
		},
		{
			name:    "host with user info",
			target:  LiveTarget{Host: "https://user:secret@example.com"},
			wantErr: errInvalidLiveHost.Error(),
		},
		{
			name:    "port without host name",
			target:  LiveTarget{Host: "https://:443"},
			wantErr: errInvalidLiveHost.Error(),
		},
		{
			name:    "host with query",
			target:  LiveTarget{Host: "https://example.com?token=secret"},
			wantErr: errInvalidLiveHost.Error(),
		},
		{
			name:   "host with trailing slash",
			target: LiveTarget{Host: "https://example.com/"},
			want:   testconfig.Variables{"tf_test_execution_id": testconfig.StringVariable("run-id")},
		},
		{
			name:    "reserved variable",
			target:  LiveTarget{Host: "https://example.com", Variables: testconfig.Variables{"tf_test_execution_id": testconfig.StringVariable("mine")}},
			wantErr: "LiveTarget.Variables must not set tf_test_execution_id, which the runner sets for each run",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.target.variables("run-id")
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestLiveClientConfigIgnoresAmbientCredentials(t *testing.T) {
	// A loopback server answers host metadata discovery, so resolution makes
	// no request outside the test.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeLiveJSON(w, http.StatusOK, map[string]string{})
	}))
	defer server.Close()
	t.Setenv("DATABRICKS_HOST", "https://example.invalid")
	t.Setenv("DATABRICKS_TOKEN", "ambient-token")
	t.Setenv("DATABRICKS_CONFIG_FILE", "/nonexistent-live-profile")
	for _, tc := range []struct {
		name      string
		token     string
		configure func(*config.Config) error
		want      [3]string
		wantErr   string
	}{
		{name: "placeholder token", want: [3]string{server.URL, "live-token", "pat"}},
		{name: "target token", token: "target-token", want: [3]string{server.URL, "target-token", "pat"}},
		{name: "customizer that sets no credentials", configure: func(cfg *config.Config) error {
			cfg.HTTPTimeoutSeconds = 5
			return nil
		}, want: [3]string{server.URL, "live-token", "pat"}},
		{name: "customizer that replaces the token", configure: func(cfg *config.Config) error {
			cfg.Token = "caller-token"
			return nil
		}, want: [3]string{server.URL, "caller-token", "pat"}},
		{name: "customizer that changes the host", configure: func(cfg *config.Config) error {
			cfg.Host = "https://other.example.com"
			return nil
		}, wantErr: "LiveTarget.Configure must not change Host"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{}
			err := LiveTarget{Host: server.URL, Token: tc.token, Configure: tc.configure}.clientConfig(cfg)
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.NoError(t, cfg.EnsureResolved())
			require.Equal(t, tc.want, [3]string{cfg.Host, cfg.Token, cfg.AuthType})
		})
	}
}

// TestLiveRunnerHelper runs a live journey in a subprocess, with an optional
// check after the create step that reads the group by the ID in applied state.
func TestLiveRunnerHelper(t *testing.T) {
	path := os.Getenv("TERRAFORMTEST_LIVE_JOURNEY")
	if path == "" {
		t.Skip("subprocess helper for live journeys that fail")
	}
	groups, server := newGroupServer(t)
	t.Cleanup(func() {
		t.Logf("live server writes: %q, groups left: %d", groups.log().Writes, groups.count())
		t.Logf("live server requests: %d", groups.requestCount())
	})
	var executionID string
	target := LiveTarget{Host: server.URL, Variables: liveVariables, OnExecutionID: func(id string) { executionID = id }}
	target.Provider.ReleaseVersion, target.Provider.MirrorDirectory = os.Getenv("TERRAFORMTEST_LIVE_RELEASE"), os.Getenv("TERRAFORMTEST_LIVE_MIRROR")
	var configure func(*resource.TestCase, func(*config.Config) error)
	if want := os.Getenv("TERRAFORMTEST_LIVE_CHECK"); want != "" {
		configure = func(tc *resource.TestCase, _ func(*config.Config) error) {
			tc.Steps[0].Check = func(state *terraform.State) error {
				return checkGroupName(t.Context(), server.URL, state, strings.ReplaceAll(want, "<id>", executionID))
			}
		}
	}
	runLive(t, path, target, configure)
}

func liveSubprocess(t *testing.T, path, check string, env ...string) (string, error) {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)
	// The test's context stops the subprocess if the test ends first.
	cmd := exec.CommandContext(t.Context(), executable, "-test.v", "-test.run=^TestLiveRunnerHelper$")
	// Later entries win, so a caller's release selection replaces an ambient one.
	cmd.Env = append(os.Environ(), "TERRAFORMTEST_LIVE_JOURNEY="+path, "TERRAFORMTEST_LIVE_CHECK="+check,
		"TERRAFORMTEST_LIVE_RELEASE=", "TERRAFORMTEST_LIVE_MIRROR=")
	cmd.Env = append(cmd.Env, env...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func checkGroupName(ctx context.Context, host string, state *terraform.State, want string) error {
	group := state.RootModule().Resources["databricks_group.this"]
	if group == nil || group.Primary == nil {
		return fmt.Errorf("step 1 (create): databricks_group.this is missing from state")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, host+liveGroupsPath+"/"+group.Primary.ID, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var got scimGroup
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		return fmt.Errorf("step 1 (create): read group %s: %w", group.Primary.ID, err)
	}
	if got.DisplayName != want {
		return fmt.Errorf("step 1 (create): databricks_group.this: want display name %q, server has %q", want, got.DisplayName)
	}
	return nil
}

// groupServer stands in for a live endpoint: it keeps groups in memory and
// serves the SCIM calls that databricks_group makes.
type groupServer struct {
	mu       sync.Mutex
	groups   map[string]string // ID to display name.
	nextID   int
	writes   liveServerLog
	requests int
}

type liveServerLog struct {
	Writes []string
	Names  []string
}

type scimGroup struct {
	ID          string `json:"id,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

func newGroupServer(t *testing.T) (*groupServer, *httptest.Server) {
	t.Helper()
	s := &groupServer{groups: map[string]string{}}
	mux := http.NewServeMux()
	// The provider resolves the workspace ID from host metadata before it
	// manages a workspace resource.
	mux.HandleFunc("GET /.well-known/databricks-config", func(w http.ResponseWriter, _ *http.Request) {
		writeLiveJSON(w, http.StatusOK, map[string]string{"workspace_id": "12345"})
	})
	mux.HandleFunc("POST "+liveGroupsPath, s.create)
	mux.HandleFunc("GET "+liveGroupsPath+"/{id}", s.get)
	mux.HandleFunc("PUT "+liveGroupsPath+"/{id}", s.update)
	mux.HandleFunc("DELETE "+liveGroupsPath+"/{id}", s.delete)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests++
		s.mu.Unlock()
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return s, server
}

func (s *groupServer) create(w http.ResponseWriter, r *http.Request) {
	var group scimGroup
	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	id := fmt.Sprintf("group-%d", s.nextID)
	s.groups[id] = group.DisplayName
	s.record(r, group.DisplayName)
	writeLiveJSON(w, http.StatusCreated, scimGroup{ID: id})
}

// seed creates a group as a caller would before a run, without a write in the
// log, which records only what Terraform sends.
func (s *groupServer) seed(name string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	id := fmt.Sprintf("group-%d", s.nextID)
	s.groups[id] = name
	return id
}

func (s *groupServer) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	name, exists := s.groups[id]
	if !exists {
		writeGroupNotFound(w)
		return
	}
	writeLiveJSON(w, http.StatusOK, scimGroup{ID: id, DisplayName: name})
}

func (s *groupServer) update(w http.ResponseWriter, r *http.Request) {
	var group scimGroup
	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	if _, exists := s.groups[id]; !exists {
		writeGroupNotFound(w)
		return
	}
	s.groups[id] = group.DisplayName
	s.record(r, group.DisplayName)
	w.WriteHeader(http.StatusOK)
}

func (s *groupServer) delete(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := r.PathValue("id")
	if _, exists := s.groups[id]; !exists {
		writeGroupNotFound(w)
		return
	}
	delete(s.groups, id)
	s.record(r, "")
	w.WriteHeader(http.StatusNoContent)
}

// record must be called with s.mu held.
func (s *groupServer) record(r *http.Request, name string) {
	s.writes.Writes = append(s.writes.Writes, r.Method+" "+r.URL.Path)
	if name != "" {
		s.writes.Names = append(s.writes.Names, name)
	}
}

func (s *groupServer) log() liveServerLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writes
}

func (s *groupServer) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.groups)
}

// requestCount includes reads and host metadata discovery, not only writes.
func (s *groupServer) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

func writeGroupNotFound(w http.ResponseWriter) {
	writeLiveJSON(w, http.StatusNotFound, map[string]string{"error_code": "RESOURCE_DOES_NOT_EXIST", "message": "group not found"})
}

func writeLiveJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
