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

	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type dict map[string]int

func TestFromRecord_Success(t *testing.T) {
	tr := FromRecord[dict, dict](O.Of[dict], O.Map[dict, func(int) dict], O.Ap[dict, int])
	assert.Equal(t, O.Of(dict{"a": 2, "b": 4}), tr(F.Flow2(N.Mul(2), O.Of[int]))(dict{"a": 1, "b": 2}))
	assert.Equal(t, O.Of(dict{}), tr(F.Flow2(N.Mul(2), O.Of[int]))(dict{}))
}

func TestFromRecord_Failure(t *testing.T) {
	tr := FromRecord[dict, dict](O.Of[dict], O.Map[dict, func(int) dict], O.Ap[dict, int])
	assert.Equal(t, O.None[dict](), tr(O.FromPredicate(N.MoreThan(0)))(dict{"a": 1, "b": -2}))
}
