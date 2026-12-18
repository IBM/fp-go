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

package iter

import (
	"slices"
	"strconv"
	"testing"

	"github.com/IBM/fp-go/v2/internal/common"
	"github.com/stretchr/testify/assert"
)

type aliasState struct {
	X int
}

var aliasXLens = common.MakeLens(
	func(s aliasState) int { return s.X },
	func(s aliasState, x int) aliasState { s.X = x; return s },
)

func TestAliases_Lens(t *testing.T) {
	start := From(aliasState{X: 1})

	t.Run("BindToP", func(t *testing.T) {
		p := Prism[aliasState, int]{ReverseGet: func(x int) aliasState { return aliasState{X: x} }}
		assert.Equal(t, []aliasState{{X: 3}}, slices.Collect(BindToP(p)(From(3))))
	})

	t.Run("ApSL", func(t *testing.T) {
		assert.Equal(t, []aliasState{{X: 5}, {X: 6}}, slices.Collect(ApSL(aliasXLens, From(5, 6))(start)))
	})

	t.Run("BindL", func(t *testing.T) {
		f := func(x int) Seq[int] { return From(x, x+10) }
		assert.Equal(t, []aliasState{{X: 1}, {X: 11}}, slices.Collect(BindL(aliasXLens, f)(start)))
	})

	t.Run("LetL", func(t *testing.T) {
		assert.Equal(t, []aliasState{{X: 2}}, slices.Collect(LetL(aliasXLens, func(x int) int { return x + 1 })(start)))
	})

	t.Run("LetToL", func(t *testing.T) {
		assert.Equal(t, []aliasState{{X: 9}}, slices.Collect(LetToL(aliasXLens, 9)(start)))
	})
}

func TestAliases_Concat(t *testing.T) {
	seqs := []Seq[int]{From(1, 2), From(3)}

	t.Run("ConcatSeq", func(t *testing.T) {
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(ConcatSeq(seqs)))
	})

	t.Run("ConcatPar", func(t *testing.T) {
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(ConcatPar(seqs)))
	})

	t.Run("MonoidSeq", func(t *testing.T) {
		m := MonoidSeq[int]()
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(m.Concat(seqs[0], seqs[1])))
	})

	t.Run("MonoidPar", func(t *testing.T) {
		m := MonoidPar[int]()
		assert.Equal(t, []int{1, 2, 3}, slices.Collect(m.Concat(seqs[0], seqs[1])))
	})
}

func TestAliases_FlatMap(t *testing.T) {
	f := func(x int) Seq[string] { return From(strconv.Itoa(x), strconv.Itoa(x*10)) }

	t.Run("FlatMapSeq", func(t *testing.T) {
		assert.Equal(t, []string{"1", "10", "2", "20"}, slices.Collect(FlatMapSeq(f)(From(1, 2))))
	})

	t.Run("FlatMapPar", func(t *testing.T) {
		assert.Equal(t, []string{"1", "10", "2", "20"}, slices.Collect(FlatMapPar(f)(From(1, 2))))
	})

	t.Run("MonadMergeMap", func(t *testing.T) {
		assert.ElementsMatch(t, []string{"1", "10", "2", "20"}, slices.Collect(MonadMergeMap(From(1, 2), f)))
	})
}
