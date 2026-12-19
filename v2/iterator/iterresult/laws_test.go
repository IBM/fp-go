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

package iterresult

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/iterator/iter"
	IE "github.com/IBM/fp-go/v2/iterator/itereither"
	N "github.com/IBM/fp-go/v2/number"
	R "github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

var errE = errors.New("e")

func mixedR() SeqResult[int] {
	return iter.From(R.Of(1), R.Left[int](errE), R.Of(3))
}

func expandR(n int) SeqResult[int] {
	return iter.From(R.Of(n), R.Left[int](fmt.Errorf("x%d", n)), R.Of(n*10))
}

func recoverR(e error) SeqResult[int] {
	return iter.From(R.Of(len(e.Error())), R.Left[int](fmt.Errorf("r%w", e)))
}

func sortedR[A any](rs []Result[A]) []string {
	ss := make([]string, len(rs))
	for i, r := range rs {
		ss[i] = fmt.Sprint(r)
	}
	slices.Sort(ss)
	return ss
}

func countingR(n *atomic.Int32, rs ...Result[int]) SeqResult[int] {
	return func(yield func(Result[int]) bool) {
		for _, r := range rs {
			n.Add(1)
			if !yield(r) {
				return
			}
		}
	}
}

// TestEqualsItereither_Success checks that iterresult behaves exactly like
// itereither specialised to error.
func TestEqualsItereither_Success(t *testing.T) {
	c := collectResults[int]
	cs := collectResults[string]
	ok := func(n int) R.Result[int] { return R.Of(n * 2) }
	io := func(n int) IO[int] { return func() int { return n + 1 } }
	ior := func(n int) IOResult[int] { return func() Result[int] { return R.Of(n - 1) } }
	fn := iter.From(R.Of(N.Add(1)), R.Left[func(int) int](errE))

	cases := map[string][2][]Result[int]{
		"Of":                    {c(Of(1)), c(IE.Of[error](1))},
		"MonadOf":               {c(MonadOf(1)), c(IE.MonadOf[error](1))},
		"Right":                 {c(Right(1)), c(IE.Right[error](1))},
		"Left":                  {c(Left[int](errE)), c(IE.Left[int](errE))},
		"LeftSeq":               {c(LeftSeq[int](iter.From(errE))), c(IE.LeftSeq[int](iter.From(errE)))},
		"RightSeq":              {c(RightSeq(iter.From(1, 2))), c(IE.RightSeq[error](iter.From(1, 2)))},
		"FromSeq":               {c(FromSeq(iter.From(1, 2))), c(IE.FromSeq[error](iter.From(1, 2)))},
		"FromResult":            {c(FromResult(R.Of(1))), c(IE.FromEither(R.Of(1)))},
		"FromIOResult":          {c(FromIOResult(ior(1))), c(IE.FromIOEither(ior(1)))},
		"Map":                   {c(Map(N.Mul(2))(mixedR())), c(IE.Map[error](N.Mul(2))(mixedR()))},
		"MonadMapTo":            {c(MonadMapTo(mixedR(), 7)), c(IE.MonadMapTo(mixedR(), 7))},
		"MapTo":                 {c(MapTo[int](7)(mixedR())), c(IE.MapTo[error, int](7)(mixedR()))},
		"Chain":                 {c(Chain(expandR)(mixedR())), c(IE.Chain(expandR)(mixedR()))},
		"MonadChain":            {c(MonadChain(mixedR(), expandR)), c(IE.MonadChain(mixedR(), expandR))},
		"Flatten":               {c(Flatten(MonadMap(mixedR(), expandR))), c(IE.Flatten(IE.MonadMap(mixedR(), expandR)))},
		"MonadChainTo":          {c(MonadChainTo(mixedR(), Of(5))), c(IE.MonadChainTo(mixedR(), Of(5)))},
		"ChainTo":               {c(ChainTo[int](Of(5))(mixedR())), c(IE.ChainTo[int](Of(5))(mixedR()))},
		"MonadChainToSeq":       {c(MonadChainToSeq(mixedR(), iter.From(5))), c(IE.MonadChainToSeq(mixedR(), iter.From(5)))},
		"ChainToSeq":            {c(ChainToSeq[int](iter.From(5))(mixedR())), c(IE.ChainToSeq[error, int](iter.From(5))(mixedR()))},
		"MonadChainFirst":       {c(MonadChainFirst(mixedR(), expandR)), c(IE.MonadChainFirst(mixedR(), expandR))},
		"MonadTap":              {c(MonadTap(mixedR(), expandR)), c(IE.MonadTap(mixedR(), expandR))},
		"ChainFirst":            {c(ChainFirst(expandR)(mixedR())), c(IE.ChainFirst(expandR)(mixedR()))},
		"Tap":                   {c(Tap(expandR)(mixedR())), c(IE.Tap(expandR)(mixedR()))},
		"ChainResultK":          {c(ChainResultK(ok)(mixedR())), c(IE.ChainEitherK(ok)(mixedR()))},
		"MonadChainResultK":     {c(MonadChainResultK(mixedR(), ok)), c(IE.MonadChainEitherK(mixedR(), ok))},
		"MonadChainFirstEither": {c(MonadChainFirstEitherK(mixedR(), ok)), c(IE.MonadChainFirstEitherK(mixedR(), ok))},
		"ChainFirstEitherK":     {c(ChainFirstEitherK(ok)(mixedR())), c(IE.ChainFirstEitherK(ok)(mixedR()))},
		"MonadChainFirstResult": {c(MonadChainFirstResultK(mixedR(), ok)), c(IE.MonadChainFirstEitherK(mixedR(), ok))},
		"ChainFirstResultK":     {c(ChainFirstResultK(ok)(mixedR())), c(IE.ChainFirstEitherK(ok)(mixedR()))},
		"MonadTapEitherK":       {c(MonadTapEitherK(mixedR(), ok)), c(IE.MonadTapEitherK(mixedR(), ok))},
		"TapEitherK":            {c(TapEitherK(ok)(mixedR())), c(IE.TapEitherK(ok)(mixedR()))},
		"MonadTapResultK":       {c(MonadTapResultK(mixedR(), ok)), c(IE.MonadTapEitherK(mixedR(), ok))},
		"TapResultK":            {c(TapResultK(ok)(mixedR())), c(IE.TapEitherK(ok)(mixedR()))},
		"MonadAp":               {c(MonadAp(fn, mixedR())), c(IE.MonadAp(fn, mixedR()))},
		"Ap":                    {c(Ap[int](mixedR())(fn)), c(IE.Ap[int](mixedR())(fn))},
		"MonadFlap":             {c(MonadFlap(fn, 1)), c(IE.MonadFlap(fn, 1))},
		"Flap":                  {c(Flap[int](1)(fn)), c(IE.Flap[error, int](1)(fn))},
		"MonadApFirst":          {c(MonadApFirst(mixedR(), Of("x"))), c(IE.MonadApFirst(mixedR(), Of("x")))},
		"ApFirst":               {c(ApFirst[int](Of("x"))(mixedR())), c(IE.ApFirst[int](Of("x"))(mixedR()))},
		"MapLeft":               {c(MapLeft[int](F.Identity[error])(mixedR())), c(IE.MapLeft[int](F.Identity[error])(mixedR()))},
		"MonadChainLeft":        {c(MonadChainLeft(mixedR(), recoverR)), c(IE.MonadChainLeft(mixedR(), recoverR))},
		"ChainLeft":             {c(ChainLeft(recoverR)(mixedR())), c(IE.ChainLeft(recoverR)(mixedR()))},
		"OrElse":                {c(OrElse(recoverR)(mixedR())), c(IE.OrElse(recoverR)(mixedR()))},
		"MonadChainFirstLeft":   {c(MonadChainFirstLeft(mixedR(), recoverR)), c(IE.MonadChainFirstLeft(mixedR(), recoverR))},
		"ChainFirstLeft":        {c(ChainFirstLeft[int](recoverR)(mixedR())), c(IE.ChainFirstLeft[int](recoverR)(mixedR()))},
		"MonadTapLeft":          {c(MonadTapLeft(mixedR(), recoverR)), c(IE.MonadTapLeft(mixedR(), recoverR))},
		"TapLeft":               {c(TapLeft[int](recoverR)(mixedR())), c(IE.TapLeft[int](recoverR)(mixedR()))},
		"MonadAlt":              {c(MonadAlt(mixedR(), F.Constant(Of(9)))), c(IE.MonadAlt(mixedR(), F.Constant(Of(9))))},
		"Alt":                   {c(Alt(F.Constant(Of(9)))(mixedR())), c(IE.Alt(F.Constant(Of(9)))(mixedR()))},
		"AltSemigroup":          {c(AltSemigroup[int]().Concat(mixedR(), Of(9))), c(IE.AltSemigroup[error, int]().Concat(mixedR(), Of(9)))},
		"ApplicativeMonoid":     {c(ApplicativeMonoid(N.MonoidSum[int]()).Concat(mixedR(), Of(9))), c(IE.ApplicativeMonoid[error](N.MonoidSum[int]()).Concat(mixedR(), Of(9)))},
		"MonadFilter":           {c(MonadFilter(mixedR(), N.MoreThan(1))), c(IE.MonadFilter(mixedR(), N.MoreThan(1)))},
		"ChainIOK":              {c(ChainIOK(io)(mixedR())), c(IE.ChainIOK[error](io)(mixedR()))},
		"MonadTapIOK":           {c(MonadTapIOK(mixedR(), io)), c(IE.MonadTapIOK(mixedR(), io))},
		"ChainIOResultK":        {c(ChainIOResultK(ior)(mixedR())), c(IE.ChainIOEitherK(ior)(mixedR()))},
		"TapIOResultK":          {c(TapIOResultK(ior)(mixedR())), c(IE.TapIOEitherK(ior)(mixedR()))},
		"MonadTapIOResultK":     {c(MonadTapIOResultK(mixedR(), ior)), c(IE.MonadTapIOEitherK(mixedR(), ior))},
		"StopOnError":           {c(StopOnError(mixedR())), c(IE.StopOnLeft(mixedR()))},
		"Bracket": {
			c(Bracket(Of(1), expandR, func(int, Result[int]) SeqResult[int] { return Of(0) })),
			c(IE.Bracket(Of(1), expandR, func(int, Result[int]) SeqResult[int] { return Of(0) })),
		},
		"WithResource": {
			c(WithResource[int](Of(1), Of[int])(expandR)),
			c(IE.WithResource[int](Of(1), IE.Of[error, int])(expandR)),
		},
		"Monad": {
			c(Monad[int, int]().Chain(expandR)(Pointed[int]().Of(2))),
			c(IE.Monad[error, int, int]().Chain(expandR)(IE.Pointed[error, int]().Of(2))),
		},
		"Functor": {c(Functor[int, int]().Map(N.Mul(2))(mixedR())), c(IE.Functor[error, int, int]().Map(N.Mul(2))(mixedR()))},
	}
	for name, cs := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, cs[1], cs[0])
		})
	}

	t.Run("string results", func(t *testing.T) {
		assert.Equal(t, cs(MonadApSecond(mixedR(), Of("x"))), cs(IE.MonadApSecond(mixedR(), Of("x"))))
		assert.Equal(t, cs(ApSecond[int](Of("x"))(mixedR())), cs(IE.ApSecond[int](Of("x"))(mixedR())))
		assert.Equal(t, cs(MonadBiMap(mixedR(), F.Identity[error], strconv.Itoa)), cs(IE.MonadBiMap(mixedR(), F.Identity[error], strconv.Itoa)))
		assert.Equal(t, cs(BiMap(F.Identity[error], strconv.Itoa)(mixedR())), cs(IE.BiMap(F.Identity[error], strconv.Itoa)(mixedR())))
	})

	t.Run("merge variants are permutations", func(t *testing.T) {
		assert.Equal(t, sortedR(c(MonadMergeMap(mixedR(), expandR))), sortedR(c(IE.MonadChain(mixedR(), expandR))))
		assert.Equal(t, sortedR(c(MergeMap(expandR)(mixedR()))), sortedR(c(IE.Chain(expandR)(mixedR()))))
		assert.Equal(t, sortedR(c(MonadMergeMapFirstEitherK(mixedR(), ok))), sortedR(c(IE.MonadChainFirstEitherK(mixedR(), ok))))
		assert.Equal(t, sortedR(c(MergeMapFirstEitherK(ok)(mixedR()))), sortedR(c(IE.ChainFirstEitherK(ok)(mixedR()))))
		assert.Equal(t, sortedR(c(MonadMergeMapFirstResultK(mixedR(), ok))), sortedR(c(IE.ChainFirstEitherK(ok)(mixedR()))))
		assert.Equal(t, sortedR(c(MergeMapFirstResultK(ok)(mixedR()))), sortedR(c(IE.ChainFirstEitherK(ok)(mixedR()))))
	})

	t.Run("eliminators", func(t *testing.T) {
		onLeft := F.Constant1[error](iter.From(-1))
		assert.Equal(t, slices.Collect(Fold(onLeft, iter.Of[int])(mixedR())), slices.Collect(IE.Fold(onLeft, iter.Of[int])(mixedR())))
		assert.Equal(t, slices.Collect(GetOrElseOf[int](F.Constant1[error](0))(mixedR())), []int{1, 0, 3})
		assert.Equal(t, R.Left[[]int](errE), Collect(mixedR())())
		assert.Equal(t, R.Of([]int{1, 3}), Collect(iter.From(R.Of(1), R.Of(3)))())
	})

	t.Run("traversals", func(t *testing.T) {
		as := []int{1, 2}
		ws := func(i, a int) SeqResult[int] { return Of(i + a) }
		assert.Equal(t, collectResults(TraverseArray(Of[int])(as)), collectResults(IE.TraverseArray(Of[int])(as)))
		assert.Equal(t, collectResults(TraverseArrayWithIndex(ws)(as)), collectResults(IE.TraverseArrayWithIndex(ws)(as)))
		assert.Equal(t, collectResults(SequenceArray([]SeqResult[int]{Of(1), mixedR()})), collectResults(IE.SequenceArray([]SeqResult[int]{Of(1), mixedR()})))
		m := map[string]int{"a": 1}
		wk := func(k string, a int) SeqResult[string] { return Of(k + strconv.Itoa(a)) }
		assert.Equal(t, collectResults(TraverseRecord[string](Of[int])(m)), collectResults(IE.TraverseRecord[string](Of[int])(m)))
		assert.Equal(t, collectResults(TraverseRecordWithIndex(wk)(m)), collectResults(IE.TraverseRecordWithIndex(wk)(m)))
		assert.Equal(t, collectResults(SequenceRecord(map[string]SeqResult[int]{"a": Of(1)})), collectResults(IE.SequenceRecord(map[string]SeqResult[int]{"a": Of(1)})))
	})
}

func TestLaziness_Success(t *testing.T) {
	var n atomic.Int32
	src := countingR(&n, R.Of(1), R.Left[int](errE), R.Of(3))
	_ = Map(N.Mul(2))(src)
	_ = Chain(expandR)(src)
	_ = ChainLeft(recoverR)(src)
	_ = TapLeft[int](recoverR)(src)
	_ = OrElse(recoverR)(src)
	_ = Collect(src)
	_ = Reduce(func(b, a int) int { return a + b }, 0)(src)
	assert.Equal(t, int32(0), n.Load())

	assert.Equal(t, R.Left[int](errE), MonadReduce(src, func(b, a int) int { return a + b }, 0)())
	assert.Equal(t, int32(2), n.Load())
}
