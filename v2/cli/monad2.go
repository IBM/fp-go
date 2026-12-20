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

	A "github.com/IBM/fp-go/v2/array"
	S "github.com/IBM/fp-go/v2/string"
)

// importsTupleApply imports tuple and internal/apply, as used by the generic sequences.
const importsTupleApply = `
import (
	"github.com/IBM/fp-go/v2/tuple"
	"github.com/IBM/fp-go/v2/internal/apply"
)
`

// nestedCallbacks renders the curried constructor type func(T<j+1>) ... func(T<i>) <prefix>Tuple<i>[...].
func nestedCallbacks(prefix string, j, i int) string {
	return seq("func(T%d) ", "", j+1, i) + tupleOf(prefix, "T", i)
}

// writeMapAp writes the Map and Ap<suffix> arguments passed to the
// internal/apply helpers by the sequence and traverse functions, with prefix
// as the qualifier of the tuple package.
func writeMapAp(f *os.File, indent, prefix, suffix string, extra []string, i int) {
	fmt.Fprintf(f, "%sMap[%s],\n", indent, joinAll(", ")(extra, A.From("T1", nestedCallbacks(prefix, 1, i))))
	for j := 2; j <= i; j++ {
		fmt.Fprintf(f, "%sAp%s[%s],\n", indent, suffix, joinAll(", ")(A.Of(nestedCallbacks(prefix, j, i)), extra, A.Of(fmt.Sprintf("T%d", j))))
	}
}

// hktOf renders the higher kinded type of T<j>.
func hktOf(nonGenericType func(string) string) func(int) string {
	return func(j int) string {
		return nonGenericType(fmt.Sprintf("T%d", j))
	}
}

// typeParams renders the extra type parameters followed by T1, ..., T<i>.
func typeParams(extra []string, i int) string {
	return joinAll(", ")(extra, indices(1, i, S.Format[int]("T%d")))
}

// traverseFuncs renders the type parameters F<j> ~func(A<j>) HKT[T<j>] of the traverse functions.
func traverseFuncs(nonGenericType func(string) string, i int) []string {
	return indices(1, i, func(j int) string {
		return fmt.Sprintf("F%[1]d ~func(A%[1]d) %s", j, hktOf(nonGenericType)(j))
	})
}

func generateGenericSequenceT(
	suffix string,
	nonGenericType func(string) string,
	extra []string,
) func(f *os.File, i int) {
	return func(f *os.File, i int) {
		tuple := tupleOf("tuple.", "T", i)
		fmt.Fprintf(f, "\n// Sequence%sT%d converts %d [%s] into a [%s]\n", suffix, i, i, nonGenericType("T"), nonGenericType(tuple))
		fmt.Fprintf(f, "func Sequence%sT%d[%s any](\n", suffix, i, typeParams(extra, i))
		fmt.Fprint(f, seqBy("", 1, i, func(j int) string {
			return fmt.Sprintf("  t%d %s,\n", j, hktOf(nonGenericType)(j))
		}))
		fmt.Fprintf(f, ") %s {\n", nonGenericType(tuple))
		fmt.Fprintf(f, "  return apply.SequenceT%d(\n", i)
		writeMapAp(f, "    ", "tuple.", suffix, extra, i)
		fmt.Fprintf(f, "%s  )\n}\n", seq("    t%d,\n", "", 1, i))
	}
}

func generateGenericSequenceTuple(
	suffix string,
	nonGenericType func(string) string,
	extra []string,
) func(f *os.File, i int) {
	return func(f *os.File, i int) {
		tuple := tupleOf("tuple.", "T", i)
		fmt.Fprintf(f, "\n// Sequence%sTuple%d converts a [tuple.Tuple%d[%s]] into a [%s]\n", suffix, i, i, nonGenericType("T"), nonGenericType(tuple))
		fmt.Fprintf(f, "func Sequence%sTuple%d[%s any](t tuple.Tuple%d[%s]) %s {\n", suffix, i, typeParams(extra, i), i, seqBy(", ", 1, i, hktOf(nonGenericType)), nonGenericType(tuple))
		fmt.Fprintf(f, "  return apply.SequenceTuple%d(\n", i)
		writeMapAp(f, "    ", "tuple.", suffix, extra, i)
		fmt.Fprint(f, "    t,\n  )\n}\n")
	}
}

func generateGenericTraverseTuple(
	suffix string,
	nonGenericType func(string) string,
	extra []string,
) func(f *os.File, i int) {
	return func(f *os.File, i int) {
		paramType := tupleOf("tuple.", "A", i)
		returnType := nonGenericType(tupleOf("tuple.", "T", i))
		fmt.Fprintf(f, "\n// Traverse%sTuple%d converts a [%s] into a [%s]\n", suffix, i, paramType, returnType)
		fmt.Fprintf(f, "func Traverse%sTuple%d[%s any](%s) func(%s) %s {\n", suffix, i, joinAll(", ")(extra, traverseFuncs(nonGenericType, i), indices(1, i, S.Format[int]("T%d")), indices(1, i, S.Format[int]("A%d"))), seq("f%[1]d F%[1]d", ", ", 1, i), paramType, returnType)
		fmt.Fprintf(f, "  return func(t %s) %s {\n", paramType, returnType)
		fmt.Fprintf(f, "    return apply.TraverseTuple%d(\n", i)
		writeMapAp(f, "      ", "tuple.", suffix, extra, i)
		fmt.Fprintf(f, "%s      t,\n    )\n  }\n}\n", seq("      f%d,\n", "", 1, i))
	}
}

// generateGenericSequences generates the default, Seq and Par variants of
// SequenceT, SequenceTuple and TraverseTuple of the given arity.
func generateGenericSequences(nonGenericType func(string) string, extra []string) func(f *os.File, i int) {
	return func(f *os.File, i int) {
		for _, gen := range []func(string, func(string) string, []string) func(*os.File, int){
			generateGenericSequenceT,
			generateGenericSequenceTuple,
			generateGenericTraverseTuple,
		} {
			for _, suffix := range []string{"", "Seq", "Par"} {
				gen(suffix, nonGenericType, extra)(f, i)
			}
		}
	}
}
