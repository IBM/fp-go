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

package readerreaderioeither_test

// Law tests pinning the directly written constructors to the delegation they
// replaced, so that the two cannot drift apart.

import (
	"errors"
	"testing"

	RRIOE "github.com/IBM/fp-go/v2/readerreaderioeither"
	"github.com/stretchr/testify/assert"
)

var errCtor = errors.New("ctor")

func TestCtorLaws(t *testing.T) {
	_ = errCtor
	for _, r := range []string{"", "a"} {
		assert.Equal(t, RRIOE.Right[string, int, error](42)(r)(7)(), RRIOE.Of[string, int, error](42)(r)(7)())
	}
}
