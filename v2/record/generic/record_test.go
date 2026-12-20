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
	"testing"

	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/pair"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

type rec = map[string]int

func TestUnionFirstLast_Success(t *testing.T) {
	l, r := rec{"a": 1, "b": 2}, rec{"b": 3, "c": 4}
	assert.Equal(t, rec{"a": 1, "b": 3, "c": 4}, UnionLast(r)(l))
	assert.Equal(t, rec{"a": 1, "b": 2, "c": 4}, UnionFirst(r)(l))
	assert.Equal(t, UnionLastSemigroup[rec]().Concat(l, r), UnionLast(r)(l))
	assert.Equal(t, UnionFirstSemigroup[rec]().Concat(l, r), UnionFirst(r)(l))
}

func TestUnionFirstLast_EdgeCases(t *testing.T) {
	var nilMap rec
	empty := rec{}
	assert.Nil(t, UnionLast(nilMap)(empty))
	assert.NotNil(t, UnionLast(empty)(nilMap))
	assert.NotNil(t, UnionFirst(nilMap)(empty))
	assert.Nil(t, UnionFirst(empty)(nilMap))
}

func TestIntersectionSemigroups_Success(t *testing.T) {
	l, r := rec{"a": 1, "b": 2}, rec{"b": 3, "c": 4}
	assert.Equal(t, rec{"b": 5}, IntersectionSemigroup[rec](N.SemigroupSum[int]()).Concat(l, r))
	assert.Equal(t, rec{"b": 3}, IntersectionLastSemigroup[rec]().Concat(l, r))
	assert.Equal(t, rec{"b": 2}, IntersectionFirstSemigroup[rec]().Concat(l, r))
	assert.Nil(t, IntersectionLastSemigroup[rec]().Concat(l, nil))
	assert.Nil(t, IntersectionLastSemigroup[rec]().Concat(rec{}, r))
	assert.Equal(t, rec{}, IntersectionLastSemigroup[rec]().Concat(rec{"a": 1}, rec{"b": 1}))
}

func TestToEntriesOrd_Success(t *testing.T) {
	toEntries := ToEntriesOrd[rec, []pair.Pair[string, int]](S.Ord)
	assert.Equal(t, []pair.Pair[string, int]{pair.MakePair("a", 1), pair.MakePair("b", 2), pair.MakePair("c", 3)},
		toEntries(rec{"c": 3, "a": 1, "b": 2}))
	assert.Nil(t, toEntries(nil))
	assert.Nil(t, toEntries(rec{}))
}
