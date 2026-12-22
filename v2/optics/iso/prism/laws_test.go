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

package prism

import (
	"strconv"
	"testing"

	"github.com/IBM/fp-go/v2/eq"
	I "github.com/IBM/fp-go/v2/optics/iso"
	P "github.com/IBM/fp-go/v2/optics/prism"
	PT "github.com/IBM/fp-go/v2/optics/prism/testing"
	"github.com/stretchr/testify/assert"
)

func TestComposeLaws_Success(t *testing.T) {
	p := Compose[[]byte](P.ParseInt())(I.UTF8String())
	laws := PT.AssertLaws(t, eq.FromStrictEquals[int](), eq.FromEquals(func(x, y []byte) bool { return string(x) == string(y) }))(p)
	for i := range 5 {
		assert.True(t, laws([]byte(strconv.Itoa(i*11)), i-2))
	}
	assert.True(t, laws([]byte("abc"), 1))
}

func TestComposeName_Success(t *testing.T) {
	assert.Equal(t, "IsoComposePrism[Iso -> PrismParseInt]", Compose[[]byte](P.ParseInt())(I.UTF8String()).String())
}
