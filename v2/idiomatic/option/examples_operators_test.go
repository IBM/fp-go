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

package option

import (
	"fmt"
	"strconv"

	A "github.com/IBM/fp-go/v2/array"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	S "github.com/IBM/fp-go/v2/string"
)

// ExampleMap demonstrates transforming the value of an Option.
func ExampleMap() {
	fmt.Println(Map(strconv.Itoa)(Some(42)))
	fmt.Println(Map(strconv.Itoa)(None[int]()))
	// Output:
	// 42 true
	//  false
}

// ExampleChain demonstrates sequencing Option-returning functions with Flow2.
func ExampleChain() {
	result, ok := Flow2(
		Chain(FromPredicate(N.MoreThan(0))),
		Map(N.Mul(2)),
	)(Some(21))
	fmt.Println(result, ok)
	// Output: 42 true
}

// ExampleBind demonstrates do-notation by applying a Flow to the tuple returned by Do.
func ExampleBind() {
	type State struct {
		X int
		Y int
	}
	setX := func(x int) func(State) State { return func(s State) State { s.X = x; return s } }
	setY := func(y int) func(State) State { return func(s State) State { s.Y = y; return s } }

	result, ok := Flow3(
		Bind(setX, func(State) (int, bool) { return Some(10) }),
		Bind(setY, func(s State) (int, bool) { return Some(s.X * 2) }),
		Map(func(s State) int { return s.X + s.Y }),
	)(Do(State{}))
	fmt.Println(result, ok)
	// Output: 30 true
}

// ExampleAp demonstrates applying an Option-wrapped function to an Option value.
func ExampleAp() {
	fmt.Println(Ap[int](Some(5))(Some(N.Mul(2))))
	fmt.Println(Ap[int](None[int]())(Some(N.Mul(2))))
	// Output:
	// 10 true
	// 0 false
}

// ExampleFilter demonstrates keeping only values satisfying a predicate.
func ExampleFilter() {
	fmt.Println(IsSome(Filter(N.MoreThan(0))(Some(5))))
	fmt.Println(IsSome(Filter(N.MoreThan(0))(Some(-5))))
	// Output:
	// true
	// false
}

// ExampleAlt demonstrates providing an alternative for None.
func ExampleAlt() {
	withDefault := Alt(func() (int, bool) { return Some(0) })
	fmt.Println(withDefault(Some(5)))
	fmt.Println(withDefault(None[int]()))
	// Output:
	// 5 true
	// 0 true
}

// ExampleGetOrElse demonstrates extracting a value with a default.
func ExampleGetOrElse() {
	fmt.Println(GetOrElse(lazy.Of(0))(Some(42)))
	fmt.Println(GetOrElse(lazy.Of(0))(None[int]()))
	// Output:
	// 42
	// 0
}

// ExampleChainFirst demonstrates a side computation whose result is discarded.
func ExampleChainFirst() {
	fmt.Println(ChainFirst(FromPredicate(S.IsNonEmpty))(Some("hello")))
	// Output: hello true
}

// ExampleTraverseArray demonstrates validating all elements of an array.
func ExampleTraverseArray() {
	validate := Flow2(Chain(FromPredicate(N.MoreThan(0))), Map(N.Mul(2)))
	double := func(a int) (int, bool) { return validate(Some(a)) }
	fmt.Println(TraverseArray(double)(A.From(1, 2, 3)))
	fmt.Println(IsSome(TraverseArray(double)(A.From(1, -1, 3))))
	// Output:
	// [2 4 6] true
	// false
}
