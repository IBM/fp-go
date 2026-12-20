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

package ioresult

import (
	"testing"

	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

func TestDirectOperators_Laziness(t *testing.T) {
	var log []string
	src := counted(&log, "src", 1, nil)
	ops := []IOResult[int]{
		MonadMap(src, N.Add(1)),
		MonadChain(src, Of[int]),
		MonadChainFirst(src, Of[int]),
		MonadAlt(src, func() IOResult[int] { return Of(2) }),
		MonadChainLeft(src, Left[int]),
		MonadApPar(Of(N.Add(1)), src),
		MonadApSeq(Of(N.Add(1)), src),
		MonadMapLeft(src, func(e error) error { return e }),
	}
	assert.Empty(t, log, "nothing runs at construction time")
	for _, op := range ops {
		_, err := op()
		assert.NoError(t, err)
	}
	assert.Len(t, log, len(ops), "each operator runs the source exactly once")
}

func TestDirectOperators_ShortCircuit(t *testing.T) {
	var log []string
	src := counted(&log, "src", 1, errChar)
	f := func(int) IOResult[int] { return counted(&log, "f", 2, nil) }

	_, err := MonadChain(src, f)()
	assert.Equal(t, errChar, err)
	_, err = MonadChainFirst(src, f)()
	assert.Equal(t, errChar, err)
	_, err = MonadApSeq(Left[func(int) int](errChar2), counted(&log, "fa", 1, nil))()
	assert.Equal(t, errChar2, err)
	assert.Equal(t, []string{"src", "src"}, log, "Left skips later steps")

	v, err := MonadAlt(src, func() IOResult[int] { return Of(3) })()
	assert.NoError(t, err)
	assert.Equal(t, 3, v)

	assert.Equal(t, 4, GetOrElse(func(error) IO[int] { return func() int { return 4 } })(src)())
}
