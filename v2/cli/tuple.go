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

package cli

import (
	"fmt"
	"os"

	F "github.com/IBM/fp-go/v2/function"
	C "github.com/urfave/cli/v3"
)

func generatePush(f *os.File, i int) {
	tuple1, tuple2 := tupleOf("", "T", i), tupleOf("", "T", i+1)
	fmt.Fprintf(f, "\n// Push%d creates a [Tuple%d] from a [Tuple%d] by appending a constant value\n", i, i+1, i)
	fmt.Fprintf(f, "func Push%d[%s any](value T%d) func(%s) %s {\n", i, seq("T%d", ", ", 1, i+1), i+1, tuple1, tuple2)
	fmt.Fprintf(f, "  return func(t %s) %s {\n", tuple1, tuple2)
	fmt.Fprintf(f, "    return MakeTuple%d(%s, value)\n  }\n}\n", i+1, seq("t.F%d", ", ", 1, i))
}

func generateReplicate(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Replicate%[1]d creates a [Tuple%[1]d] with all fields set to the input value `t`\n", i)
	fmt.Fprintf(f, "func Replicate%[1]d[T any](t T) Tuple%[1]d[%[2]s] {\n", i, seqBy(", ", 1, i, F.Constant1[int]("T")))
	fmt.Fprintf(f, "  return MakeTuple%d(%s)\n}\n", i, seqBy(", ", 1, i, F.Constant1[int]("t")))
}

func generateMap(f *os.File, i int) {
	tupleT, tupleR := tupleOf("", "T", i), tupleOf("", "R", i)
	fmt.Fprintf(f, "\n// Map%[1]d maps each value of a [Tuple%[1]d] via a mapping function\n", i)
	fmt.Fprintf(f, "func Map%d[%s%s any](%s) func(%s) %s {\n", i, seq("F%[1]d ~func(T%[1]d) R%[1]d", ", ", 1, i), seq(", T%[1]d, R%[1]d", "", 1, i), seq("f%[1]d F%[1]d", ", ", 1, i), tupleT, tupleR)
	fmt.Fprintf(f, " return func(t %s) %s {\n", tupleT, tupleR)
	fmt.Fprintf(f, "    return MakeTuple%d(\n%s    )\n }\n}\n", i, seq("      f%[1]d(t.F%[1]d),\n", "", 1, i))
}

func generateMonoid(f *os.File, i int) {
	tuple := tupleOf("", "T", i)
	fmt.Fprintf(f, "\n// Monoid%[1]d creates a [Monoid] for a [Tuple%[1]d] based on %[1]d monoids for the contained types\n", i)
	fmt.Fprintf(f, "func Monoid%d[%s any](%s) M.Monoid[%s] {\n", i, seq("T%d", ", ", 1, i), seq("m%[1]d M.Monoid[T%[1]d]", ", ", 1, i), tuple)
	fmt.Fprintf(f, "  return M.MakeMonoid(func(l, r %[1]s) %[1]s{\n", tuple)
	fmt.Fprintf(f, "    return MakeTuple%d(%s)\n", i, seq("m%[1]d.Concat(l.F%[1]d, r.F%[1]d)", ", ", 1, i))
	fmt.Fprintf(f, "  }, MakeTuple%d(%s))\n}\n", i, seq("m%d.Empty()", ", ", 1, i))
}

func generateOrd(f *os.File, i int) {
	tuple := tupleOf("", "T", i)
	fmt.Fprintf(f, "\n// Ord%[1]d creates n [Ord] for a [Tuple%[1]d] based on %[1]d [Ord]s for the contained types\n", i)
	fmt.Fprintf(f, "func Ord%d[%s any](%s) O.Ord[%s] {\n", i, seq("T%d", ", ", 1, i), seq("o%[1]d O.Ord[T%[1]d]", ", ", 1, i), tuple)
	fmt.Fprintf(f, "  return O.MakeOrd(func(l, r %s) int {\n", tuple)
	fmt.Fprint(f, seq("    if c:= o%[1]d.Compare(l.F%[1]d, r.F%[1]d); c != 0 {return c}\n", "", 1, i))
	fmt.Fprintf(f, "    return 0\n  }, func(l, r %s) bool {\n", tuple)
	fmt.Fprintf(f, "    return %s\n  })\n}\n", seq("o%[1]d.Equals(l.F%[1]d, r.F%[1]d)", " && ", 1, i))
}

func generateTupleType(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Tuple%[1]d is a struct that carries %[1]d independently typed values\n", i)
	fmt.Fprintf(f, "type Tuple%d[%s any] struct {\n%s}\n", i, seq("T%d", ", ", 1, i), seq("  F%[1]d T%[1]d\n", "", 1, i))
}

func generateMakeTupleType(f *os.File, i int) {
	fmt.Fprintf(f, "\n// MakeTuple%[1]d is a function that converts its %[1]d parameters into a [Tuple%[1]d]\n", i)
	fmt.Fprintf(f, "func MakeTuple%d[%s any](%s) %s {\n", i, seq("T%d", ", ", 1, i), seq("t%[1]d T%[1]d", ", ", 1, i), tupleOf("", "T", i))
	fmt.Fprintf(f, "  return %s{%s}\n}\n", tupleOf("", "T", i), seq("t%d", ", ", 1, i))
}

func generateUntupled(f *os.File, i int) {
	types := seq("T%d", ", ", 1, i)
	fmt.Fprintf(f, "\n// Untupled%[1]d converts a function with a [Tuple%[1]d] parameter into a function with %[1]d parameters\n// The inverse function is [Tupled%[1]d]\n", i)
	fmt.Fprintf(f, "func Untupled%d[F ~func(%s) R%s, R any](f F) func(%s) R {\n", i, tupleOf("", "T", i), seq(", T%d", "", 1, i), types)
	fmt.Fprintf(f, "  return func(%s) R {\n", seq("t%[1]d T%[1]d", ", ", 1, i))
	fmt.Fprintf(f, "    return f(MakeTuple%d(%s))\n  }\n}\n", i, seq("t%d", ", ", 1, i))
}

func generateTupled(f *os.File, i int) {
	tuple := tupleOf("", "T", i)
	fmt.Fprintf(f, "\n// Tupled%[1]d converts a function with %[1]d parameters into a function taking a Tuple%[1]d\n// The inverse function is [Untupled%[1]d]\n", i)
	fmt.Fprintf(f, "func Tupled%d[F ~func(%s) R%s, R any](f F) func(%s) R {\n", i, seq("T%d", ", ", 1, i), seq(", T%d", "", 1, i), tuple)
	fmt.Fprintf(f, "  return func(t %s) R {\n", tuple)
	fmt.Fprintf(f, "    return f(%s)\n  }\n}\n", seq("t.F%d", ", ", 1, i))
}

func generateTupleMarshal(f *os.File, i int) {
	fmt.Fprintf(f, "\n// MarshalJSON marshals the [Tuple%d] into a JSON array\n", i)
	fmt.Fprintf(f, "func (t %s) MarshalJSON() ([]byte, error) {\n", tupleOf("", "T", i))
	fmt.Fprintf(f, "  return tupleMarshalJSON(%s)\n}\n", seq("t.F%d", ", ", 1, i))
}

func generateTupleUnmarshal(f *os.File, i int) {
	fmt.Fprintf(f, "\n// UnmarshalJSON unmarshals a JSON array into a [Tuple%d]\n", i)
	fmt.Fprintf(f, "func (t *%s) UnmarshalJSON(data []byte) error {\n", tupleOf("", "T", i))
	fmt.Fprintf(f, "  return tupleUnmarshalJSON(data%s)\n}\n", seq(", &t.F%d", "", 1, i))
}

func generateToArray(f *os.File, i int) {
	tuple := tupleOf("", "T", i)
	fmt.Fprintf(f, "\n// ToArray converts the [Tuple%[1]d] into an array of type [R] using %[1]d transformation functions from [T] to [R]\n// The inverse function is [FromArray%[1]d]\n", i)
	fmt.Fprintf(f, "func ToArray%d[%s%s, R any](%s) func(t %s) []R {\n", i, seq("F%[1]d ~func(T%[1]d) R", ", ", 1, i), seq(", T%d", "", 1, i), seq("f%[1]d F%[1]d", ", ", 1, i), tuple)
	fmt.Fprintf(f, "  return func(t %s) []R {\n", tuple)
	fmt.Fprintf(f, "    return []R{\n%s    }\n  }\n}\n", seq("      f%[1]d(t.F%[1]d),\n", "", 1, i))
}

func generateFromArray(f *os.File, i int) {
	tuple := tupleOf("", "T", i)
	fmt.Fprintf(f, "\n// FromArray converts an array of [R] into a [Tuple%[1]d] using %[1]d functions from [R] to [T]\n// The inverse function is [ToArray%[1]d]\n", i)
	fmt.Fprintf(f, "func FromArray%d[%s%s, R any](%s) func(r []R) %s {\n", i, seq("F%[1]d ~func(R) T%[1]d", ", ", 1, i), seq(", T%d", "", 1, i), seq("f%[1]d F%[1]d", ", ", 1, i), tuple)
	fmt.Fprintf(f, "  return func(r []R) %s {\n", tuple)
	fmt.Fprintf(f, "    return MakeTuple%d(\n%s    )\n  }\n}\n", i, seqBy("", 1, i, func(j int) string {
		return fmt.Sprintf("      f%d(r[%d]),\n", j, j-1)
	}))
}

func generateTupleString(f *os.File, i int) {
	fmt.Fprintf(f, "\n// String implements fmt.Stringer for [Tuple%d].\n// Returns a human-readable string representation intended for debugging and\n// logging. The exact format is not a stable contract and may change across versions.\n", i)
	fmt.Fprintf(f, "func (t %s) String() string {\n", tupleOf("", "T", i))
	fmt.Fprintf(f, "  return tupleString(%s)\n}\n", seq("t.F%d", ", ", 1, i))
}

// TupleCommand creates the command that generates the tuple types and their helpers.
func TupleCommand() *C.Command {
	return generatorCommand("tuple", "generate code for Tuple", "", false, func(f, _ *os.File, pkg string, count int) {
		writeImports(f, pkg, `
import (
	M "github.com/IBM/fp-go/v2/monoid"
	O "github.com/IBM/fp-go/v2/ord"	
)
`)
		arities(f, 1, count, generateTupleType)
		arities(f, 1, count,
			generateMakeTupleType,
			generateTupled,
			generateUntupled,
			generateMonoid,
			generateOrd,
			generateMap,
			generateReplicate,
			// generate tuple functions such as string and fmt
			generateTupleString,
			// generate json support
			generateTupleMarshal,
			generateTupleUnmarshal,
			generateToArray,
			generateFromArray,
			// generate push
			func(f *os.File, i int) {
				if i < count {
					generatePush(f, i)
				}
			},
		)
	})
}
