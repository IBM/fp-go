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

package iterresult

import (
	"fmt"
	"slices"
	"testing"

	"github.com/IBM/fp-go/v2/iterator/iter"
	IE "github.com/IBM/fp-go/v2/iterator/itereither"
	R "github.com/IBM/fp-go/v2/result"
	T "github.com/IBM/fp-go/v2/tuple"
	"github.com/stretchr/testify/assert"
)

// strs renders a SeqResult as a sorted slice of strings so that parallel
// variants can be compared independent of their emission order.
func strs[A any](s SeqResult[A]) []string {
	return slices.Sorted(iter.Map(func(r Result[A]) string { return fmt.Sprint(r) })(s))
}

// TestSequenceTuple_Success checks that the generated tuple helpers delegate to
// itereither specialised to error.
func TestSequenceTuple_Success(t *testing.T) {
	a := iter.From(R.Of(1), R.Of(2))
	b := Of("x")
	f := func(n int) SeqResult[int] { return Of(n * 2) }
	g := func(s string) SeqResult[string] { return Of(s + s) }

	assert.Equal(t, strs(IE.SequenceT1(a)), strs(SequenceT1(a)))
	assert.Equal(t, strs(IE.SequenceSeqT1(a)), strs(SequenceSeqT1(a)))
	assert.Equal(t, strs(IE.SequenceParT1(a)), strs(SequenceParT1(a)))
	assert.Equal(t, strs(IE.SequenceTuple1(T.MakeTuple1(a))), strs(SequenceTuple1(T.MakeTuple1(a))))
	assert.Equal(t, strs(IE.SequenceSeqTuple1(T.MakeTuple1(a))), strs(SequenceSeqTuple1(T.MakeTuple1(a))))
	assert.Equal(t, strs(IE.SequenceParTuple1(T.MakeTuple1(a))), strs(SequenceParTuple1(T.MakeTuple1(a))))
	assert.Equal(t, strs(IE.TraverseTuple1(f)(T.MakeTuple1(3))), strs(TraverseTuple1(f)(T.MakeTuple1(3))))
	assert.Equal(t, strs(IE.TraverseSeqTuple1(f)(T.MakeTuple1(3))), strs(TraverseSeqTuple1(f)(T.MakeTuple1(3))))
	assert.Equal(t, strs(IE.TraverseParTuple1(f)(T.MakeTuple1(3))), strs(TraverseParTuple1(f)(T.MakeTuple1(3))))

	assert.Equal(t, strs(IE.SequenceT2(a, b)), strs(SequenceT2(a, b)))
	assert.Equal(t, strs(IE.SequenceTuple2(T.MakeTuple2(a, b))), strs(SequenceTuple2(T.MakeTuple2(a, b))))
	assert.Equal(t, strs(IE.TraverseTuple2(f, g)(T.MakeTuple2(1, "y"))), strs(TraverseTuple2(f, g)(T.MakeTuple2(1, "y"))))

	assert.Equal(t, strs(IE.SequenceT3(a, b, a)), strs(SequenceT3(a, b, a)))
	assert.Equal(t, strs(IE.SequenceTuple3(T.MakeTuple3(a, b, a))), strs(SequenceTuple3(T.MakeTuple3(a, b, a))))
	assert.Equal(t, strs(IE.TraverseTuple3(f, g, f)(T.MakeTuple3(1, "y", 2))), strs(TraverseTuple3(f, g, f)(T.MakeTuple3(1, "y", 2))))
}

func TestSequenceT2_Success(t *testing.T) {
	got := strs(SequenceT2(iter.From(R.Of(1), R.Of(2)), iter.From(R.Of("a"), R.Of("b"))))
	assert.Len(t, got, 4)
}

func TestSequenceT2_Failure(t *testing.T) {
	got := slices.Collect(SequenceT2(Left[int](errE), Of("a")))
	assert.Equal(t, []Result[T.Tuple2[int, string]]{R.Left[T.Tuple2[int, string]](errE)}, got)
}
