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

package fromreader_test

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/internal/chain"
	FR "github.com/IBM/fp-go/v2/internal/fromreader"
	R "github.com/IBM/fp-go/v2/reader"
	"github.com/stretchr/testify/assert"
)

type (
	// Reader is the monad used to instantiate the helpers (fromReader = Identity)
	Reader[A any] = R.Reader[int, A]

	state struct {
		a int
		b string
	}
)

var (
	add    = func(n int) Reader[int] { return func(r int) int { return n + r } }
	format = func(n int) Reader[string] { return func(r int) string { return strconv.Itoa(n * r) } }
)

func chainFirst[A, B any](f func(A) Reader[B]) func(Reader[A]) Reader[A] {
	return C.ChainFirst(R.Chain[int, A, A], R.Map[int, B, A], f)
}

func monadChainFirst[A, B any](ma Reader[A], f func(A) Reader[B]) Reader[A] {
	return C.MonadChainFirst(R.MonadChain[int, A, A], R.MonadMap[int, B, A], ma, f)
}

func TestAsk_Success(t *testing.T) {
	assert.Equal(t, 42, FR.Ask(F.Identity[Reader[int]])()(42))
}

func TestAsks_Success(t *testing.T) {
	assert.Equal(t, "42", FR.Asks(F.Identity[Reader[string]])(strconv.Itoa)(42))
}

func TestFromReaderK_Success(t *testing.T) {
	assert.Equal(t, 5, FR.FromReaderK(F.Identity[Reader[int]], add)(2)(3))
}

func TestChainReaderK_Success(t *testing.T) {
	assert.Equal(t, 5, FR.ChainReaderK(R.Chain[int, int, int], F.Identity[Reader[int]], add)(R.Of[int](2))(3))
	assert.Equal(t, 5, FR.MonadChainReaderK(R.MonadChain[int, int, int], F.Identity[Reader[int]], R.Of[int](2), add)(3))
}

func TestChainFirstReaderK_Success(t *testing.T) {
	calls := 0
	f := func(n int) Reader[string] {
		calls++
		return format(n)
	}
	assert.Equal(t, 2, FR.ChainFirstReaderK(chainFirst[int, string], F.Identity[Reader[string]], f)(R.Of[int](2))(3))
	assert.Equal(t, 2, FR.MonadChainFirstReaderK(monadChainFirst[int, string], F.Identity[Reader[string]], R.Of[int](2), f)(3))
	assert.Equal(t, 2, calls)
}

func TestBindReaderK_Success(t *testing.T) {
	setB := func(b string) func(state) state {
		return func(s state) state {
			s.b = b
			return s
		}
	}
	getB := func(s state) Reader[string] { return format(s.a) }

	bind := FR.BindReaderK(R.Chain[int, state, state], R.Map[int, string, state], F.Identity[Reader[string]], setB, getB)
	manual := R.Chain(func(s state) Reader[state] {
		return F.Pipe1(getB(s), R.Map[int](F.Flip(setB)(s)))
	})

	for i := range 3 {
		ma := R.Of[int](state{a: i})
		assert.Equal(t, manual(ma)(5), bind(ma)(5))
	}
	assert.Equal(t, state{a: 2, b: "10"}, bind(R.Of[int](state{a: 2}))(5))
}
