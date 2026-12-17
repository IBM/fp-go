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

// Package http provides utilities for creating HTTP requests with Either-based error handling.
package http

import (
	"bytes"
	"net/http"

	E "github.com/IBM/fp-go/v2/either"
)

var (
	// PostRequest creates a POST HTTP request with a body.
	// Usage: PostRequest(url)(body) returns Either[error, *http.Request]
	//
	// Example:
	//
	//	request := http.PostRequest("https://api.example.com/data")([]byte(`{"key":"value"}`))
	PostRequest = bodyRequest(http.MethodPost)

	// PutRequest creates a PUT HTTP request with a body.
	// Usage: PutRequest(url)(body) returns Either[error, *http.Request]
	PutRequest = bodyRequest(http.MethodPut)

	// GetRequest creates a GET HTTP request without a body.
	// Usage: GetRequest(url) returns Either[error, *http.Request]
	//
	// Example:
	//
	//	request := http.GetRequest("https://api.example.com/data")
	GetRequest = noBodyRequest(http.MethodGet)

	// DeleteRequest creates a DELETE HTTP request without a body.
	// Usage: DeleteRequest(url) returns Either[error, *http.Request]
	DeleteRequest = noBodyRequest(http.MethodDelete)

	// OptionsRequest creates an OPTIONS HTTP request without a body.
	// Usage: OptionsRequest(url) returns Either[error, *http.Request]
	OptionsRequest = noBodyRequest(http.MethodOptions)

	// HeadRequest creates a HEAD HTTP request without a body.
	// Usage: HeadRequest(url) returns Either[error, *http.Request]
	HeadRequest = noBodyRequest(http.MethodHead)

	// makeRequest is the eitherized [http.NewRequest]
	makeRequest = E.Eitherize3(http.NewRequest)
)

func bodyRequest(method string) func(string) func([]byte) E.Either[error, *http.Request] {
	return func(url string) func([]byte) E.Either[error, *http.Request] {
		return func(body []byte) E.Either[error, *http.Request] {
			return E.TryCatchError(http.NewRequest(method, url, bytes.NewReader(body)))
		}
	}
}

func noBodyRequest(method string) func(string) E.Either[error, *http.Request] {
	return func(url string) E.Either[error, *http.Request] {
		return E.TryCatchError(http.NewRequest(method, url, nil))
	}
}
