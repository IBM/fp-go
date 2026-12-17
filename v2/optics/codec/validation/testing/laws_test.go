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

	EQ "github.com/IBM/fp-go/v2/eq"
	V "github.com/IBM/fp-go/v2/optics/codec/validation"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func TestMonadLaws(t *testing.T) {
	eqa := EQ.FromStrictEquals[bool]()
	eqb := EQ.FromStrictEquals[int]()
	eqc := EQ.FromStrictEquals[string]()

	ab := func(a bool) int {
		if a {
			return 1
		}
		return 0
	}
	bc := S.Format[int]("value %d")

	laws := AssertLaws(t, eqa, eqb, eqc, ab, bc)

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

func TestEq_EdgeCases(t *testing.T) {
	eq := Eq(EQ.FromStrictEquals[int]())
	errs := V.Errors{&V.ValidationError{Messsage: "a"}}
	same := V.Errors{&V.ValidationError{Messsage: "a"}}
	other := V.Errors{&V.ValidationError{Messsage: "b"}}

	assert.True(t, eq.Equals(V.Success(1), V.Success(1)))
	assert.False(t, eq.Equals(V.Success(1), V.Success(2)))
	assert.True(t, eq.Equals(V.Failures[int](errs), V.Failures[int](same)))
	assert.False(t, eq.Equals(V.Failures[int](errs), V.Failures[int](other)))
	assert.False(t, eq.Equals(V.Failures[int](errs), V.Success(1)))
}
