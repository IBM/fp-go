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

package ioref

import (
	"strconv"
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/readerio"
	"github.com/stretchr/testify/assert"
)

func TestIORefLaws_Success(t *testing.T) {
	t.Run("read after make returns initial value", func(t *testing.T) {
		for i := range 5 {
			assert.Equal(t, i, Read(MakeIORef(i)())())
		}
	})

	t.Run("read after write returns written value", func(t *testing.T) {
		ref := MakeIORef(0)()
		for i := range 5 {
			Write(i * 10)(ref)()
			assert.Equal(t, i*10, Read(ref)())
		}
	})

	t.Run("write after write keeps last value", func(t *testing.T) {
		ref := MakeIORef(0)()
		Write(1)(ref)()
		Write(2)(ref)()
		assert.Equal(t, 2, Read(ref)())
	})

	t.Run("write returns the written value", func(t *testing.T) {
		assert.Equal(t, 7, Write(7)(MakeIORef(0)())())
	})

	t.Run("modify identity leaves value unchanged", func(t *testing.T) {
		ref := MakeIORef(42)()
		assert.Equal(t, 42, Modify(F.Identity[int])(ref)())
		assert.Equal(t, 42, Read(ref)())
	})

	t.Run("modify g after modify f equals modify f then g", func(t *testing.T) {
		f := N.Add(3)
		g := N.Mul(2)
		r1 := MakeIORef(5)()
		Modify(f)(r1)()
		Modify(g)(r1)()
		r2 := MakeIORef(5)()
		Modify(F.Flow2(f, g))(r2)()
		assert.Equal(t, Read(r2)(), Read(r1)())
		assert.Equal(t, 16, Read(r1)())
	})

	t.Run("modify returns the new value", func(t *testing.T) {
		ref := MakeIORef(5)()
		assert.Equal(t, 15, Modify(N.Mul(3))(ref)())
		assert.Equal(t, 15, Read(ref)())
	})

	t.Run("write equals modify with constant", func(t *testing.T) {
		r1 := MakeIORef(1)()
		r2 := MakeIORef(1)()
		assert.Equal(t, Modify(F.Constant1[int](9))(r2)(), Write(9)(r1)())
		assert.Equal(t, Read(r2)(), Read(r1)())
	})

	t.Run("modify with result splits new value and result", func(t *testing.T) {
		ref := MakeIORef(4)()
		res := ModifyWithResult(func(a int) pair.Pair[int, string] {
			return pair.MakePair(a+1, strconv.Itoa(a))
		})(ref)()
		assert.Equal(t, "4", res)
		assert.Equal(t, 5, Read(ref)())
	})

	t.Run("modify variants agree", func(t *testing.T) {
		f := N.Add(10)
		refs := []IORef[int]{MakeIORef(1)(), MakeIORef(1)(), MakeIORef(1)()}
		results := []int{
			Modify(f)(refs[0])(),
			ModifyIOK(F.Flow2(f, io.Of[int]))(refs[1])(),
			ModifyReaderIOK(func(a int) readerio.ReaderIO[int, int] {
				return func(r int) IO[int] { return io.Of(a + r) }
			})(refs[2])(10)(),
		}
		for i, ref := range refs {
			assert.Equal(t, 11, results[i])
			assert.Equal(t, 11, Read(ref)())
		}
	})

	t.Run("reader variant passes the environment", func(t *testing.T) {
		ref := MakeIORef(2)()
		res := ModifyReaderIOKWithResult(func(a int) readerio.ReaderIO[string, pair.Pair[int, string]] {
			return func(r string) IO[pair.Pair[int, string]] {
				return io.Of(pair.MakePair(a*2, r+strconv.Itoa(a)))
			}
		})(ref)("v")()
		assert.Equal(t, "v2", res)
		assert.Equal(t, 4, Read(ref)())
	})
}

func TestIORefLaziness_Success(t *testing.T) {
	t.Run("MakeIORef creates a fresh reference per execution", func(t *testing.T) {
		mk := MakeIORef(1)
		r1 := mk()
		r2 := mk()
		Write(2)(r1)()
		assert.Equal(t, 1, Read(r2)())
		assert.NotSame(t, r1, r2)
	})

	t.Run("operations do not mutate or call functions at construction", func(t *testing.T) {
		ref := MakeIORef(1)()
		calls := 0
		count := func(a int) int { countEffect(&calls); return a + 1 }

		write := Write(100)(ref)
		modify := Modify(count)(ref)
		modifyIOK := ModifyIOK(F.Flow2(count, io.Of[int]))(ref)
		modifyRes := ModifyWithResult(F.Flow2(count, pair.Of[int]))(ref)
		modifyIOKRes := ModifyIOKWithResult(F.Flow2(count, F.Flow2(pair.Of[int], io.Of[pair.Pair[int, int]])))(ref)
		modifyRIO := ModifyReaderIOK(func(a int) readerio.ReaderIO[int, int] {
			return func(r int) IO[int] { countEffect(&calls); return io.Of(a + r) }
		})(ref)
		modifyRIORes := ModifyReaderIOKWithResult(func(a int) readerio.ReaderIO[int, pair.Pair[int, int]] {
			return func(r int) IO[pair.Pair[int, int]] { countEffect(&calls); return io.Of(pair.Of(a + r)) }
		})(ref)
		read := Read(ref)

		// supplying the environment still must not run the effect
		modifyRIOEnv := modifyRIO(1)
		modifyRIOResEnv := modifyRIORes(1)

		assert.Equal(t, 0, calls)
		assert.Equal(t, 1, read())

		assert.Equal(t, 2, modify())
		assert.Equal(t, 3, modifyIOK())
		assert.Equal(t, 4, modifyRes())
		assert.Equal(t, 5, modifyIOKRes())
		assert.Equal(t, 6, modifyRIOEnv())
		assert.Equal(t, 7, modifyRIOResEnv())
		assert.Equal(t, 6, calls)
		assert.Equal(t, 100, write())
		assert.Equal(t, 100, read())
	})

	t.Run("each execution of a modify IO applies the function again", func(t *testing.T) {
		ref := MakeIORef(0)()
		inc := Modify(N.Add(1))(ref)
		for range 3 {
			inc()
		}
		assert.Equal(t, 3, Read(ref)())
	})
}

func TestIORefConcurrency_Integration(t *testing.T) {
	t.Run("concurrent reader modifications are atomic", func(t *testing.T) {
		ref := MakeIORef(0)()
		inc := ModifyReaderIOKWithResult(func(a int) readerio.ReaderIO[int, pair.Pair[int, int]] {
			return func(r int) IO[pair.Pair[int, int]] { return io.Of(pair.MakePair(a+r, a)) }
		})(ref)(1)
		var wg sync.WaitGroup
		for range 100 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				inc()
			}()
		}
		wg.Wait()
		assert.Equal(t, 100, Read(ref)())
	})
}

// effectMu guards the effect logs and counters of the test fixtures, which may run
// concurrently under the parallel Ap, the parallel traversals or the parallel Eq.
var effectMu sync.Mutex

// recordEffect appends values to log, safe for concurrent use.
func recordEffect[T any](log *[]T, values ...T) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*log = append(*log, values...)
}

// countEffect increments counter, safe for concurrent use.
func countEffect[N ~int | ~int32 | ~int64 | ~uint32 | ~uint64](counter *N) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*counter++
}
