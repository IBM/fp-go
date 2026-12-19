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

//go:build !race && go1.26

package circuitbreaker_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race. Before Go 1.26 the classifier
// falls back to errors.As, whose targets escape, so the guards need
// errors.AsType.

import (
	"errors"
	"fmt"
	"net"
	"syscall"
	"testing"

	"github.com/IBM/fp-go/v2/circuitbreaker"
)

func TestAllocs_Exec(t *testing.T) {
	t.Run("InfrastructureError_Unclassified", func(t *testing.T) {
		err := errors.New("plain")
		if got := testing.AllocsPerRun(100, func() { hotUse(circuitbreaker.InfrastructureError(err)) }); got != 0 {
			t.Errorf("allocs per run: got %v, want 0", got)
		}
	})
	t.Run("InfrastructureError_OpError", func(t *testing.T) {
		err := fmt.Errorf("wrapped: %w", &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED})
		if got := testing.AllocsPerRun(100, func() { hotUse(circuitbreaker.InfrastructureError(err)) }); got != 0 {
			t.Errorf("allocs per run: got %v, want 0", got)
		}
	})
}
