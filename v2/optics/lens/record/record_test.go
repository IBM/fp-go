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

package record

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	O "github.com/IBM/fp-go/v2/option"
	RR "github.com/IBM/fp-go/v2/record"
	"github.com/stretchr/testify/assert"
)

type (
	S = map[string]int
)

func TestAtKey(t *testing.T) {
	sa := F.Pipe1(
		L.LensId[S](),
		AtKey[S, int]("a"),
	)

	assert.Equal(t, O.Some(1), sa.Get(S{"a": 1}))
	assert.Equal(t, S{"a": 2, "b": 2}, sa.Set(O.Some(2))(S{"a": 1, "b": 2}))
	assert.Equal(t, S{"a": 1, "b": 2}, sa.Set(O.Some(1))(S{"b": 2}))
	assert.Equal(t, S{"b": 2}, sa.Set(O.None[int]())(S{"a": 1, "b": 2}))
}

func TestAtRecord(t *testing.T) {
	at := AtRecord[int]("a")

	assert.Equal(t, O.Some(1), at.Get(S{"a": 1}))
	assert.Equal(t, O.None[int](), at.Get(S{}))
	assert.Equal(t, S{"a": 2}, at.Set(O.Some(2))(S{}))
	assert.Equal(t, S{}, at.Set(O.None[int]())(S{"a": 1}))
}

func TestAtRecord_Laws(t *testing.T) {
	eqs := RR.Eq[string](EQ.FromStrictEquals[int]())
	laws := LT.AssertLaws(t, O.Eq(EQ.FromStrictEquals[int]()), eqs)(AtRecord[int]("a"))
	setSet := LT.LensSetSet[S, O.Option[int]](t, eqs)(AtRecord[int]("a"))
	for _, s := range []S{{}, {"a": 1}, {"b": 2}, {"a": 1, "b": 2}} {
		for _, a := range []O.Option[int]{O.Some(5), O.None[int]()} {
			assert.True(t, laws(s, a))
			assert.True(t, setSet(s, a, O.Some(7)))
		}
	}
}
