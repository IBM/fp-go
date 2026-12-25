package circuitbreaker

import (
	"crypto/x509"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShouldOpenCircuit_RealTLSErrors(t *testing.T) {
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	defer server.Close()

	t.Run("failed handshake", func(t *testing.T) {
		// the default client does not trust the test certificate
		client := &http.Client{Transport: &http.Transport{}}
		resp, err := client.Get(server.URL)
		if err == nil {
			resp.Body.Close()
		}
		require.Error(t, err)
		assert.True(t, shouldOpenCircuit(err))
	})

	t.Run("x509 value errors", func(t *testing.T) {
		assert.True(t, shouldOpenCircuit(x509.UnknownAuthorityError{}))
		assert.True(t, shouldOpenCircuit(x509.CertificateInvalidError{Reason: x509.Expired}))
		assert.True(t, shouldOpenCircuit(x509.HostnameError{Certificate: server.Certificate(), Host: "wrong.test"}))
	})
}
