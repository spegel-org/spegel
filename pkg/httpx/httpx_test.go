package httpx

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-openapi/testify/v2/require"
)

func TestBaseClient(t *testing.T) {
	t.Parallel()

	c := BaseClient()
	require.EqualT(t, 10*time.Second, c.Timeout)
	_, ok := c.Transport.(*http.Transport)
	require.TrueT(t, ok)
}

func TestBaseTransport(t *testing.T) {
	t.Parallel()

	BaseTransport()
}
