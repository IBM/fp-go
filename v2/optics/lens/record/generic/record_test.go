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

	"github.com/IBM/fp-go/v2/eq"
	L "github.com/IBM/fp-go/v2/internal/common"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	O "github.com/IBM/fp-go/v2/option"
	R "github.com/IBM/fp-go/v2/record"
	"github.com/stretchr/testify/assert"
)

type rec map[string]int

func TestAtRecord_Success(t *testing.T) {
	at := AtRecord[rec]("a")

	assert.Equal(t, O.Some(1), at.Get(rec{"a": 1}))
	assert.Equal(t, O.None[int](), at.Get(rec{"b": 1}))
	orig := rec{"a": 1, "b": 2}
	assert.Equal(t, rec{"a": 5, "b": 2}, at.Set(O.Some(5))(orig))
	assert.Equal(t, rec{"b": 2}, at.Set(O.None[int]())(orig))
	assert.Equal(t, rec{"a": 1, "b": 2}, orig)
	assert.Equal(t, "At[a]", at.String())
}

func TestAtRecord_Laws(t *testing.T) {
	intEq := eq.FromStrictEquals[int]()
	recEq := eq.FromEquals(func(l, r rec) bool { return R.Eq[string](intEq).Equals(l, r) })
	laws := LT.AssertLaws(t, O.Eq(intEq), recEq)(AtRecord[rec]("a"))
	for i := range 3 {
		assert.True(t, laws(rec{"a": 1, "b": 2}, O.Of(i)))
		assert.True(t, laws(rec{"b": 2}, O.Of(i)))
	}
	assert.True(t, laws(rec{"a": 1}, O.None[int]()))
}

func TestAtKey_Success(t *testing.T) {
	at := AtKey[rec, rec, int]("a")(L.LensId[rec]())
	assert.Equal(t, O.Some(1), at.Get(rec{"a": 1}))
	assert.Equal(t, rec{"a": 3}, at.Set(O.Some(3))(rec{}))
}
