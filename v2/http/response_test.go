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
	H "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/http/content"
	HD "github.com/IBM/fp-go/v2/http/headers"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// countingBody is a response body that counts how often it has been closed.
type countingBody struct {
	io.Reader
	closed int
}

func (b *countingBody) Close() error {
	b.closed++
	return nil
}

// serverResponse issues a GET request against a test server that replies with status, content type and body.
func serverResponse(t *testing.T, status int, contentType, body string) *H.Response {
	srv := httptest.NewServer(H.HandlerFunc(func(w H.ResponseWriter, _ *H.Request) {
		w.Header().Set(HD.ContentType, contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	resp, err := H.Get(srv.URL)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func TestGetStatusCode_Success(t *testing.T) {
	for _, status := range []int{H.StatusOK, H.StatusCreated, H.StatusNotFound, H.StatusInternalServerError} {
		assert.Equal(t, status, GetStatusCode(serverResponse(t, status, C.TextPlain, "")))
	}
}

func TestStatusCodeError_EdgeCases(t *testing.T) {
	t.Run("closes the body exactly once", func(t *testing.T) {
		body := &countingBody{Reader: strings.NewReader("oops")}
		resp := &H.Response{StatusCode: H.StatusBadRequest, Header: make(H.Header), Body: body, Request: &H.Request{}}
		err := StatusCodeError(resp)
		assert.Equal(t, 1, body.closed)
		assert.Equal(t, []byte("oops"), err.(*HttpError).Body())
	})

	t.Run("headers are a copy of the response headers", func(t *testing.T) {
		resp := serverResponse(t, H.StatusConflict, C.TextPlain, "conflict")
		httpErr := StatusCodeError(resp).(*HttpError)
		httpErr.Headers().Set(HD.XRequestID, "changed")
		assert.Empty(t, resp.Header.Get(HD.XRequestID))
		assert.Equal(t, []byte("conflict"), httpErr.Body())
		assert.Equal(t, httpErr.Error(), httpErr.String())
	})
}

func TestValidateResponse_Integration(t *testing.T) {
	t.Run("2xx response passes unchanged", func(t *testing.T) {
		resp := serverResponse(t, H.StatusOK, C.JSON, "{}")
		assert.Equal(t, result.Of(resp), ValidateResponse(resp))
	})

	t.Run("boundaries of the 2xx range", func(t *testing.T) {
		for status, valid := range map[int]bool{199: false, 200: true, 299: true, 300: false} {
			resp := &H.Response{StatusCode: status, Header: make(H.Header), Body: H.NoBody, Request: &H.Request{}}
			assert.Equal(t, valid, result.IsRight(ValidateResponse(resp)), status)
		}
	})

	t.Run("non 2xx response yields an HttpError with the body", func(t *testing.T) {
		resp := serverResponse(t, H.StatusNotFound, C.TextPlain, "missing")
		err := F.Pipe1(ValidateResponse(resp), result.Fold(
			F.Identity[error],
			func(*H.Response) error { t.Fatal("expected Left but got Right"); return nil },
		))
		httpErr, ok := err.(*HttpError)
		require.True(t, ok)
		assert.Equal(t, H.StatusNotFound, httpErr.StatusCode())
		assert.Equal(t, []byte("missing"), httpErr.Body())
		assert.Equal(t, resp.Request.URL, httpErr.URL())
	})
}

func TestValidateJSONResponse_Integration(t *testing.T) {
	t.Run("JSON media types with parameters are accepted", func(t *testing.T) {
		for _, ct := range []string{C.JSON, C.ProblemJSON, C.HALJSON, "application/json; charset=utf-8"} {
			resp := serverResponse(t, H.StatusOK, ct, "{}")
			assert.Equal(t, result.Of(resp), ValidateJSONResponse(resp), ct)
		}
	})

	t.Run("non JSON media types are rejected", func(t *testing.T) {
		// the subtype prefix must be a word, so C.JSONAPI (vnd.api+json) is rejected as well
		for _, ct := range []string{C.TextPlain, C.XML, C.NDJSON, C.JSONAPI} {
			assert.True(t, result.IsLeft(ValidateJSONResponse(serverResponse(t, H.StatusOK, ct, "{}"))), ct)
		}
	})

	t.Run("missing content type is rejected", func(t *testing.T) {
		resp := &H.Response{StatusCode: H.StatusOK, Header: make(H.Header), Body: H.NoBody}
		assert.True(t, result.IsLeft(ValidateJSONResponse(resp)))
	})

	t.Run("JSON content type does not validate the status", func(t *testing.T) {
		resp := serverResponse(t, H.StatusInternalServerError, C.JSON, "{}")
		assert.Equal(t, result.Of(resp), ValidateJSONResponse(resp))
	})
}
