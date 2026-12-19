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

package testing

import (
	"context"
	"errors"
	"strconv"
	"testing"

	RIOR "github.com/IBM/fp-go/v2/context/readerioresult"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/stretchr/testify/assert"
)

type ctxKey int

const nameKey ctxKey = 0

func boolToInt(a bool) int {
	if a {
		return 1
	}
	return 0
}

func TestMonadLaws_Success(t *testing.T) {
	eqa := EQ.FromStrictEquals[bool]()
	eqb := EQ.FromStrictEquals[int]()
	eqc := EQ.FromStrictEquals[string]()

	laws := AssertLaws(t, eqa, eqb, eqc, boolToInt, strconv.Itoa, t.Context())

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

// TestMonadLawsSeq_Success checks the laws with the sequential Ap.
func TestMonadLawsSeq_Success(t *testing.T) {
	eqa := EQ.FromStrictEquals[bool]()
	eqb := EQ.FromStrictEquals[int]()
	eqc := EQ.FromStrictEquals[string]()
	ctx := t.Context()

	laws := L.AssertLaws(t,
		Eq(eqa, ctx), Eq(eqb, ctx), Eq(eqc, ctx),
		RIOR.Of[bool], RIOR.Of[int], RIOR.Of[string],
		RIOR.Of[func(bool) bool], RIOR.Of[func(bool) int], RIOR.Of[func(int) string], RIOR.Of[func(func(bool) int) int],
		RIOR.MonadMap[bool, bool], RIOR.MonadMap[bool, int], RIOR.MonadMap[bool, string], RIOR.MonadMap[int, string],
		RIOR.MonadMap[func(int) string, func(func(bool) int) func(bool) string],
		RIOR.MonadChain[bool, bool], RIOR.MonadChain[bool, int], RIOR.MonadChain[bool, string], RIOR.MonadChain[int, string],
		RIOR.MonadApSeq[bool, bool], RIOR.MonadApSeq[int, bool], RIOR.MonadApSeq[string, int], RIOR.MonadApSeq[string, bool],
		RIOR.MonadApSeq[int, func(bool) int], RIOR.MonadApSeq[func(bool) string, func(bool) int],
		boolToInt, strconv.Itoa,
	)

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

// TestDerivedLaws_Success checks Map == Chain . Of, Ap consistent with Chain, and
// ChainFirst keeping the original value.
func TestDerivedLaws_Success(t *testing.T) {
	ctx := t.Context()
	eqi := Eq(EQ.FromStrictEquals[int](), ctx)
	eqs := Eq(EQ.FromStrictEquals[string](), ctx)
	err := errors.New("boom")

	for _, fa := range []RIOR.ReaderIOResult[int]{RIOR.Of(42), RIOR.Left[int](err)} {
		assert.True(t, eqs.Equals(
			RIOR.Map(strconv.Itoa)(fa),
			RIOR.Chain(F.Flow2(strconv.Itoa, RIOR.Of[string]))(fa),
		))
		fab := RIOR.Of(strconv.Itoa)
		assert.True(t, eqs.Equals(
			RIOR.MonadAp(fab, fa),
			RIOR.MonadChain(fab, func(f func(int) string) RIOR.ReaderIOResult[string] { return RIOR.Map(f)(fa) }),
		))
		assert.True(t, eqi.Equals(
			RIOR.ChainFirst(F.Flow2(strconv.Itoa, RIOR.Of[string]))(fa),
			fa,
		))
	}
}

func TestEq_Success(t *testing.T) {
	err := errors.New("boom")
	ctx := context.WithValue(t.Context(), nameKey, "x")
	eq := Eq(EQ.FromStrictEquals[string](), ctx)
	name := RIOR.FromReader(func(ctx context.Context) string { return ctx.Value(nameKey).(string) })

	assert.True(t, eq.Equals(name, RIOR.Of("x")))
	assert.True(t, eq.Equals(RIOR.Left[string](err), RIOR.Left[string](err)))
}

func TestEq_Failure(t *testing.T) {
	err := errors.New("boom")
	ctx := context.WithValue(t.Context(), nameKey, "x")
	eq := Eq(EQ.FromStrictEquals[string](), ctx)
	name := RIOR.FromReader(func(ctx context.Context) string { return ctx.Value(nameKey).(string) })

	assert.False(t, eq.Equals(name, RIOR.Of("y")))
	assert.False(t, eq.Equals(RIOR.Left[string](err), RIOR.Of("x")))
}
