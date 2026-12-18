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

package readerioresult_test

// Law tests pinning the directly written constructors to the delegation they
// replaced, so that the two cannot drift apart.

import (
	"errors"
	"testing"

	"github.com/IBM/fp-go/v2/idiomatic/ioresult"
	RIOR "github.com/IBM/fp-go/v2/idiomatic/readerioresult"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/stretchr/testify/assert"
)

var errCtor = errors.New("ctor")

func TestCtorLaws(t *testing.T) {
	for _, r := range []string{"", "a"} {
		wa, we := reader.Of[string](ioresult.Right(42))(r)()
		ga, ge := RIOR.Right[string](42)(r)()
		assert.Equal(t, wa, ga)
		assert.Equal(t, we, ge)
		ga, ge = RIOR.Of[string](42)(r)()
		assert.Equal(t, wa, ga)
		assert.Equal(t, we, ge)
		wa, we = reader.Of[string](ioresult.Left[int](errCtor))(r)()
		ga, ge = RIOR.Left[string, int](errCtor)(r)()
		assert.Equal(t, wa, ga)
		assert.Equal(t, we, ge)
	}
}
