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

package readerio_test

// Allocation guards for the hot paths. The race detector changes allocation
// behaviour, so these only run without -race.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	readerio "github.com/IBM/fp-go/v2/readerio"
	"github.com/IBM/fp-go/v2/tailrec"
)

// Non-allocating user callbacks, so that the guards below only count what the
// library allocates.
var (
	ioTwo      = io.Of(2)
	rioTwo     = func(int) io.IO[int] { return ioTwo }
	rioLand    = func(int) io.IO[tailrec.Trampoline[int, int]] { return ioLand }
	ioLand     = io.Of(tailrec.Land[int](0))
	rioBounces = func() []readerio.ReaderIO[int, tailrec.Trampoline[int, int]] {
		out := make([]readerio.ReaderIO[int, tailrec.Trampoline[int, int]], 1001)
		out[0] = rioLand
		for i := 1; i < len(out); i++ {
			b := io.Of(tailrec.Bounce[int](i - 1))
			out[i] = func(int) io.IO[tailrec.Trampoline[int, int]] { return b }
		}
		return out
	}()
)

func kStatic(int) readerio.ReaderIO[int, int] { return rioTwo }

func ioKStatic(int) io.IO[int] { return ioTwo }

func countdownStatic(n int) readerio.ReaderIO[int, tailrec.Trampoline[int, int]] {
	return rioBounces[n]
}

func readerKStatic(a int) func(int) int { return hotInc }

func assertAllocs(t *testing.T, want float64, f func()) {
	t.Helper()
	if got := testing.AllocsPerRun(100, f); got != want {
		t.Errorf("allocs per run: got %v, want %v", got, want)
	}
}

func TestAllocs_Exec(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		m := readerio.Map[int](hotInc)(rioTwo)
		// class 3: the IO closure returned through the reader called by value
		assertAllocs(t, 1, func() { hotUse(m(1)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		m := readerio.Chain(kStatic)(rioTwo)
		// class 3: see Map
		assertAllocs(t, 1, func() { hotUse(m(1)()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		m := readerio.ChainFirst(kStatic)(rioTwo)
		// class 3: see Map
		assertAllocs(t, 1, func() { hotUse(m(1)()) })
	})
	t.Run("Pipeline", func(t *testing.T) {
		m := F.Pipe4(rioTwo, readerio.Map[int](hotInc), readerio.Chain(kStatic), readerio.Map[int](hotInc), readerio.Chain(kStatic))
		// class 3: one IO closure per stage, each captures the IO of the previous stage
		assertAllocs(t, 4, func() { hotUse(m(1)()) })
	})
	t.Run("DoBindLet", func(t *testing.T) {
		m := F.Pipe2(
			readerio.Do[int](hotState{}),
			readerio.Bind(hotSetX, kStateStatic),
			readerio.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
		)
		// class 3: the IO closure of each stage and the IO of Do;
		// class 2: hotSetX and hotSetY each return a closure capturing their argument
		assertAllocs(t, 5, func() { hotUse(m(1)()) })
	})
	t.Run("MonadApSeq", func(t *testing.T) {
		m := readerio.MonadApSeq(readerio.FromIO[int](io.Of(hotInc)), rioTwo)
		// class 3: see Map
		assertAllocs(t, 1, func() { hotUse(m(1)()) })
	})
	t.Run("ChainIOK", func(t *testing.T) {
		m := readerio.ChainIOK[int](ioKStatic)(rioTwo)
		// class 3: see Map
		assertAllocs(t, 1, func() { hotUse(m(1)()) })
	})
	t.Run("ChainReaderK", func(t *testing.T) {
		m := readerio.ChainReaderK(readerKStatic)(rioTwo)
		// class 3: see Map
		assertAllocs(t, 1, func() { hotUse(m(1)()) })
	})
	t.Run("TailRec", func(t *testing.T) {
		m := readerio.TailRec(countdownStatic)(1000)
		// class 3: the IO closure of the loop; no allocation per step
		assertAllocs(t, 1, func() { hotUse(m(1)()) })
	})
	t.Run("Memoize", func(t *testing.T) {
		m := readerio.Memoize(rioTwo)
		hotUse(m(1)())
		// class 3: the IO closure returned through the reader called by value
		assertAllocs(t, 1, func() { hotUse(m(1)()) })
	})
	t.Run("Ap", func(t *testing.T) {
		m := readerio.Ap[int](rioTwo)(readerio.FromIO[int](io.Of(hotInc)))
		// class 3: see Map; class 4: the shared result slot and the goroutine closure
		assertAllocs(t, 3, func() { hotUse(m(1)()) })
	})
	t.Run("TraverseArray", func(t *testing.T) {
		m := readerio.TraverseArray(kStatic)(hotInput)
		// class 1 + 3: the slice of element IOs and the IO closure;
		// class 1 + 4: result slice, shared state and the one method value all goroutines start from
		assertAllocs(t, 5, func() { hotUse(m(1)()) })
	})
}

func kStateStatic(hotState) readerio.ReaderIO[int, int] { return rioTwo }

func TestAllocs_Build(t *testing.T) {
	t.Run("Map", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.Map[int](hotInc)(readerio.Of[int](1))(1)()) })
	})
	t.Run("MonadMap", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.MonadMap(readerio.Of[int](1), hotInc)(1)()) })
	})
	t.Run("Chain", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.Chain(kStatic)(readerio.Of[int](1))(1)()) })
	})
	t.Run("ChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.ChainFirst(kStatic)(readerio.Of[int](1))(1)()) })
	})
	t.Run("MonadChainFirst", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.MonadChainFirst(readerio.Of[int](1), kStatic)(1)()) })
	})
	t.Run("ChainIOK", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.ChainIOK[int](ioKStatic)(readerio.Of[int](1))(1)()) })
	})
	t.Run("ChainFirstIOK", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.ChainFirstIOK[int](ioKStatic)(readerio.Of[int](1))(1)()) })
	})
	t.Run("ChainReaderK", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.ChainReaderK(readerKStatic)(readerio.Of[int](1))(1)()) })
	})
	t.Run("ChainFirstReaderK", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.ChainFirstReaderK(readerKStatic)(readerio.Of[int](1))(1)()) })
	})
	t.Run("MapTo", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.MapTo[int, int](2)(readerio.Of[int](1))(1)()) })
	})
	t.Run("Flap", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.Flap[int, int](1)(readerio.Of[int](hotInc))(1)()) })
	})
	t.Run("MonadApSeq", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.MonadApSeq(readerio.Of[int](hotInc), readerio.Of[int](1))(1)()) })
	})
	t.Run("Ask", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.Ask[int]()(1)()) })
	})
	t.Run("Asks", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.Asks(hotInc)(1)()) })
	})
	t.Run("Delay", func(t *testing.T) {
		assertAllocs(t, 0, func() { hotUse(readerio.Delay[int, int](0)(readerio.Of[int](1))(1)()) })
	})
	t.Run("BindTo", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(readerio.BindTo[int](func(x int) hotState { return hotState{X: x} })(readerio.Of[int](1))(1)())
		})
	})
	t.Run("DoBindLet", func(t *testing.T) {
		assertAllocs(t, 0, func() {
			hotUse(F.Pipe2(
				readerio.Do[int](hotState{}),
				readerio.Bind(hotSetX, kStateStatic),
				readerio.Let[int](hotSetY, func(s hotState) int { return s.X * 2 }),
			)(1)())
		})
	})
	t.Run("Flatten", func(t *testing.T) {
		// class 3: the inner reader is a value of the outer IO and escapes
		assertAllocs(t, 1, func() { hotUse(readerio.Flatten(readerio.Of[int](readerio.Of[int](1)))(1)()) })
	})
	t.Run("WithResource", func(t *testing.T) {
		release := func(int) readerio.ReaderIO[int, int] { return rioTwo }
		// class 3: onCreate is captured by the reader that WithResource returns
		assertAllocs(t, 19, func() {
			hotUse(readerio.WithResource[int, int, int](readerio.Of[int](1), release)(kStatic)(1)())
		})
	})
	t.Run("MonadApPar", func(t *testing.T) {
		// class 4: the shared result slot and the goroutine closure, plus the
		// IO of fa captured by the goroutine (class 3)
		assertAllocs(t, 3, func() {
			hotUse(readerio.MonadApPar(readerio.Of[int](hotInc), readerio.Of[int](1))(1)())
		})
	})
}
