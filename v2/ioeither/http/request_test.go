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
	"net/http/httptest"
	"sync/atomic"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/http/content"
	HD "github.com/IBM/fp-go/v2/http/headers"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/stretchr/testify/assert"
)

// echoServer echoes method and body of the request as plain text and counts the calls.
func echoServer(t *testing.T, calls *atomic.Int32) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		body, _ := io.ReadAll(r.Body)
		w.Header().Set(HD.ContentType, C.TextPlain)
		_, _ = w.Write(append([]byte(r.Method+":"), body...))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// statusServer responds with the given status code.
func statusServer(t *testing.T, status int) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestReadText_Success(t *testing.T) {
	t.Run("reads the body of a GET request as text", func(t *testing.T) {
		var calls atomic.Int32
		srv := echoServer(t, &calls)
		res := F.Pipe1(MakeGetRequest(srv.URL), ReadText(MakeClient(http.DefaultClient)))
		assert.Equal(t, int32(0), calls.Load())
		assert.Equal(t, E.Right[error]("GET:"), res())
		assert.Equal(t, int32(1), calls.Load())
	})

	t.Run("sends the body of a body request", func(t *testing.T) {
		var calls atomic.Int32
		srv := echoServer(t, &calls)
		req := MakeBodyRequest(http.MethodPost, ioeither.Of[error]([]byte("data")))(srv.URL)
		assert.Equal(t, E.Right[error]("POST:data"), ReadText(MakeClient(http.DefaultClient))(req)())
		assert.Equal(t, E.Right[error]([]byte("POST:data")), ReadAll(MakeClient(http.DefaultClient))(req)())
	})
}

func TestReadText_Failure(t *testing.T) {
	t.Run("non success status is reported as error", func(t *testing.T) {
		srv := statusServer(t, http.StatusNotFound)
		res := F.Pipe1(MakeGetRequest(srv.URL), ReadText(MakeClient(http.DefaultClient)))()
		assert.True(t, E.IsLeft(res))
	})

	t.Run("failing body does not issue the request", func(t *testing.T) {
		var calls atomic.Int32
		srv := echoServer(t, &calls)
		req := MakeBodyRequest(http.MethodPost, ioeither.Left[[]byte](assert.AnError))(srv.URL)
		assert.Equal(t, E.Left[string](assert.AnError), ReadText(MakeClient(http.DefaultClient))(req)())
		assert.Equal(t, int32(0), calls.Load())
	})

	t.Run("invalid request is reported as error", func(t *testing.T) {
		assert.True(t, E.IsLeft(MakeGetRequest("://invalid")()))
	})
}

func TestReadJSON_Success(t *testing.T) {
	t.Run("ReadJSON and ReadJson decode the body", func(t *testing.T) {
		srv := postServer(t)
		client := MakeClient(http.DefaultClient)
		assert.Equal(t, E.Right[error](testPost), F.Pipe1(MakeGetRequest(srv.URL), ReadJSON[PostItem](client))())
		assert.Equal(t, E.Right[error](testPost), F.Pipe1(MakeGetRequest(srv.URL), ReadJson[PostItem](client))())
	})
}

func TestReadJSON_Failure(t *testing.T) {
	t.Run("non JSON content type is rejected", func(t *testing.T) {
		var calls atomic.Int32
		srv := echoServer(t, &calls)
		res := F.Pipe1(MakeGetRequest(srv.URL), ReadJSON[PostItem](MakeClient(http.DefaultClient)))()
		assert.True(t, E.IsLeft(res))
	})
}
