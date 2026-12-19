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
	"strconv"
	"testing"

	ET "github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	"github.com/stretchr/testify/assert"
)

func TestMonadLaws(t *testing.T) {
	eqe := EQ.FromStrictEquals[string]()
	eqa := EQ.FromStrictEquals[bool]()
	eqb := EQ.FromStrictEquals[int]()
	eqc := EQ.FromStrictEquals[string]()

	ab := func(a bool) int {
		if a {
			return 1
		}
		return 0
	}

	for _, r := range []int{0, 42} {
		laws := AssertLaws(t, eqe, eqa, eqb, eqc, ab, strconv.Itoa, r)

		assert.True(t, laws(true))
		assert.True(t, laws(false))
	}
}

func TestEq(t *testing.T) {
	eq := Eq(EQ.FromStrictEquals[string](), EQ.FromStrictEquals[int](), 3)

	assert.True(t, eq.Equals(RIOE.Of[int, string](3), RIOE.Asks[string](func(r int) int { return r })))
	assert.False(t, eq.Equals(RIOE.Of[int, string](3), RIOE.Of[int, string](4)))
	assert.True(t, eq.Equals(RIOE.Left[int, int]("e"), RIOE.FromEither[int](ET.Left[int]("e"))))
	assert.False(t, eq.Equals(RIOE.Left[int, int]("e"), RIOE.Of[int, string](3)))
}
