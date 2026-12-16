// Copyright (c) 2023 - 2025 IBM Corp.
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

package http

import (
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	H "github.com/IBM/fp-go/v2/http"
	C "github.com/IBM/fp-go/v2/http/content"
	HD "github.com/IBM/fp-go/v2/http/headers"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/stretchr/testify/assert"
)

// countingBody is a response body that counts how often it has been closed.
type countingBody struct {
	io.Reader
	closed atomic.Int32
}

func (b *countingBody) Close() error {
	b.closed.Add(1)
	return nil
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// stubClient answers every request with status, content type and a fresh counting body,
// and records the bodies it handed out.
func stubClient(status int, contentType, body string, bodies *[]*countingBody) Client {
	return MakeClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		b := &countingBody{Reader: strings.NewReader(body)}
		*bodies = append(*bodies, b)
		header := make(http.Header)
		header.Set(HD.ContentType, contentType)
		return &http.Response{StatusCode: status, Header: header, Body: b, Request: r}, nil
	})})
}

func TestReadFullResponse_Success(t *testing.T) {
	t.Run("returns response and body", func(t *testing.T) {
		var bodies []*countingBody
		full := F.Pipe1(
			ReadFullResponse(stubClient(http.StatusOK, C.TextPlain, "payload", &bodies))(MakeGetRequest("http://example.invalid"))(),
			E.Fold(
				func(e error) H.FullResponse { t.Fatal(e); return H.FullResponse{} },
				F.Identity[H.FullResponse],
			),
		)
		assert.Equal(t, http.StatusOK, H.Response(full).StatusCode)
		assert.Equal(t, []byte("payload"), H.Body(full))
	})
}

// TestReadFullResponse_ReleasesBodyOnce checks that the response body is closed exactly once per execution.
func TestReadFullResponse_ReleasesBodyOnce(t *testing.T) {
	cases := []struct {
		name        string
		status      int
		contentType string
		body        string
		read        func(Client) Kleisli[error, Requester, string]
		expected    func(E.Either[error, string]) bool
	}{
		{"success", http.StatusOK, C.TextPlain, `"payload"`, ReadText, E.IsRight[error, string]},
		{"error status", http.StatusInternalServerError, C.TextPlain, `"payload"`, ReadText, E.IsLeft[error, string]},
		{"invalid JSON", http.StatusOK, C.JSON, "{", ReadJSON[string], E.IsLeft[error, string]},
		{"non JSON content type", http.StatusOK, C.TextPlain, `"payload"`, ReadJSON[string], E.IsLeft[error, string]},
		{"valid JSON", http.StatusOK, C.JSON, `"payload"`, ReadJSON[string], E.IsRight[error, string]},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bodies []*countingBody
			read := tc.read(stubClient(tc.status, tc.contentType, tc.body, &bodies))(MakeGetRequest("http://example.invalid"))
			assert.Empty(t, bodies, "construction must not send the request")
			for i := range 3 {
				assert.True(t, tc.expected(read()))
				assert.Len(t, bodies, i+1)
			}
			for _, b := range bodies {
				assert.Equal(t, int32(1), b.closed.Load())
			}
		})
	}
}

func TestMakeBodyRequest_EdgeCases(t *testing.T) {
	t.Run("body is evaluated lazily and once per execution", func(t *testing.T) {
		var evaluated atomic.Int32
		body := ioeither.FromIO[error](func() []byte {
			evaluated.Add(1)
			return []byte("lazy")
		})
		req := MakeBodyRequest(http.MethodPost, body)("http://example.invalid/path")
		assert.Equal(t, int32(0), evaluated.Load())

		for i := range 2 {
			r := F.Pipe1(req(), E.Fold(
				func(e error) *http.Request { t.Fatal(e); return nil },
				F.Identity[*http.Request],
			))
			assert.Equal(t, int32(i+1), evaluated.Load())
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Equal(t, int64(4), r.ContentLength)
			data, err := io.ReadAll(r.Body)
			assert.NoError(t, err)
			assert.Equal(t, []byte("lazy"), data)
		}
	})

	t.Run("invalid method is reported as error", func(t *testing.T) {
		assert.True(t, E.IsLeft(MakeBodyRequest("bad method", ioeither.Of[error]([]byte{}))("http://example.invalid")()))
	})

	t.Run("transport error is reported as error", func(t *testing.T) {
		client := MakeClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, assert.AnError
		})})
		assert.True(t, E.IsLeft(client.Do(MakeGetRequest("http://example.invalid"))()))
	})
}
