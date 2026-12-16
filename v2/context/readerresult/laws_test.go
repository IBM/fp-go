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

package readerresult_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	RR "github.com/IBM/fp-go/v2/context/readerresult"
	RRT "github.com/IBM/fp-go/v2/context/readerresult/testing"
	"github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioresult"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

var errLaw = errors.New("law error")

func TestMonadLaws_Success(t *testing.T) {
	laws := RRT.AssertLaws(t,
		EQ.FromStrictEquals[int](),
		EQ.FromStrictEquals[string](),
		EQ.FromStrictEquals[int](),
		strconv.Itoa,
		func(s string) int { return len(s) },
		t.Context(),
	)
	for i := range 5 {
		assert.True(t, laws(i))
	}
}

func TestDerivedOps_Success(t *testing.T) {
	ctx := t.Context()
	eq := RRT.Eq(EQ.FromStrictEquals[int](), ctx)
	f := func(a int) RR.ReaderResult[string] { return RR.Of(strconv.Itoa(a)) }

	// Map == Chain . Of
	assert.True(t, eq.Equals(RR.Map(N.Add(1))(RR.Of(1)), RR.Chain(F.Flow2(N.Add(1), RR.Of[int]))(RR.Of(1))))
	// Monad and curried variants agree
	assert.True(t, eq.Equals(RR.MonadChain(RR.Of(1), F.Flow2(N.Add(1), RR.Of[int])), RR.Chain(F.Flow2(N.Add(1), RR.Of[int]))(RR.Of(1))))
	// ChainFirst keeps the original value
	assert.True(t, eq.Equals(RR.ChainFirst(f)(RR.Of(3)), RR.Of(3)))
	assert.True(t, eq.Equals(RR.MonadChainFirst(RR.Of(3), f), RR.Of(3)))
	assert.True(t, eq.Equals(RR.TapIOK[int](io.Of[int])(RR.Of(3)), RR.Of(3)))
	// Ap consistent with Chain
	fab := RR.Of(N.Mul(2))
	assert.True(t, eq.Equals(
		RR.MonadAp(fab, RR.Of(4)),
		RR.MonadChain(fab, func(g func(int) int) RR.ReaderResult[int] { return RR.Map(g)(RR.Of(4)) }),
	))
	// MapTo / ChainTo
	assert.True(t, eq.Equals(RR.MapTo[string](7)(RR.Of("x")), RR.Of(7)))
	assert.True(t, eq.Equals(RR.MonadChainTo(RR.Of("x"), RR.Of(7)), RR.Of(7)))
}

func TestMonadMorphism_Success(t *testing.T) {
	ctx := t.Context()
	eq := RRT.Eq(EQ.FromStrictEquals[int](), ctx)
	k := F.Flow2(N.Add(1), result.Of[int])

	// FromEither preserves Of and Chain
	assert.True(t, eq.Equals(RR.FromEither(either.Of[error](1)), RR.Of(1)))
	assert.True(t, eq.Equals(
		RR.FromEither(result.Chain(k)(result.Of(1))),
		RR.Chain(F.Flow2(k, RR.FromEither[int]))(RR.FromEither(result.Of(1))),
	))
	// FromIOResult preserves Of and Chain
	kio := F.Flow2(N.Add(1), ioresult.Of[int])
	assert.True(t, eq.Equals(RR.FromIOResult(ioresult.Of(1)), RR.Of(1)))
	assert.True(t, eq.Equals(
		RR.FromIOResult(ioresult.Chain(kio)(ioresult.Of(1))),
		RR.Chain(F.Flow2(kio, RR.FromIOResult[int]))(RR.FromIOResult(ioresult.Of(1))),
	))
	// FromIO preserves Of
	assert.True(t, eq.Equals(RR.FromIO(io.Of(1)), RR.Of(1)))
}

func TestLaziness_EdgeCases(t *testing.T) {
	n := 0
	eff := func(a int) RR.ReaderResult[int] {
		return func(context.Context) result.Result[int] { n++; return result.Of(a) }
	}
	rr := F.Pipe3(eff(1), RR.Chain(eff), RR.ChainFirst(eff), RR.Map(N.Add(1)))
	assert.Equal(t, 0, n, "construction must not run effects")
	assert.Equal(t, result.Of(2), rr(t.Context()))
	assert.Equal(t, 3, n, "every effect runs exactly once")
}

func TestShortCircuit_Failure(t *testing.T) {
	n := 0
	k := func(a int) RR.ReaderResult[int] {
		return func(context.Context) result.Result[int] { n++; return result.Of(a) }
	}
	rr := F.Pipe2(RR.Left[int](errLaw), RR.Chain(k), RR.ChainFirst(k))
	assert.Equal(t, result.Left[int](errLaw), rr(t.Context()))
	assert.Equal(t, 0, n)
}

func TestCancellation_EdgeCases(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	n := 0
	k := func(a int) RR.ReaderResult[int] {
		return func(context.Context) result.Result[int] { n++; return result.Of(a) }
	}
	start := func(context.Context) result.Result[int] { return result.Of(1) }
	assert.True(t, result.IsLeft(RR.Chain(k)(start)(ctx)))
	assert.True(t, result.IsLeft(RR.MonadChain(start, k)(ctx)))
	assert.True(t, result.IsLeft(RR.ChainFirst(k)(start)(ctx)))
	assert.True(t, result.IsLeft(RR.MonadChainFirst(start, k)(ctx)))
	assert.True(t, result.IsLeft(RR.TraverseArray(k)([]int{1})(ctx)))
	assert.True(t, result.IsLeft(RR.OrElse(func(error) RR.ReaderResult[int] { return k(0) })(RR.Left[int](errLaw))(ctx)))
	assert.Equal(t, 0, n)
	// the cancellation cause is reported
	_, err := result.Unwrap(RR.Chain(k)(start)(ctx))
	assert.ErrorIs(t, err, context.Canceled)
}
