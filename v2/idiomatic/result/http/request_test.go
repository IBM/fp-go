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

	"github.com/stretchr/testify/assert"
)

func TestRequest_Success(t *testing.T) {
	t.Run("body requests carry method, URL and body", func(t *testing.T) {
		for method, mk := range map[string]func(string) func([]byte) (*http.Request, error){
			http.MethodPost: PostRequest,
			http.MethodPut:  PutRequest,
		} {
			req, err := mk("https://example.org/a")([]byte("data"))
			assert.NoError(t, err)
			assert.Equal(t, method, req.Method)
			assert.Equal(t, "https://example.org/a", req.URL.String())
			assert.Equal(t, int64(4), req.ContentLength)
			data, err := io.ReadAll(req.Body)
			assert.NoError(t, err)
			assert.Equal(t, []byte("data"), data)
		}
	})

	t.Run("requests without body", func(t *testing.T) {
		for method, mk := range map[string]func(string) (*http.Request, error){
			http.MethodGet:     GetRequest,
			http.MethodDelete:  DeleteRequest,
			http.MethodOptions: OptionsRequest,
			http.MethodHead:    HeadRequest,
		} {
			req, err := mk("https://example.org/b")
			assert.NoError(t, err)
			assert.Equal(t, method, req.Method)
			assert.Equal(t, http.NoBody, req.Body)
		}
	})
}

func TestRequest_EdgeCases(t *testing.T) {
	t.Run("nil body yields an empty body", func(t *testing.T) {
		req, err := PostRequest("https://example.org/a")(nil)
		assert.NoError(t, err)
		assert.Equal(t, int64(0), req.ContentLength)
		assert.Equal(t, http.NoBody, req.Body)
	})
}

func TestRequest_Failure(t *testing.T) {
	t.Run("invalid URL yields an error", func(t *testing.T) {
		_, err := GetRequest("://invalid")
		assert.Error(t, err)
		_, err = PostRequest("://invalid")(nil)
		assert.Error(t, err)
	})
}
