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
	"time"

	"github.com/IBM/fp-go/v2/eq"
	ISO "github.com/IBM/fp-go/v2/optics/iso"
	"github.com/stretchr/testify/assert"
)

func TestAssertLaws_Success(t *testing.T) {
	t.Run("add iso", func(t *testing.T) {
		laws := AssertLaws(t, eq.FromStrictEquals[int](), eq.FromStrictEquals[int]())(ISO.Add(5))
		for i := range 5 {
			assert.True(t, laws(i, i*3))
		}
	})

	t.Run("duration iso", func(t *testing.T) {
		laws := AssertLaws(t, eq.FromStrictEquals[time.Duration](), eq.FromStrictEquals[int64]())(ISO.NanoDuration())
		assert.True(t, laws(1000, time.Second))
	})
}

func TestIsoGetReverseGet_Success(t *testing.T) {
	law := IsoGetReverseGet[bool](t, eq.FromStrictEquals[bool]())(ISO.Negate())
	assert.True(t, law(true))
	assert.True(t, law(false))
}

func TestIsoReverseGetGet_Success(t *testing.T) {
	law := IsoReverseGetGet[int, int](t, eq.FromStrictEquals[int]())(ISO.Sub(3))
	for i := range 5 {
		assert.True(t, law(i))
	}
}

func TestAssertComposeLaws_Success(t *testing.T) {
	laws := AssertComposeLaws[int, int, int, int](t, eq.FromStrictEquals[int](), eq.FromStrictEquals[int]())(
		ISO.Add(1),
		ISO.Sub(10),
		ISO.Add(100),
	)
	for i := range 5 {
		assert.True(t, laws(i, i*7))
	}
}
