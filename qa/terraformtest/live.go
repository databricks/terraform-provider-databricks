package terraformtest

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go/config"
	testconfig "github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/databricks/terraform-provider-databricks/qa/httpfixture"
)

// executionIDVariable names the Terraform input variable that carries each
// live run's execution ID. Journeys that declare it can put it in resource
// names, so concurrent runs don't collide and leftovers can be found later.
const executionIDVariable = "tf_test_execution_id"

// LiveTarget is the API endpoint that [RunLive] runs a journey against.
type LiveTarget struct {
	// Host is the endpoint's base URL, with no path. It is required, and must
	// use https unless it names a loopback host. The runner does not pin the
	// provider's requests to Host, so the caller's target decides where they go.
	Host string
	// Token is the personal access token that the provider sends to Host,
	// whichever build Provider selects, unless Configure replaces it for the
	// checkout provider. When empty, the provider sends a placeholder token,
	// for an endpoint that doesn't check it.
	Token string
	// Provider selects the provider build. The zero value runs the provider
	// built from this checkout, in the test process.
	Provider LiveProvider
	// Configure customizes the checkout provider's client configuration. It
	// runs after the runner sets Host, a loader that keeps ambient profiles and
	// environment variables out, and Token or the placeholder token. To
	// authenticate another way, set Credentials and AuthType for another
	// strategy. Configure must not change Host, and must be nil when Provider
	// selects a released provider, whose process reads no Go configuration.
	Configure func(*config.Config) error
	// Variables are Terraform input variables passed to every step, including
	// the final destroy. They must not set tf_test_execution_id, which the
	// runner sets.
	Variables testconfig.Variables
	// ExecutionID, when set, is the run's execution ID instead of a fresh one,
	// so the caller can name objects it creates before the run, such as one a
	// persistent import adopts, with the same ID as the journey's. It must be
	// 1 to 32 lowercase ASCII letters and digits, as a fresh one is, so it fits
	// in resource names. Use a new one for each run.
	ExecutionID string
	// OnExecutionID, when set, receives the run's execution ID before the first
	// step, so the caller can clean up by it after the run.
	OnExecutionID func(string)
}

// executionIDPattern keeps a caller's execution ID as usable in resource
// names as a fresh one.
var executionIDPattern = regexp.MustCompile(`^[a-z0-9]{1,32}$`)

// RunLive runs one journey file against a live API endpoint instead of the
// local fixture server. Plan, state, import and expected-error checks run as in
// replay, and the final destroy step runs with the last retained configuration.
// After an unexpected failure, the testing framework's own cleanup destroys with
// the failed step's configuration instead, as in replay. HTTP
// calls are not checked, so a journey that lists calls, an initial state,
// host metadata, recording setup or ordered calls fails before any request.
// Each run passes the target's ExecutionID, or a fresh execution ID, as the
// tf_test_execution_id variable, and resolves each import.id_variable from
// the run's variables before any request.
// A released provider also rejects input files and implementation selection,
// and a step's own required_providers that names another build, before init.
// Terraform must be installed, and the test must not use t.Parallel.
func RunLive(t *testing.T, path string, target LiveTarget) {
	t.Helper()
	runLive(t, path, target, nil)
}

// runLive's configure hook lets package tests attach native checks between
// steps, such as a read of an object by the ID in applied state, without adding
// journey syntax for them.
func runLive(t *testing.T, path string, target LiveTarget, configure func(*resource.TestCase, func(*config.Config) error)) {
	t.Helper()
	if err := target.validateProvider(); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	definition, err := loadLiveDefinition(path, target.Provider)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	executionID, err := target.executionID()
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	variables, err := target.variables(executionID)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if err := definition.resolveImportIDs(variables, os.LookupEnv); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if target.OnExecutionID != nil {
		target.OnExecutionID(executionID)
	}
	boundary := liveBoundary{t: t, executionID: executionID}
	configureTerraform(t)
	defer isolateEnvironment(t, implementationSelectionVariables, nil)()
	if target.Provider.released() {
		defer configureReleasedProvider(t, target)()
	}
	logLiveRun(t, target.Provider)
	resource.Test(t, terraformCase(t, definition, boundary, target.clientConfig, target.configureCase(variables, configure)))
}

func (l LiveTarget) validateProvider() error {
	if err := l.Provider.validate(); err != nil {
		return err
	}
	if l.Provider.released() && l.Configure != nil {
		return liveProviderErrorf("LiveTarget.Configure applies only to the checkout provider; a released provider reads Host and Token from its environment")
	}
	return nil
}

func (l LiveTarget) configureCase(variables testconfig.Variables, configure func(*resource.TestCase, func(*config.Config) error)) func(*resource.TestCase, func(*config.Config) error) {
	return func(tc *resource.TestCase, customize func(*config.Config) error) {
		for i := range tc.Steps {
			tc.Steps[i].ConfigVariables = variables
		}
		if l.Provider.released() {
			useReleasedProvider(tc, l.Provider.ReleaseVersion)
		}
		if configure != nil {
			configure(tc, customize)
		}
	}
}

// executionID is the caller's ID when set, else a fresh one.
func (l LiveTarget) executionID() (string, error) {
	if l.ExecutionID == "" {
		return newExecutionID(), nil
	}
	if !executionIDPattern.MatchString(l.ExecutionID) {
		return "", fmt.Errorf("LiveTarget.ExecutionID %q must be 1 to 32 lowercase ASCII letters and digits", l.ExecutionID)
	}
	return l.ExecutionID, nil
}

// newExecutionID uses lowercase hex so the ID fits in most resource names.
func newExecutionID() string {
	id := make([]byte, 8)
	_, _ = rand.Read(id) // crypto/rand.Read never returns an error.
	return hex.EncodeToString(id)
}

func (l LiveTarget) variables(executionID string) (testconfig.Variables, error) {
	if err := validateLiveHost(l.Host); err != nil {
		return nil, err
	}
	if _, set := l.Variables[executionIDVariable]; set {
		return nil, fmt.Errorf("LiveTarget.Variables must not set %s, which the runner sets for each run", executionIDVariable)
	}
	variables := testconfig.Variables{executionIDVariable: testconfig.StringVariable(executionID)}
	maps.Copy(variables, l.Variables)
	return variables, nil
}

// errInvalidLiveHost leaves the value out, since a pasted URL can hold a
// password or token.
var errInvalidLiveHost = errors.New("LiveTarget.Host must be an https URL, or http for a loopback host, with a host name and no user info, path, query or fragment")

// validateLiveHost rejects a base URL with a path, query or fragment, which
// the SDK would drop when it canonicalizes the host and so send requests to a
// different endpoint than the caller named. Plain http is allowed only on
// loopback, so credentials for a remote endpoint never travel unencrypted.
func validateLiveHost(host string) error {
	if host == "" {
		return errors.New("LiveTarget.Host is required")
	}
	parsed, err := url.Parse(host)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil ||
		(parsed.EscapedPath() != "" && parsed.EscapedPath() != "/") || parsed.RawQuery != "" || parsed.Fragment != "" {
		return errInvalidLiveHost
	}
	switch parsed.Scheme {
	case "https":
		return nil
	case "http":
		if isLoopbackHost(parsed.Hostname()) {
			return nil
		}
	}
	return errInvalidLiveHost
}

func isLoopbackHost(hostname string) bool {
	if strings.EqualFold(hostname, "localhost") {
		return true
	}
	ip := net.ParseIP(hostname)
	return ip != nil && ip.IsLoopback()
}

// token is shared by both provider builds, so they authenticate the same way.
func (l LiveTarget) token() string {
	if l.Token != "" {
		return l.Token
	}
	return "live-token"
}

// clientConfig keeps ambient profiles and environment variables out, as
// replay does, so only the target picks the endpoint and credentials. The
// token comes first, so a customizer that sets no credentials can't fall
// through to the SDK's default credential chain.
func (l LiveTarget) clientConfig(cfg *config.Config) error {
	cfg.Host = l.Host
	cfg.Loaders = []config.Loader{fixtureLoader{}}
	cfg.Token, cfg.AuthType = l.token(), "pat"
	cfg.Credentials = config.PatCredentials{}
	if l.Configure == nil {
		return nil
	}
	if err := l.Configure(cfg); err != nil {
		return err
	}
	// The whole lifecycle, destroy included, must reach the validated endpoint.
	if cfg.Host != l.Host {
		return errors.New("LiveTarget.Configure must not change Host")
	}
	return nil
}

// liveBoundary checks no calls: a live endpoint answers whatever the provider
// sends. It logs each step's label with the execution ID instead, so the
// endpoint's own logs can be matched to steps.
type liveBoundary struct {
	t           *testing.T
	executionID string
}

func (b liveBoundary) StartStep(label string, _ []httpfixture.Call) error {
	b.t.Logf("%s: live execution %s", label, b.executionID)
	return nil
}

func (liveBoundary) Verify() error { return nil }
