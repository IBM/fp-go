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

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

func TestRequest_Success(t *testing.T) {
	getReq := func(r Result[*http.Request]) *http.Request {
		return F.Pipe1(r, result.Fold(
			func(e error) *http.Request { t.Fatal(e); return nil },
			F.Identity[*http.Request],
		))
	}

	t.Run("body requests carry method, URL and body", func(t *testing.T) {
		for method, mk := range map[string]func(string) func([]byte) Result[*http.Request]{
			http.MethodPost: PostRequest,
			http.MethodPut:  PutRequest,
		} {
			req := getReq(mk("https://example.org/a")([]byte("data")))
			assert.Equal(t, method, req.Method)
			assert.Equal(t, "https://example.org/a", req.URL.String())
			data, err := io.ReadAll(req.Body)
			assert.NoError(t, err)
			assert.Equal(t, []byte("data"), data)
		}
	})

	t.Run("requests without body", func(t *testing.T) {
		for method, mk := range map[string]func(string) Result[*http.Request]{
			http.MethodGet:     GetRequest,
			http.MethodDelete:  DeleteRequest,
			http.MethodOptions: OptionsRequest,
			http.MethodHead:    HeadRequest,
		} {
			req := getReq(mk("https://example.org/b"))
			assert.Equal(t, method, req.Method)
			assert.Nil(t, req.Body)
		}
	})
}

func TestRequest_Failure(t *testing.T) {
	t.Run("invalid URL yields an error", func(t *testing.T) {
		assert.True(t, result.IsLeft(GetRequest("://invalid")))
		assert.True(t, result.IsLeft(PostRequest("://invalid")(nil)))
	})
}
