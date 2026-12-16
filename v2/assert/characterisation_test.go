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

package assert

import (
	"context"
	"errors"
	"slices"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/optics/prism"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

// runOn evaluates a Reader against a throw-away testing.T so that failures
// do not fail the surrounding test.
func runOn(r Reader) bool {
	return r(&testing.T{})
}

func TestSingleValueAssertions_Success(t *testing.T) {
	cases := map[string]Reader{
		"ArrayNotEmpty":  ArrayNotEmpty([]int{1}),
		"ArrayEmpty":     ArrayEmpty([]int{}),
		"RecordNotEmpty": RecordNotEmpty(map[string]int{"a": 1}),
		"RecordEmpty":    RecordEmpty(map[string]int{}),
		"StringNotEmpty": StringNotEmpty("x"),
		"NoError":        NoError(nil),
		"Error":          Error(errors.New("e")),
		"Success":        Success(result.Of(1)),
		"Failure":        Failure(result.Left[int](errors.New("e"))),
		"ArrayLength":    ArrayLength[int](2)([]int{1, 2}),
		"RecordLength":   RecordLength[string, int](1)(map[string]int{"a": 1}),
		"StringLength":   StringLength[string, int](3)("abc"),
		"ArrayContains":  ArrayContains(2)([]int{1, 2}),
		"ContainsKey":    ContainsKey[int]("a")(map[string]int{"a": 1}),
		"NotContainsKey": NotContainsKey[int]("b")(map[string]int{"a": 1}),
		"Equal":          Equal(1)(1),
		"NotEqual":       NotEqual(1)(2),
	}
	for name, r := range cases {
		assert.True(t, runOn(r), name)
	}
}

func TestSingleValueAssertions_Failure(t *testing.T) {
	cases := map[string]Reader{
		"ArrayNotEmpty":  ArrayNotEmpty([]int{}),
		"ArrayEmpty":     ArrayEmpty([]int{1}),
		"RecordNotEmpty": RecordNotEmpty(map[string]int{}),
		"RecordEmpty":    RecordEmpty(map[string]int{"a": 1}),
		"StringNotEmpty": StringNotEmpty(""),
		"NoError":        NoError(errors.New("e")),
		"Error":          Error(nil),
		"Success":        Success(result.Left[int](errors.New("e"))),
		"Failure":        Failure(result.Of(1)),
		"ArrayLength":    ArrayLength[int](3)([]int{1, 2}),
		"RecordLength":   RecordLength[string, int](2)(map[string]int{"a": 1}),
		"StringLength":   StringLength[string, int](2)("abc"),
		"ArrayContains":  ArrayContains(3)([]int{1, 2}),
		"ContainsKey":    ContainsKey[int]("b")(map[string]int{"a": 1}),
		"NotContainsKey": NotContainsKey[int]("a")(map[string]int{"a": 1}),
		"Equal":          Equal(1)(2),
		"NotEqual":       NotEqual(1)(1),
		"That":           That(func(n int) bool { return n > 10 })(1),
	}
	for name, r := range cases {
		assert.False(t, runOn(r), name)
	}
}

func TestThat_EdgeCases(t *testing.T) {
	t.Run("predicate is not evaluated before the reader runs", func(t *testing.T) {
		calls := 0
		r := That(func(n int) bool { calls++; return n > 0 })(1)
		assert.Equal(t, 0, calls)
		assert.True(t, r(t))
		assert.Equal(t, 1, calls)
		assert.True(t, r(t))
		assert.Equal(t, 2, calls)
	})
}

func TestFromOptional_EdgeCases(t *testing.T) {
	t.Run("getter is not evaluated before the reader runs", func(t *testing.T) {
		calls := 0
		opt := Optional[int, int]{
			GetOption: func(n int) option.Option[int] {
				calls++
				return option.FromPredicate(func(n int) bool { return n > 0 })(n)
			},
		}
		r := FromOptional(opt)(1)
		assert.Equal(t, 0, calls)
		assert.True(t, r(t))
		assert.Equal(t, 1, calls)
		assert.False(t, runOn(FromOptional(opt)(-1)))
		assert.Equal(t, 2, calls)
	})
}

func TestFromPrism_EdgeCases(t *testing.T) {
	t.Run("getter is not evaluated before the reader runs", func(t *testing.T) {
		calls := 0
		p := prism.MakePrism(
			func(n int) option.Option[int] {
				calls++
				return option.FromPredicate(func(n int) bool { return n > 0 })(n)
			},
			F.Identity[int],
		)
		r := FromPrism(p)(1)
		assert.Equal(t, 0, calls)
		assert.True(t, r(t))
		assert.Equal(t, 1, calls)
		assert.False(t, runOn(FromPrism(p)(-1)))
	})
}

func TestLocalL_Success(t *testing.T) {
	type person struct{ name string }
	nameLens := common.MakeLens(
		func(p person) string { return p.name },
		func(p person, n string) person { p.name = n; return p },
	)
	check := LocalL(nameLens)(Equal("alice"))
	assert.True(t, check(person{name: "alice"})(t))
	assert.False(t, runOn(check(person{name: "bob"})))
}

func TestTraverseArray_EdgeCases(t *testing.T) {
	t.Run("f is called lazily, once per element and in order", func(t *testing.T) {
		var seen []int
		r := TraverseArray(func(n int) Pair[string, Reader] {
			seen = append(seen, n)
			return pair.MakePair("case", Equal(n)(n))
		})([]int{1, 2, 3})
		assert.Empty(t, seen)
		assert.True(t, r(t))
		assert.Equal(t, []int{1, 2, 3}, seen)
	})

	t.Run("subtests run in order under the given names", func(t *testing.T) {
		var ran []string
		r := TraverseArray(func(s string) Pair[string, Reader] {
			return pair.MakePair(s, Reader(func(t *testing.T) bool {
				ran = append(ran, t.Name())
				return true
			}))
		})([]string{"x", "y"})
		assert.True(t, r(t))
		assert.Equal(t, []string{t.Name() + "/x", t.Name() + "/y"}, ran)
	})
}

func TestTraverseRecord_EdgeCases(t *testing.T) {
	t.Run("f is not called before the reader runs and runs once per entry", func(t *testing.T) {
		var seen []int
		r := TraverseRecord(func(n int) Reader {
			seen = append(seen, n)
			return Equal(n)(n)
		})(map[string]int{"a": 1, "b": 2})
		assert.Empty(t, seen)
		assert.True(t, r(t))
		slices.Sort(seen)
		assert.Equal(t, []int{1, 2}, seen)
	})

	t.Run("subtests are named after the keys", func(t *testing.T) {
		var names []string
		r := SequenceRecord(map[string]Reader{
			"first": func(t *testing.T) bool { names = append(names, t.Name()); return true },
		})
		assert.True(t, r(t))
		assert.Equal(t, []string{t.Name() + "/first"}, names)
	})
}

func TestSequenceSeq2_EdgeCases(t *testing.T) {
	t.Run("empty sequence passes", func(t *testing.T) {
		assert.True(t, SequenceSeq2[int](func(func(string, Reader) bool) {})(t))
	})
}

func TestFromReaderIO_EdgeCases(t *testing.T) {
	t.Run("reader io is run only when the reader runs and receives the test context", func(t *testing.T) {
		calls := 0
		var got context.Context
		r := FromReaderIO(func(ctx context.Context) IO[Reader] {
			calls++
			got = ctx
			return io.Of(reader.Of[*testing.T](true))
		})
		assert.Equal(t, 0, calls)
		assert.True(t, r(t))
		assert.Equal(t, 1, calls)
		assert.Equal(t, t.Context(), got)
	})
}

func TestFromReaderIOResult_EdgeCases(t *testing.T) {
	t.Run("reader io result is run only when the reader runs", func(t *testing.T) {
		calls := 0
		r := FromReaderIOResult(func(ctx context.Context) func() Result[Reader] {
			calls++
			return func() Result[Reader] { return result.Of(reader.Of[*testing.T](true)) }
		})
		assert.Equal(t, 0, calls)
		assert.True(t, r(t))
		assert.Equal(t, 1, calls)
	})

	t.Run("error maps to failing NoError", func(t *testing.T) {
		r := FromReaderIOResult(func(ctx context.Context) func() Result[Reader] {
			return func() Result[Reader] { return result.Left[Reader](errors.New("boom")) }
		})
		assert.False(t, runOn(r))
	})
}

// TestApplicativeMonoid_Laws checks the monoid laws for ApplicativeMonoid by
// evaluating all combinations of passing and failing readers.
func TestApplicativeMonoid_Laws(t *testing.T) {
	m := ApplicativeMonoid()
	values := []Reader{reader.Of[*testing.T](true), reader.Of[*testing.T](false), m.Empty()}
	for _, a := range values {
		assert.Equal(t, runOn(a), runOn(m.Concat(a, m.Empty())), "right identity")
		assert.Equal(t, runOn(a), runOn(m.Concat(m.Empty(), a)), "left identity")
		for _, b := range values {
			assert.Equal(t, runOn(a) && runOn(b), runOn(m.Concat(a, b)), "concat is conjunction")
			for _, c := range values {
				assert.Equal(t,
					runOn(m.Concat(m.Concat(a, b), c)),
					runOn(m.Concat(a, m.Concat(b, c))),
					"associativity")
			}
		}
	}
	assert.Equal(t, runOn(AllOf(values)), runOn(m.Concat(values[0], m.Concat(values[1], values[2]))), "AllOf == fold")
}
