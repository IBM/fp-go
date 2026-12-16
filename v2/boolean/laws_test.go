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

package boolean

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	"github.com/IBM/fp-go/v2/ord"
	"github.com/stretchr/testify/assert"
)

var allBools = []bool{false, true}

func TestMonoidLaws_Success(t *testing.T) {
	monoids := map[string]Monoid{
		"MonoidAny": MonoidAny,
		"MonoidAll": MonoidAll,
	}

	for name, m := range monoids {
		t.Run(name+" identity", func(t *testing.T) {
			assert.True(t, MT.AssertLaws(t, m)(allBools))
		})

		t.Run(name+" associativity", func(t *testing.T) {
			for _, a := range allBools {
				for _, b := range allBools {
					for _, c := range allBools {
						assert.Equal(t, m.Concat(m.Concat(a, b), c), m.Concat(a, m.Concat(b, c)))
					}
				}
			}
		})
	}

	t.Run("MonoidAny is disjunction and MonoidAll is conjunction", func(t *testing.T) {
		for _, a := range allBools {
			for _, b := range allBools {
				assert.Equal(t, a || b, MonoidAny.Concat(a, b))
				assert.Equal(t, a && b, MonoidAll.Concat(a, b))
			}
		}
		assert.False(t, MonoidAny.Empty())
		assert.True(t, MonoidAll.Empty())
	})

	t.Run("De Morgan relates MonoidAny and MonoidAll via Not", func(t *testing.T) {
		for _, a := range allBools {
			for _, b := range allBools {
				assert.Equal(t, Not(MonoidAll.Concat(a, b)), MonoidAny.Concat(Not(a), Not(b)))
				assert.Equal(t, Not(MonoidAny.Concat(a, b)), MonoidAll.Concat(Not(a), Not(b)))
			}
		}
		assert.Equal(t, Not(MonoidAll.Empty()), MonoidAny.Empty())
	})
}

func TestEqOrdLaws_Success(t *testing.T) {
	t.Run("Eq is reflexive, symmetric and strict", func(t *testing.T) {
		for _, a := range allBools {
			assert.True(t, Eq.Equals(a, a))
			for _, b := range allBools {
				assert.Equal(t, Eq.Equals(a, b), Eq.Equals(b, a))
				assert.Equal(t, a == b, Eq.Equals(a, b))
			}
		}
	})

	t.Run("Ord is consistent with Eq", func(t *testing.T) {
		ordEq := ord.ToEq(Ord)
		for _, a := range allBools {
			for _, b := range allBools {
				assert.Equal(t, Eq.Equals(a, b), Ord.Equals(a, b))
				assert.Equal(t, Eq.Equals(a, b), ordEq.Equals(a, b))
				assert.Equal(t, Eq.Equals(a, b), Ord.Compare(a, b) == 0)
			}
		}
	})

	t.Run("Ord is antisymmetric and orders false before true", func(t *testing.T) {
		for _, a := range allBools {
			assert.Equal(t, 0, Ord.Compare(a, a))
			for _, b := range allBools {
				assert.Equal(t, -Ord.Compare(b, a), Ord.Compare(a, b))
			}
		}
		assert.Equal(t, -1, Ord.Compare(false, true))
		assert.Equal(t, 1, Ord.Compare(true, false))
	})

	t.Run("Ord min and max agree with the monoids", func(t *testing.T) {
		for _, a := range allBools {
			for _, b := range allBools {
				assert.Equal(t, MonoidAll.Concat(a, b), ord.Min(Ord)(a, b))
				assert.Equal(t, MonoidAny.Concat(a, b), ord.Max(Ord)(a, b))
			}
		}
	})
}

func TestFoldNotLaws_Success(t *testing.T) {
	t.Run("Fold with constant branches is the identity", func(t *testing.T) {
		for _, b := range allBools {
			assert.Equal(t, b, Fold(F.Constant(false), F.Constant(true))(b))
			assert.Equal(t, Not(b), Fold(F.Constant(true), F.Constant(false))(b))
		}
	})

	t.Run("Not is an involution", func(t *testing.T) {
		for _, b := range allBools {
			assert.Equal(t, b, Not(Not(b)))
		}
	})
}
