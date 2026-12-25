// Copyright (c) 2023 - 2026 IBM Corp.
// All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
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
