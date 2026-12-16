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

package identity_test

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code. Exec benchmarks
// run a value built once, Build benchmarks also build it in the loop.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	identity "github.com/IBM/fp-go/v2/identity"
)

type hotState struct {
	X int
	Y int
}

var (
	hotInput = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
)

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int { return a + 1 }

func hotK(a int) int { return identity.Of(a + 1) }

func hotSetX(x int) func(hotState) hotState {
	return func(s hotState) hotState { s.X = x; return s }
}

func hotSetY(y int) func(hotState) hotState {
	return func(s hotState) hotState { s.Y = y; return s }
}

func BenchmarkHot_Of_Exec(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(identity.Of(i))
	}
}

func BenchmarkHot_Map_Exec(b *testing.B) {
	m := identity.Map(hotInc)(identity.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkHot_Map_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := identity.Map(hotInc)(identity.Of(i))
		hotUse(m)
	}
}

func BenchmarkHot_Chain_Exec(b *testing.B) {
	m := identity.Chain(hotK)(identity.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkHot_Chain_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := identity.Chain(hotK)(identity.Of(i))
		hotUse(m)
	}
}

func BenchmarkHot_ChainFirst_Exec(b *testing.B) {
	m := identity.ChainFirst(hotK)(identity.Of(1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkHot_Ap_Exec(b *testing.B) {
	m := identity.Ap[int](identity.Of(1))(identity.Of(hotInc))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkHot_Ap_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := identity.Ap[int](identity.Of(i))(identity.Of(hotInc))
		hotUse(m)
	}
}

func BenchmarkHot_Pipeline_Exec(b *testing.B) {
	m := F.Pipe4(
		identity.Of(1),
		identity.Map(hotInc),
		identity.Chain(hotK),
		identity.Map(hotInc),
		identity.Chain(hotK),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}

func BenchmarkHot_Pipeline_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := F.Pipe4(
			identity.Of(i),
			identity.Map(hotInc),
			identity.Chain(hotK),
			identity.Map(hotInc),
			identity.Chain(hotK),
		)
		hotUse(m)
	}
}

func BenchmarkHot_DoBindLet_Exec(b *testing.B) {
	m := F.Pipe2(
		identity.Do(hotState{}),
		identity.Bind(hotSetX, func(s hotState) int { return identity.Of(s.Y + 1) }),
		identity.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
	)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m)
	}
}
