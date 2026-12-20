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

package statereaderioeither_test

// Benchmarks for the uncurried Monad* operations, the Chain*K lifts, Local,
// Asks and WithResource. They use the public API only, so the same file runs
// against the baseline commit and the current code.

import (
	"testing"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/readerioeither"
	statereaderioeither "github.com/IBM/fp-go/v2/statereaderioeither"
)

func BenchmarkMonadMap(b *testing.B) {
	fa := statereaderioeither.Of[int, int, error](1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(statereaderioeither.MonadMap(fa, hotInc)(0)(1)())
	}
}

func BenchmarkMonadChain(b *testing.B) {
	fa := statereaderioeither.Of[int, int, error](1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(statereaderioeither.MonadChain(fa, hotK)(0)(1)())
	}
}

func BenchmarkMonadAp(b *testing.B) {
	fa := statereaderioeither.Of[int, int, error](1)
	fab := statereaderioeither.Of[int, int, error](hotInc)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(statereaderioeither.MonadAp(fab, fa)(0)(1)())
	}
}

func BenchmarkMonadChainEitherK(b *testing.B) {
	fa := statereaderioeither.Of[int, int, error](1)
	f := either.Right[error, int]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(statereaderioeither.MonadChainEitherK(fa, f)(0)(1)())
	}
}

func BenchmarkMonadChainIOEitherK(b *testing.B) {
	fa := statereaderioeither.Of[int, int, error](1)
	f := ioeither.Of[error, int]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(statereaderioeither.MonadChainIOEitherK(fa, f)(0)(1)())
	}
}

func BenchmarkMonadChainReaderIOEitherK(b *testing.B) {
	fa := statereaderioeither.Of[int, int, error](1)
	f := readerioeither.Of[int, error, int]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(statereaderioeither.MonadChainReaderIOEitherK(fa, f)(0)(1)())
	}
}

func BenchmarkLocal(b *testing.B) {
	fa := statereaderioeither.Of[int, int, error](1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(statereaderioeither.Local[int, error, int, int](hotInc)(fa)(0)(1)())
	}
}

func BenchmarkAsks(b *testing.B) {
	f := statereaderioeither.Of[int, int, error, int]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(statereaderioeither.Asks(f)(0)(1)())
	}
}

func BenchmarkWithResource(b *testing.B) {
	create := statereaderioeither.Of[int, int, error](1)
	release := hotK
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(statereaderioeither.WithResource[int](create, release)(hotK)(0)(1)())
	}
}
