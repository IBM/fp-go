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

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code.

import (
	"errors"
	"fmt"
	"net"
	"syscall"
	"testing"

	"github.com/IBM/fp-go/v2/circuitbreaker"
)

//go:noinline
func hotUse[T any](_ T) {}

func BenchmarkHot_InfrastructureError_Unclassified(b *testing.B) {
	err := errors.New("plain")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(circuitbreaker.InfrastructureError(err))
	}
}

func BenchmarkHot_InfrastructureError_OpError(b *testing.B) {
	err := fmt.Errorf("wrapped: %w", &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(circuitbreaker.InfrastructureError(err))
	}
}
