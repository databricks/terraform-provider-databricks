package config

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

type cliProfileInput struct {
	WorkspaceHost string            `json:"workspace_host"`
	Config        *Config           `json:"config"`
	Env           map[string]string `json:"env"`
	Version       string            `json:"version"`
	CallToError   map[string]string `json:"errors"`
}

type cliProfileRequest struct {
	Authorization string `json:"authorization,omitempty"`
	Error         string `json:"error,omitempty"`
}

type cliProfileResult struct {
	Profile          string              `json:"profile"`
	GroupID          string              `json:"group_id,omitempty"`
	GroupSource      SourceType          `json:"group_source"`
	AuthType         string              `json:"auth_type,omitempty"`
	Requests         []cliProfileRequest `json:"requests,omitempty"`
	Error            string              `json:"error,omitempty"`
	DefaultExhausted bool                `json:"default_exhausted,omitempty"`
	Calls            []string            `json:"calls,omitempty"`
}

func TestU2MCredentials_profileDelegation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("CLI fixture uses a shell executable")
	}
	cases, err := filepath.Glob("testdata/cli_group_profiles/*/input.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no CLI profile fixtures found")
	}
	for _, inputPath := range cases {
		caseDir := filepath.Dir(inputPath)
		t.Run(filepath.Base(caseDir), func(t *testing.T) {
			raw, err := os.ReadFile(inputPath)
			if err != nil {
				t.Fatal(err)
			}
			var input cliProfileInput
			if err := json.Unmarshal(raw, &input); err != nil {
				t.Fatal(err)
			}
			raw, err = os.ReadFile(filepath.Join(caseDir, "expected.json"))
			if err != nil {
				t.Fatal(err)
			}
			var want cliProfileResult
			if err := json.Unmarshal(raw, &want); err != nil {
				t.Fatal(err)
			}
			got := runCliProfileScenario(t, input)
			// Error text is part of the guidance when a profile cannot be honored.
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("CLI profile delegation mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func runCliProfileScenario(t *testing.T, input cliProfileInput) cliProfileResult {
	t.Helper()
	dir := writeCliProfileScenario(t, input)
	if input.Env == nil {
		input.Env = make(map[string]string)
	}
	input.Env["HOME"] = dir
	withMockEnv(t, input.Env)
	cfg := input.Config
	if cfg == nil {
		t.Fatal("CLI profile fixture requires a config")
	}
	cfg.ConfigFile = filepath.Join(dir, ".databrickscfg")
	cfg.DatabricksCliPath = filepath.Join(dir, "databricks")
	cfg.HTTPTransport = metadataNotFoundTransport
	cfg.DisableAsyncTokenRefresh = true
	if input.WorkspaceHost != "" {
		copied, err := cfg.NewWithWorkspaceHost(input.WorkspaceHost)
		if err != nil {
			t.Fatal(err)
		}
		cfg = copied
	}
	requests, err := runCliProfileRequests(cfg)
	got := cliProfileResult{
		Profile:     cfg.Profile,
		GroupID:     cfg.GroupID,
		GroupSource: cfg.getSource(&ConfigAttribute{Name: "group_id"}).Type,
	}
	if err != nil {
		got.Error = strings.ReplaceAll(err.Error(), dir, "<temp>")
		got.DefaultExhausted = errors.Is(err, ErrCannotConfigureDefault)
	} else {
		got.AuthType = cfg.AuthType
		got.Requests = requests
	}
	raw, err := os.ReadFile(filepath.Join(dir, "calls"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if len(raw) > 0 {
		got.Calls = strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	}
	return got
}

func runCliProfileRequests(cfg *Config) ([]cliProfileRequest, error) {
	var requests []cliProfileRequest
	for range 2 {
		req := &http.Request{Header: make(http.Header)}
		result := cliProfileRequest{}
		if err := cfg.Authenticate(req); err != nil {
			if cfg.credentialsProvider == nil {
				return nil, err
			}
			result.Error = err.Error()
		}
		result.Authorization = req.Header.Get("Authorization")
		requests = append(requests, result)
	}
	return requests, nil
}

// writeCliProfileScenario creates a private config and fake CLI so no developer
// credentials or installed CLI can affect these authentication scenarios.
func writeCliProfileScenario(t *testing.T, input cliProfileInput) string {
	t.Helper()
	dir := t.TempDir()
	profiles, err := os.ReadFile("testdata/cli_group_profiles/profiles.databrickscfg")
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile("testdata/cli_group_profiles/fake-cli.sh")
	if err != nil {
		t.Fatal(err)
	}
	fileToContents := map[string][]byte{
		".databrickscfg": profiles,
		"version":        []byte(input.Version + "\n"),
		"databricks":     script,
	}
	for count, message := range input.CallToError {
		fileToContents["error-"+count] = []byte(message + "\n")
	}
	for name, content := range fileToContents {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(dir, "databricks"), 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}
