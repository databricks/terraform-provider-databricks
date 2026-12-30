package config

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go/common/environment"
	"github.com/stretchr/testify/assert"
)

func TestLoadAzureTenantId(t *testing.T) {
	c := &Config{
		Host: "https://adb-xyz.c.azuredatabricks.net/",
		azureTenantIdFetchClient: makeClient(&http.Response{
			StatusCode: 302,
			Header:     http.Header{"Location": []string{"https://login.microsoftonline.com/123-abc/oauth2/token"}},
		}),
	}
	err := c.loadAzureTenantId(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, c.AzureTenantID, "123-abc")
}

func TestLoadAzureTenantId_Failure(t *testing.T) {
	testErr := errors.New("Failed to fetch login page")
	c := &Config{
		Host:                     "https://adb-xyz.c.azuredatabricks.net/",
		azureTenantIdFetchClient: makeFailingClient(testErr),
	}
	err := c.loadAzureTenantId(context.Background())
	assert.ErrorIs(t, err, testErr)
}

func TestLoadAzureTenantId_SkipNotInAzure(t *testing.T) {
	testErr := errors.New("Failed to fetch login page")
	c := &Config{
		Host:                     "https://test.cloud.databricks.com/",
		azureTenantIdFetchClient: makeFailingClient(testErr),
	}
	err := c.loadAzureTenantId(context.Background())
	assert.NoError(t, err)
	assert.Empty(t, c.AzureTenantID)
}

// Every Azure config without a tenant ID probes /aad/auth. The probe must
// release its connection, or each resolve leaks one. A real server is used
// because only the real transport shows whether connections stay open.
func TestLoadAzureTenantId_ReleasesConnection(t *testing.T) {
	var openConns atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "https://login.microsoftonline.com/123-abc/oauth2/authorize")
		w.WriteHeader(http.StatusFound)
		if _, err := w.Write([]byte("<html><body>Redirecting to login</body></html>")); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		switch state {
		case http.StateNew:
			openConns.Add(1)
		case http.StateClosed, http.StateHijacked:
			openConns.Add(-1)
		}
	}
	server.Start()
	defer server.Close()

	transport := &http.Transport{}
	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	for range 5 {
		c := &Config{
			Host:                     server.URL,
			Cloud:                    environment.CloudAzure,
			azureTenantIdFetchClient: client,
		}
		err := c.loadAzureTenantId(context.Background())
		assert.NoError(t, err)
		assert.Equal(t, "123-abc", c.AzureTenantID)
	}
	// Closes pooled connections; a connection whose body was never closed is
	// not in the pool and stays open.
	transport.CloseIdleConnections()
	assert.Eventually(t, func() bool { return openConns.Load() == 0 }, 5*time.Second, 10*time.Millisecond,
		"connections left open after 5 resolves: %d", openConns.Load())
}

// A host behind a proxy or a misconfigured host can redirect /aad/auth to a
// URL without a path. Config resolution must fail with an error, not panic.
func TestLoadAzureTenantId_LocationWithoutPath(t *testing.T) {
	for _, tc := range []struct {
		name      string
		location  string
		wantError string
	}{
		{
			name:      "without path",
			location:  "https://login.microsoftonline.com",
			wantError: `no tenant ID in the path of the /aad/auth redirect location "https://login.microsoftonline.com"`,
		},
		{
			name:      "without path with query",
			location:  "https://login.microsoftonline.com?client_id=abc",
			wantError: `no tenant ID in the path of the /aad/auth redirect location "https://login.microsoftonline.com?client_id=abc"`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &Config{
				Host: "https://adb-xyz.c.azuredatabricks.net/",
				azureTenantIdFetchClient: makeClient(&http.Response{
					StatusCode: 302,
					Header:     http.Header{"Location": []string{tc.location}},
				}),
			}
			err := c.loadAzureTenantId(context.Background())
			assert.EqualError(t, err, tc.wantError)
			assert.Equal(t, "", c.AzureTenantID)
		})
	}
}
