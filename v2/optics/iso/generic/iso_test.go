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
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/internal/common"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func TestAsTraversal_Success(t *testing.T) {
	type traversal func(func(int) O.Option[int]) func(string) O.Option[string]
	i := C.MakeIso(func(s string) int { n, _ := strconv.Atoi(s); return n }, strconv.Itoa)
	tr := AsTraversal[traversal](O.Map[int, string])(i)
	assert.Equal(t, O.Some("43"), tr(F.Flow2(N.Add(1), O.Some[int]))("42"))
	assert.Equal(t, O.None[string](), tr(F.Constant1[int](O.None[int]()))("42"))
}
