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

	EQ "github.com/IBM/fp-go/v2/eq"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	O "github.com/IBM/fp-go/v2/option"
	RR "github.com/IBM/fp-go/v2/record"
	"github.com/stretchr/testify/assert"
)

type dict map[string]int

func TestAtKey_Success(t *testing.T) {
	m := dict{"a": 1}
	assert.Equal(t, O.Of(1), AtKey[dict]("a").GetOption(m))
	assert.Equal(t, dict{"a": 2}, AtKey[dict]("a").Set(2)(m))
	assert.Equal(t, dict{"a": 1}, m)
}

func TestAtKey_EdgeCases(t *testing.T) {
	m := dict{"a": 1}
	assert.Equal(t, O.None[int](), AtKey[dict]("b").GetOption(m))
	assert.Equal(t, dict{"a": 1, "b": 2}, AtKey[dict]("b").Set(2)(m))
	assert.Equal(t, dict{"a": 1}, m)
}

func TestAtKey_Laws(t *testing.T) {
	eqa := EQ.FromStrictEquals[int]()
	eqs := EQ.ContraMap(func(d dict) map[string]int { return d })(RR.Eq[string](eqa))
	laws := OT.AssertLaws(t, eqa, eqs)(AtKey[dict]("a"))
	for _, m := range []dict{nil, {}, {"a": 1}, {"b": 1}} {
		assert.True(t, laws(m, 10, 20))
	}
}
