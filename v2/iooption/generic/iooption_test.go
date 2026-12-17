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

package generic

import (
	"strconv"
	"sync"
	"testing"
	"time"

	ET "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type (
	intIO    func() O.Option[int]
	strIO    func() O.Option[string]
	fnIO     func() O.Option[func(int) string]
	nestedIO func() O.Option[intIO]
	plainIO  func() int
	plainStr func() string
)

func countedInt(n *int, a int) plainIO {
	return func() int {
		countEffect(n)
		return a
	}
}

func TestConstructors_Success(t *testing.T) {
	assert.Equal(t, O.Some(1), Of[intIO](1)())
	assert.Equal(t, O.Some(1), Some[intIO](1)())
	assert.Equal(t, O.Some(1), MonadOf[intIO](1)())
	assert.Equal(t, O.None[int](), None[intIO]()())
	assert.Equal(t, O.Some(1), FromOption[intIO](O.Some(1))())
	assert.Equal(t, O.Some(1), FromEither[intIO](ET.Right[string](1))())
	assert.Equal(t, O.None[int](), FromEither[intIO](ET.Left[int]("e"))())

	n := 0
	io := FromIO[intIO](countedInt(&n, 3))
	assert.Equal(t, 0, n)
	assert.Equal(t, O.Some(3), io())
	assert.Equal(t, 1, n)
}

func TestFunctorMonad_Success(t *testing.T) {
	k := func(a int) strIO { return Of[strIO](strconv.Itoa(a)) }

	assert.Equal(t, O.Some("2"), Map[intIO, strIO](strconv.Itoa)(Of[intIO](2))())
	assert.Equal(t, O.Some("2"), MonadMap[intIO, strIO](Of[intIO](2), strconv.Itoa)())
	assert.Equal(t, O.Some("2"), Chain[intIO](k)(Of[intIO](2))())
	assert.Equal(t, O.Some("2"), MonadChain(Of[intIO](2), k)())
	assert.Equal(t, O.Some(2), ChainFirst[intIO](k)(Of[intIO](2))())
	assert.Equal(t, O.Some(2), MonadChainFirst(Of[intIO](2), k)())
	assert.Equal(t, O.Some(2), Flatten[intIO](nestedIO(func() O.Option[intIO] { return O.Some(Of[intIO](2)) }))())

	fab := Of[fnIO](strconv.Itoa)
	assert.Equal(t, O.Some("2"), Ap[strIO, fnIO](Of[intIO](2))(fab)())
	assert.Equal(t, O.Some("2"), MonadAp[strIO](fab, Of[intIO](2))())
	assert.Equal(t, O.None[string](), MonadAp[strIO](fab, None[intIO]())())

	assert.Equal(t, O.Some("2"), ChainOptionK[intIO, strIO](F.Flow2(strconv.Itoa, O.Some[string]))(Of[intIO](2))())
	assert.Equal(t, O.Some("2"), MonadChainOptionK[intIO, strIO](Of[intIO](2), F.Flow2(strconv.Itoa, O.Some[string]))())

	pk := func(a int) plainStr { return func() string { return strconv.Itoa(a) } }
	assert.Equal(t, O.Some("2"), ChainIOK[intIO, strIO](pk)(Of[intIO](2))())
	assert.Equal(t, O.Some("2"), MonadChainIOK[intIO, strIO](Of[intIO](2), pk)())
	assert.Equal(t, O.Some(2), ChainFirstIOK[intIO](pk)(Of[intIO](2))())
	assert.Equal(t, O.Some(2), MonadChainFirstIOK(Of[intIO](2), pk)())
}

func TestNoneShortCircuit_Failure(t *testing.T) {
	calls := 0
	k := func(a int) intIO {
		countEffect(&calls)
		return Of[intIO](a)
	}
	pk := func(a int) plainIO {
		countEffect(&calls)
		return func() int { return a }
	}
	none := None[intIO]()
	results := []intIO{
		Map[intIO, intIO](func(a int) int { countEffect(&calls); return a })(none),
		Chain[intIO](k)(none),
		MonadChain(none, k),
		ChainFirst[intIO](k)(none),
		ChainIOK[intIO, intIO](pk)(none),
		ChainFirstIOK[intIO](pk)(none),
		ChainOptionK[intIO, intIO](func(a int) O.Option[int] { countEffect(&calls); return O.Some(a) })(none),
	}
	for _, r := range results {
		assert.Equal(t, O.None[int](), r())
	}
	assert.Equal(t, 0, calls)
}

func TestOptionize_Success(t *testing.T) {
	calls := 0
	f := func(a int) (int, bool) {
		countEffect(&calls)
		return a, a > 0
	}

	ops := []intIO{
		Optionize0[intIO](func() (int, bool) { return f(1) })(),
		Optionize1[intIO](f)(1),
		Optionize2[intIO](func(a, _ int) (int, bool) { return f(a) })(1, 2),
		Optionize3[intIO](func(a, _, _ int) (int, bool) { return f(a) })(1, 2, 3),
		Optionize4[intIO](func(a, _, _, _ int) (int, bool) { return f(a) })(1, 2, 3, 4),
	}
	assert.Equal(t, 0, calls, "optionized functions must not run at construction time")
	for _, op := range ops {
		assert.Equal(t, O.Some(1), op())
	}
	assert.Equal(t, 5, calls)

	t.Run("each execution calls the function again", func(t *testing.T) {
		ops[1]()
		assert.Equal(t, 6, calls)
	})
}

func TestOptionize_Failure(t *testing.T) {
	none := func() (int, bool) { return 0, false }
	assert.Equal(t, O.None[int](), Optionize0[intIO](none)()())
	assert.Equal(t, O.None[int](), Optionize1[intIO](func(int) (int, bool) { return none() })(1)())
	assert.Equal(t, O.None[int](), Optionize2[intIO](func(int, int) (int, bool) { return none() })(1, 2)())
	assert.Equal(t, O.None[int](), Optionize3[intIO](func(int, int, int) (int, bool) { return none() })(1, 2, 3)())
	assert.Equal(t, O.None[int](), Optionize4[intIO](func(int, int, int, int) (int, bool) { return none() })(1, 2, 3, 4)())
}

func TestAlt_Success(t *testing.T) {
	lazyCalls := 0
	second := func() intIO {
		lazyCalls++
		return Of[intIO](2)
	}

	assert.Equal(t, O.Some(1), Alt(second)(Of[intIO](1))())
	assert.Equal(t, O.Some(1), MonadAlt(Of[intIO](1), second)())
	assert.Equal(t, 0, lazyCalls)

	assert.Equal(t, O.Some(2), Alt(second)(None[intIO]())())
	assert.Equal(t, O.Some(2), MonadAlt(None[intIO](), second)())
	assert.Equal(t, 2, lazyCalls)
}

func TestFold_Success(t *testing.T) {
	onNone := F.Constant(plainStr(F.Constant("none")))
	onSome := func(a int) plainStr { return func() string { return strconv.Itoa(a) } }
	assert.Equal(t, "1", Fold[intIO](onNone, onSome)(Of[intIO](1))())
	assert.Equal(t, "none", Fold[intIO](onNone, onSome)(None[intIO]())())
}

func TestEffects_Integration(t *testing.T) {
	t.Run("Memoize runs once", func(t *testing.T) {
		n := 0
		m := Memoize(FromIO[intIO](countedInt(&n, 1)))
		m()
		m()
		assert.Equal(t, 1, n)
	})

	t.Run("Defer creates a new computation each time", func(t *testing.T) {
		n := 0
		d := Defer(func() intIO {
			n++
			return Of[intIO](n)
		})
		assert.Equal(t, 0, n)
		assert.Equal(t, O.Some(1), d())
		assert.Equal(t, O.Some(2), d())
	})

	t.Run("Delay and After pass the value", func(t *testing.T) {
		assert.Equal(t, O.Some(1), Delay[intIO](time.Millisecond)(Of[intIO](1))())
		assert.Equal(t, O.Some(1), After[intIO](time.Now())(Of[intIO](1))())
	})

	t.Run("MakeIO is the identity", func(t *testing.T) {
		assert.Equal(t, O.Some(utils.Double(1)), MakeIO(Of[intIO](2))())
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
