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
	N "github.com/IBM/fp-go/v2/number"
	TT "github.com/IBM/fp-go/v2/optics/traversal/testing"
	RR "github.com/IBM/fp-go/v2/record"
	"github.com/stretchr/testify/assert"
)

type dict map[string]int

func TestFromRecord_Success(t *testing.T) {
	assert.Equal(t, dict{"a": 2, "b": 4}, FromRecord[dict]()(N.Mul(2))(dict{"a": 1, "b": 2}))
}

func TestFromRecord_Laws(t *testing.T) {
	eqs := EQ.ContraMap(func(d dict) map[string]int { return d })(RR.Eq[string](EQ.FromStrictEquals[int]()))
	laws := TT.AssertLaws[dict, int](t, eqs)(FromRecord[dict]())
	for _, s := range []dict{nil, {}, {"a": 1, "b": 2}} {
		assert.True(t, laws(s, N.Mul(2), N.Add(1)))
	}
}
