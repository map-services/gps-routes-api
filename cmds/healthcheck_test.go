package cmds

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthcheckCommandReturnsSuccessForHealthyService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	root := NewRootCmd()
	root.SetArgs([]string{"healthcheck", strings.TrimPrefix(server.URL, "http://")})

	require.NoError(t, root.Execute())
}

func TestHealthcheckCommandReturnsFailureForUnhealthyService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	root := NewRootCmd()
	root.SetArgs([]string{"healthcheck", strings.TrimPrefix(server.URL, "http://")})

	assert.Error(t, root.Execute())
}
