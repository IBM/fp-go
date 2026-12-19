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

package integer

import (
	"strconv"
	"testing"

	"github.com/IBM/fp-go/v2/ord"
	"github.com/stretchr/testify/assert"
)

var lawData = []int{-10, -1, 0, 1, 2, 7, 100}

func TestOrdLaws_Success(t *testing.T) {
	t.Run("Ord is consistent with strict equality", func(t *testing.T) {
		ordEq := ord.ToEq(Ord)
		for _, a := range lawData {
			for _, b := range lawData {
				assert.Equal(t, a == b, Ord.Equals(a, b))
				assert.Equal(t, a == b, ordEq.Equals(a, b))
				assert.Equal(t, a == b, Ord.Compare(a, b) == 0)
			}
		}
	})

	t.Run("Ord is antisymmetric and matches the native order", func(t *testing.T) {
		for _, a := range lawData {
			for _, b := range lawData {
				assert.Equal(t, -Ord.Compare(b, a), Ord.Compare(a, b))
				assert.Equal(t, a < b, Ord.Compare(a, b) < 0)
			}
		}
	})

	t.Run("Ord is transitive", func(t *testing.T) {
		for _, a := range lawData {
			for _, b := range lawData {
				for _, c := range lawData {
					if Ord.Compare(a, b) <= 0 && Ord.Compare(b, c) <= 0 {
						assert.LessOrEqual(t, Ord.Compare(a, c), 0)
					}
				}
			}
		}
	})
}

func TestBetween_Success(t *testing.T) {
	t.Run("Between is the half open interval", func(t *testing.T) {
		for _, lo := range lawData {
			for _, hi := range lawData {
				for _, a := range lawData {
					assert.Equal(t, lo <= a && a < hi, Between(lo, hi)(a))
				}
			}
		}
	})
}

func TestToString_Success(t *testing.T) {
	t.Run("ToString round trips with Atoi", func(t *testing.T) {
		for _, a := range lawData {
			n, err := strconv.Atoi(ToString(a))
			assert.NoError(t, err)
			assert.Equal(t, a, n)
		}
	})
}
