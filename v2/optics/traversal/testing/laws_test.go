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
	"testing"

	AR "github.com/IBM/fp-go/v2/array"
	EQ "github.com/IBM/fp-go/v2/eq"
	N "github.com/IBM/fp-go/v2/number"
	AC "github.com/IBM/fp-go/v2/optics/traversal/array/const"
	AI "github.com/IBM/fp-go/v2/optics/traversal/array/identity"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func TestAssertLaws_Success(t *testing.T) {
	laws := AssertLaws[[]int, int](t, AR.Eq(EQ.FromStrictEquals[int]()))(AI.FromArray[int]())
	for _, as := range [][]int{nil, {}, {1}, {1, 2, 3}} {
		assert.True(t, laws(as, N.Mul(2), N.Add(3)))
	}
}

func TestTraversalGetAllModify_Success(t *testing.T) {
	law := TraversalGetAllModify[[]int](t, EQ.FromStrictEquals[int]())(AI.FromArray[int](), AC.FromArray[int](AR.Monoid[int]()))
	for _, as := range [][]int{nil, {}, {1}, {1, 2, 3}} {
		assert.True(t, law(as, N.Mul(2)))
	}
}

func TestTraversalFoldMapGetAll_Success(t *testing.T) {
	sum := TraversalFoldMapGetAll[[]int, int](t, EQ.FromStrictEquals[int](), N.MonoidSum[int]())(AC.FromArray[int](N.MonoidSum[int]()), AC.FromArray[int](AR.Monoid[int]()))
	str := TraversalFoldMapGetAll[[]int, int](t, EQ.FromStrictEquals[string](), S.Monoid)(AC.FromArray[int](S.Monoid), AC.FromArray[int](AR.Monoid[int]()))
	for _, as := range [][]int{nil, {}, {1}, {1, 2, 3}} {
		assert.True(t, sum(as, N.Mul(10)))
		assert.True(t, str(as, S.Format[int]("<%d>")))
	}
}

func TestTraversalIdentity_EdgeCases(t *testing.T) {
	assert.True(t, TraversalIdentity[[]int, int](t, AR.Eq(EQ.FromStrictEquals[int]()))(AI.FromArray[int]())(nil))
}
