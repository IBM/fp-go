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
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/stretchr/testify/assert"
)

// getRequest extracts the request from a successful result or fails the test.
func getRequest(t *testing.T, r E.Either[error, *http.Request]) *http.Request {
	return F.Pipe1(r, E.Fold(
		func(e error) *http.Request { t.Fatal(e); return nil },
		F.Identity[*http.Request],
	))
}

// readBody reads the complete body of a request.
func readBody(t *testing.T, req *http.Request) []byte {
	data, err := io.ReadAll(req.Body)
	assert.NoError(t, err)
	return data
}

func TestBodyRequest_Success(t *testing.T) {
	t.Run("carries method, URL, body and content length", func(t *testing.T) {
		for method, mk := range map[string]func(string) func([]byte) E.Either[error, *http.Request]{
			http.MethodPost: PostRequest,
			http.MethodPut:  PutRequest,
		} {
			req := getRequest(t, mk("https://example.org/a?x=1")([]byte("data")))
			assert.Equal(t, method, req.Method)
			assert.Equal(t, "https://example.org/a?x=1", req.URL.String())
			assert.Equal(t, int64(4), req.ContentLength)
			assert.Equal(t, []byte("data"), readBody(t, req))
		}
	})

	t.Run("body can be replayed via GetBody", func(t *testing.T) {
		req := getRequest(t, PostRequest("https://example.org")([]byte("replay")))
		assert.Equal(t, []byte("replay"), readBody(t, req))
		body, err := req.GetBody()
		assert.NoError(t, err)
		data, err := io.ReadAll(body)
		assert.NoError(t, err)
		assert.Equal(t, []byte("replay"), data)
	})

	t.Run("each call creates a fresh body", func(t *testing.T) {
		mk := PostRequest("https://example.org")
		for range 3 {
			assert.Equal(t, []byte("fresh"), readBody(t, getRequest(t, mk([]byte("fresh")))))
		}
	})
}

func TestBodyRequest_EdgeCases(t *testing.T) {
	t.Run("nil and empty bodies yield an empty body", func(t *testing.T) {
		for _, body := range [][]byte{nil, {}} {
			req := getRequest(t, PutRequest("https://example.org")(body))
			assert.Equal(t, int64(0), req.ContentLength)
			assert.Equal(t, http.NoBody, req.Body)
		}
	})
}

func TestNoBodyRequest_Success(t *testing.T) {
	t.Run("carries method and URL without body", func(t *testing.T) {
		for method, mk := range map[string]func(string) E.Either[error, *http.Request]{
			http.MethodGet:     GetRequest,
			http.MethodDelete:  DeleteRequest,
			http.MethodOptions: OptionsRequest,
			http.MethodHead:    HeadRequest,
		} {
			req := getRequest(t, mk("https://example.org/b"))
			assert.Equal(t, method, req.Method)
			assert.Equal(t, "https://example.org/b", req.URL.String())
			assert.Nil(t, req.Body)
			assert.Equal(t, int64(0), req.ContentLength)
		}
	})
}

func TestRequest_Failure(t *testing.T) {
	t.Run("invalid URL yields an error", func(t *testing.T) {
		assert.True(t, E.IsLeft(GetRequest("://invalid")))
		assert.True(t, E.IsLeft(DeleteRequest("://invalid")))
		assert.True(t, E.IsLeft(PostRequest("://invalid")([]byte("data"))))
		assert.True(t, E.IsLeft(PutRequest("://invalid")(nil)))
	})
}
