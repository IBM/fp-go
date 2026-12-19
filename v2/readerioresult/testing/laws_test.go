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
	"errors"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	RIOR "github.com/IBM/fp-go/v2/readerioresult"
	"github.com/stretchr/testify/assert"
)

type env struct{ Name string }

func TestMonadLaws_Success(t *testing.T) {
	eqa := EQ.FromStrictEquals[bool]()
	eqb := EQ.FromStrictEquals[int]()
	eqc := EQ.FromStrictEquals[string]()

	ab := func(a bool) int {
		if a {
			return 1
		}
		return 0
	}

	laws := AssertLaws(t, eqa, eqb, eqc, ab, strconv.Itoa, env{Name: "sample"})

	assert.True(t, laws(true))
	assert.True(t, laws(false))
}

func TestEq_Success(t *testing.T) {
	err := errors.New("boom")
	e := env{Name: "x"}
	eq := Eq(EQ.FromStrictEquals[string](), e)
	name := func(e env) string { return e.Name }

	assert.True(t, eq.Equals(RIOR.Asks(name), RIOR.Of[env]("x")))
	assert.True(t, eq.Equals(RIOR.Left[env, string](err), RIOR.Left[env, string](err)))
}

func TestEq_Failure(t *testing.T) {
	err := errors.New("boom")
	e := env{Name: "x"}
	eq := Eq(EQ.FromStrictEquals[string](), e)
	name := func(e env) string { return e.Name }

	assert.False(t, eq.Equals(RIOR.Asks(name), RIOR.Of[env]("y")))
	assert.False(t, eq.Equals(RIOR.Left[env, string](err), RIOR.Of[env]("x")))
}
