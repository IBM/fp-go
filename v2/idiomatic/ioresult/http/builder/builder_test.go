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

package builder

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	R "github.com/IBM/fp-go/v2/http/builder"
	C "github.com/IBM/fp-go/v2/http/content"
	HD "github.com/IBM/fp-go/v2/http/headers"
	"github.com/IBM/fp-go/v2/idiomatic/ioresult"
	E "github.com/IBM/fp-go/v2/idiomatic/result"
	IO "github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

func TestBuilderWithQuery(t *testing.T) {
	// add some query
	withLimit := R.WithQueryArg("limit")("10")
	withURL := R.WithURL("http://www.example.org?a=b")

	b := F.Pipe2(
		R.Default,
		withLimit,
		withURL,
	)

	req := F.Pipe3(
		b,
		Requester,
		ioresult.Map(func(r *http.Request) *url.URL {
			return r.URL
		}),
		ioresult.ChainFirstIOK(func(u *url.URL) IO.IO[Void] {
			return IO.FromImpure(func() {
				q := u.Query()
				assert.Equal(t, "10", q.Get("limit"))
				assert.Equal(t, "b", q.Get("a"))
			})
		}),
	)

	assert.True(t, E.IsRight(req()))
}

// getRequest executes the requester and returns the request, failing the test on error
func getRequest(t *testing.T, requester IOResult[*http.Request]) *http.Request {
	req, err := requester()
	assert.NoError(t, err)
	assert.NotNil(t, req)
	return req
}

func TestRequester_Success(t *testing.T) {
	t.Run("request without body", func(t *testing.T) {
		req := getRequest(t, Requester(F.Pipe2(
			R.Default,
			R.WithURL("https://api.example.com/users"),
			R.WithMethod(http.MethodGet),
		)))

		assert.Equal(t, http.MethodGet, req.Method)
		assert.Equal(t, "https://api.example.com/users", req.URL.String())
		assert.Equal(t, http.NoBody, req.Body)
		assert.Empty(t, req.Header.Get(HD.ContentLength))
	})

	t.Run("request with body sets the content length", func(t *testing.T) {
		bodyData := []byte(`{"name":"John","age":30}`)

		req := getRequest(t, Requester(F.Pipe3(
			R.Default,
			R.WithURL("https://api.example.com/users"),
			R.WithMethod(http.MethodPost),
			R.WithBytes(bodyData),
		)))

		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, "24", req.Header.Get(HD.ContentLength))
		data, err := io.ReadAll(req.Body)
		assert.NoError(t, err)
		assert.Equal(t, bodyData, data)
	})

	t.Run("headers of the builder are set on the request", func(t *testing.T) {
		req := getRequest(t, Requester(F.Pipe4(
			R.Default,
			R.WithURL("https://api.example.com/data"),
			R.WithHeader(HD.Authorization)("Bearer token123"),
			R.WithHeader(HD.Accept)(C.JSON),
			R.WithBytes([]byte("x")),
		)))

		assert.Equal(t, "Bearer token123", req.Header.Get(HD.Authorization))
		assert.Equal(t, C.JSON, req.Header.Get(HD.Accept))
		assert.Equal(t, "1", req.Header.Get(HD.ContentLength))
	})
}

func TestRequester_EdgeCases(t *testing.T) {
	t.Run("body is fresh on every execution", func(t *testing.T) {
		bodyData := []byte("payload")
		requester := Requester(F.Pipe2(
			R.Default,
			R.WithURL("https://api.example.com/users"),
			R.WithBytes(bodyData),
		))

		for range 2 {
			data, err := io.ReadAll(getRequest(t, requester).Body)
			assert.NoError(t, err)
			assert.Equal(t, bodyData, data)
		}
	})
}

func TestRequester_Failure(t *testing.T) {
	t.Run("invalid URL", func(t *testing.T) {
		_, err := Requester(F.Pipe1(R.Default, R.WithURL("://invalid-url")))()
		assert.Error(t, err)
	})

	t.Run("body error", func(t *testing.T) {
		_, err := Requester(F.Pipe2(
			R.Default,
			R.WithURL("https://api.example.com/users"),
			R.WithBody(result.Left[[]byte](errors.New("no body"))),
		))()
		assert.EqualError(t, err, "no body")
	})
}

func TestRequester_Integration(t *testing.T) {
	t.Run("composes with ioresult.Map", func(t *testing.T) {
		accept, err := F.Pipe1(
			Requester(F.Pipe2(
				R.Default,
				R.WithURL("https://api.example.com/data"),
				R.WithHeader(HD.Accept)(C.JSON),
			)),
			ioresult.Map(func(req *http.Request) string { return req.Header.Get(HD.Accept) }),
		)()
		assert.NoError(t, err)
		assert.Equal(t, C.JSON, accept)
	})
}
