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

package monad_test

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/monad"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func TestConversions_Success(t *testing.T) {
	m := O.Monad[int, string]()

	assert.Equal(t, O.Some("1"), monad.ToFunctor(m).Map(strconv.Itoa)(O.Some(1)))
	assert.Equal(t, O.Some("1"), monad.ToApply(m).Ap(O.Some(1))(O.Some(strconv.Itoa)))
	assert.Equal(t, O.Some(1), monad.ToPointed(m).Of(1))
	assert.Equal(t, O.Some(1), monad.ToApplicative(m).Of(1))
	assert.Equal(t, O.Some("1"), monad.ToChainable(m).Chain(F.Flow2(strconv.Itoa, O.Of[string]))(O.Some(1)))
}
