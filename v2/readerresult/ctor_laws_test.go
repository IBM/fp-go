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

package readerresult_test

// Law tests pinning the directly written constructors to the delegation they
// replaced, so that the two cannot drift apart.

import (
	"errors"
	"testing"

	"github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/readerresult"
	"github.com/stretchr/testify/assert"
)

var errCtor = errors.New("ctor")

func TestCtorLaws(t *testing.T) {
	for _, r := range []string{"", "a"} {
		assert.Equal(t, readereither.Left[string, int](errCtor)(r), readerresult.Left[string, int](errCtor)(r))
		assert.Equal(t, readereither.Right[string, error](42)(r), readerresult.Right[string](42)(r))
		assert.Equal(t, readereither.Of[string, error](42)(r), readerresult.Of[string](42)(r))
	}
}
