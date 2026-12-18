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

//go:build !race

package readerresult_test

// Allocation guards for the hot paths. The fixtures are static (top level
// values and functions returning a pre-built value), so only allocations
// made by the library are counted. Coverage instrumentation changes
// inlining, so the guards are skipped under -cover.

import (
	"testing"

	RR "github.com/IBM/fp-go/v2/context/readerresult"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/tailrec"
)

var (
	allocTwo    = RR.Of(2)
	allocLeft   = RR.Left[int](errBench)
	allocBounce = RR.Of(tailrec.Bounce[int](0))
	allocLand   = RR.Of(tailrec.Land[int](0))
	allocState  = RR.Of(hotState{})
)

func allocK(int) RR.ReaderResult[int] { return allocTwo }

func allocKState(hotState) RR.ReaderResult[int] { return allocTwo }

func allocKLeft(error) RR.ReaderResult[int] { return allocTwo }

func allocKRec(n int) RR.ReaderResult[tailrec.Trampoline[int, int]] {
	if n <= 0 {
		return allocLand
	}
	return allocBounce
}

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if testing.CoverMode() != "" {
		t.Skip("allocation counts differ under coverage instrumentation")
	}
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		m := RR.Map(hotInc)(RR.Of(1))
		assertAllocs(t, 0, func() { hotUse(m(benchCtx)) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := RR.Chain(allocK)(RR.Of(1))
		assertAllocs(t, 0, func() { hotUse(m(benchCtx)) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := RR.ChainFirst(allocK)(RR.Of(1))
		assertAllocs(t, 0, func() { hotUse(m(benchCtx)) })
	})
	t.Run("OrElse", func(t *testing.T) {
		m := RR.OrElse(allocKLeft)(allocLeft)
		assertAllocs(t, 0, func() { hotUse(m(benchCtx)) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := RR.Ap[int, int](RR.Of(1))(RR.Of(hotInc))
		assertAllocs(t, 0, func() { hotUse(m(benchCtx)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(RR.Of(1), RR.Map(hotInc), RR.Chain(allocK), RR.Map(hotInc), RR.Chain(allocK))
		assertAllocs(t, 0, func() { hotUse(m(benchCtx)) })
	})
	t.Run("Left_Pipeline", func(t *testing.T) {
		m := F.Pipe4(allocLeft, RR.Map(hotInc), RR.Chain(allocK), RR.Map(hotInc), RR.Chain(allocK))
		assertAllocs(t, 0, func() { hotUse(m(benchCtx)) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe3(
			RR.Do(hotState{}),
			RR.Bind(hotSetX, allocKState),
			RR.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
			RR.ApS(hotSetX, allocTwo),
		)
		// class 2: hotSetX (Bind, ApS) and hotSetY (Let) each return a closure capturing their argument
		assertAllocs(t, 3, func() { hotUse(m(benchCtx)) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := RR.TraverseArray(allocK)(hotInput)
		// class 1: the result slice
		assertAllocs(t, 1, func() { hotUse(m(benchCtx)) })
	})
	t.Run("TailRec", func(t *testing.T) {
		m := RR.TailRec(allocKRec)(1000)
		assertAllocs(t, 0, func() { hotUse(m(benchCtx)) })
	})
}

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RR.Map(hotInc)(RR.Of(1))(benchCtx)) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RR.Chain(allocK)(RR.Of(1))(benchCtx)) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RR.ChainFirst(allocK)(RR.Of(1))(benchCtx)) })
	})
	t.Run("OrElse", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(RR.OrElse(allocKLeft)(allocLeft)(benchCtx)) })
	})
	t.Run("Ap", func(t *testing.T) {
		// class 3: the operand is captured by the curried operator (as in readereither)
		assertAllocs(t, 1, func() { hotUse(RR.Ap[int, int](RR.Of(1))(RR.Of(hotInc))(benchCtx)) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe4(RR.Of(1), RR.Map(hotInc), RR.Chain(allocK), RR.Map(hotInc), RR.Chain(allocK))(benchCtx))
		})
	})
	t.Run("DoBindLet", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe2(
				allocState,
				RR.Bind(hotSetX, allocKState),
				RR.Let(hotSetY, func(s hotState) int { return s.X * 2 }),
			)(benchCtx))
		})
	})
	t.Run("TraverseArray", func(t *testing.T) {
		// class 1: the slice of element readers (f is applied at build time) and the result slice
		assertAllocs(t, 2, func() { hotUse(RR.TraverseArray(allocK)(hotInput)(benchCtx)) })
	})
}
