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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	H "github.com/IBM/fp-go/v2/http"
	C "github.com/IBM/fp-go/v2/http/content"
	HD "github.com/IBM/fp-go/v2/http/headers"
	"github.com/IBM/fp-go/v2/ioresult"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

// echoServer replies with the request body and the request content type, or with testPost for GET requests.
func echoServer(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set(HD.ContentType, C.JSON)
			_ = json.NewEncoder(w).Encode(testPost)
			return
		}
		w.Header().Set(HD.ContentType, C.TextPlain)
		_, _ = io.Copy(w, r.Body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRequest_Success(t *testing.T) {
	srv := echoServer(t)
	client := MakeClient(http.DefaultClient)

	t.Run("ReadJSON parses a GET response", func(t *testing.T) {
		assert.Equal(t, result.Of(testPost), F.Pipe1(MakeGetRequest(srv.URL), ReadJSON[PostItem](client))())
	})

	t.Run("ReadText reads a body request", func(t *testing.T) {
		req := MakeBodyRequest(http.MethodPost, ioresult.Of([]byte("hello")))(srv.URL)
		assert.Equal(t, result.Of("hello"), ReadText(client)(req)())
	})

	t.Run("ReadAll reads the raw bytes", func(t *testing.T) {
		req := MakeBodyRequest(http.MethodPut, ioresult.Of([]byte("bytes")))(srv.URL)
		assert.Equal(t, result.Of([]byte("bytes")), ReadAll(client)(req)())
	})

	t.Run("ReadFullResponse exposes headers and body", func(t *testing.T) {
		req := MakeBodyRequest(http.MethodPost, ioresult.Of([]byte("full")))(srv.URL)
		full := F.Pipe1(ReadFullResponse(client)(req)(), result.Fold(
			func(e error) H.FullResponse { t.Fatal(e); return H.FullResponse{} },
			F.Identity[H.FullResponse],
		))
		assert.Equal(t, C.TextPlain, pair.Head(full).Header.Get(HD.ContentType))
		assert.Equal(t, []byte("full"), pair.Tail(full))
	})

	t.Run("MakeRequest builds a request", func(t *testing.T) {
		res := MakeRequest(http.MethodDelete, srv.URL, nil)
		assert.True(t, result.IsRight(res()))
	})
}

func TestRequest_Failure(t *testing.T) {
	srv := echoServer(t)
	client := MakeClient(http.DefaultClient)

	t.Run("failing body short-circuits the request", func(t *testing.T) {
		calls := 0
		body := ioresult.Left[[]byte](assert.AnError)
		counting := MakeClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			countEffect(&calls)
			return http.DefaultTransport.RoundTrip(r)
		})})
		res := ReadText(counting)(MakeBodyRequest(http.MethodPost, body)(srv.URL))()
		assert.Equal(t, result.Left[string](assert.AnError), res)
		assert.Equal(t, 0, calls)
	})

	t.Run("invalid JSON yields an error", func(t *testing.T) {
		req := MakeBodyRequest(http.MethodPost, ioresult.Of([]byte("not json")))(srv.URL)
		assert.True(t, result.IsLeft(ReadJSON[PostItem](client)(req)()))
	})

	t.Run("invalid URL yields an error", func(t *testing.T) {
		assert.True(t, result.IsLeft(ReadAll(client)(MakeGetRequest("::invalid"))()))
	})
}

func TestRequest_EdgeCases(t *testing.T) {
	t.Run("constructing a request does not send it", func(t *testing.T) {
		calls := 0
		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { countEffect(&calls) }))
		t.Cleanup(srv.Close)
		read := ReadAll(MakeClient(http.DefaultClient))(MakeGetRequest(srv.URL))
		assert.Equal(t, 0, calls)
		_ = read()
		assert.Equal(t, 1, calls)
	})
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// effectMu guards the effect logs and counters of the test fixtures, which may run
// concurrently under the parallel Ap, the parallel traversals or the parallel Eq.
var effectMu sync.Mutex

// recordEffect appends values to log, safe for concurrent use.
func recordEffect[T any](log *[]T, values ...T) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*log = append(*log, values...)
}

// countEffect increments counter, safe for concurrent use.
func countEffect[N ~int | ~int32 | ~int64 | ~uint32 | ~uint64](counter *N) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*counter++
}
