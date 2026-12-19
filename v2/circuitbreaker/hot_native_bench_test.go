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

package circuitbreaker_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. InfrastructureError is
// a hand-written errors.As classifier with the same checks in the same order
// as the library (an HTTP status error, *net.OpError, *net.DNSError,
// *url.Error, syscall.Errno, x509 errors) that returns (error, bool) in
// place of an Option. The HTTP error type is a local stand-in with a
// StatusCode method, because the library's type lives in an fp-go package.
// They define the floor that the library is measured against.

import (
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"syscall"
	"testing"
)

type nativeHTTPError struct{ status int }

func (e *nativeHTTPError) Error() string   { return http.StatusText(e.status) }
func (e *nativeHTTPError) StatusCode() int { return e.status }

func nativeIsInfrastructure(err error) bool {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		switch errno {
		case syscall.ECONNREFUSED,
			syscall.ECONNRESET,
			syscall.ECONNABORTED,
			syscall.ENETUNREACH,
			syscall.EHOSTUNREACH,
			syscall.EPIPE,
			syscall.ETIMEDOUT:
			return true
		}
	}
	return false
}

func nativeIsTLS(err error) bool {
	var certErr *x509.CertificateInvalidError
	if errors.As(err, &certErr) {
		return true
	}
	var unknownAuthErr *x509.UnknownAuthorityError
	return errors.As(err, &unknownAuthErr)
}

func nativeShouldOpen(err error) bool {
	if err == nil {
		return false
	}
	var httpErr *nativeHTTPError
	if errors.As(err, &httpErr) {
		status := httpErr.StatusCode()
		return status >= http.StatusInternalServerError && status < 600
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		if opErr.Timeout() {
			return true
		}
		if opErr.Err != nil {
			return nativeIsInfrastructure(opErr.Err)
		}
		return true
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		if urlErr.Timeout() {
			return true
		}
		return nativeShouldOpen(urlErr.Err)
	}
	return nativeIsInfrastructure(err) || nativeIsTLS(err)
}

func nativeInfrastructureError(err error) (error, bool) {
	if nativeShouldOpen(err) {
		return err, true
	}
	return nil, false
}

func BenchmarkNative_InfrastructureError_Unclassified(b *testing.B) {
	err := errors.New("plain")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e, ok := nativeInfrastructureError(err)
		hotUse(e)
		hotUse(ok)
	}
}

func BenchmarkNative_InfrastructureError_OpError(b *testing.B) {
	err := fmt.Errorf("wrapped: %w", &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e, ok := nativeInfrastructureError(err)
		hotUse(e)
		hotUse(ok)
	}
}
