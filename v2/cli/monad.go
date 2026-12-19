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
)

func generateTraverseTuple1(
	hkt func(string) string,
	extra []string) func(f *os.File, i int) {

	return func(f *os.File, i int) {
		tuple := tupleOf("T.", "T", i)
		tupleA := fmt.Sprintf("T.Tuple%d[%s]", i, seq("A%d", ", ", 1, i))

		fmt.Fprintf(f, "\n// TraverseTuple%d converts a [Tuple%d] of [A] via transformation functions transforming [A] to [%s] into a [%s].\n", i, i, hkt("A"), hkt(fmt.Sprintf("Tuple%d", i)))
		fmt.Fprintf(f, "func TraverseTuple%d[%s", i, joinAll(", ")(traverseFuncs(hkt, i), extra))
		fmt.Fprintf(f, "%s any](%s) func (%s) %s {\n", seq(", A%[1]d, T%[1]d", "", 1, i), seq("f%[1]d F%[1]d", ", ", 1, i), tupleA, hkt(tuple))
		fmt.Fprintf(f, "  return func(t %s) %s {\n", tupleA, hkt(tuple))
		fmt.Fprintf(f, "    return A.TraverseTuple%d(\n", i)
		writeMapAp(f, "      ", "T.", "", extra, i)
		fmt.Fprintf(f, "%s      t,\n    )\n  }\n}\n", seq("      f%d,\n", "", 1, i))
	}
}

func generateSequenceTuple1(
	hkt func(string) string,
	extra []string) func(f *os.File, i int) {

	return func(f *os.File, i int) {
		tuple := tupleOf("T.", "T", i)

		fmt.Fprintf(f, "\n// SequenceTuple%d converts a [Tuple%d] of [%s] into an [%s].\n", i, i, hkt("T"), hkt(fmt.Sprintf("Tuple%d", i)))
		fmt.Fprintf(f, "func SequenceTuple%d[%s any](t T.Tuple%d[%s]) %s {\n", i, typeParams(extra, i), i, seqBy(", ", 1, i, hktOf(hkt)), hkt(tuple))
		fmt.Fprintf(f, "  return A.SequenceTuple%d(\n", i)
		writeMapAp(f, "    ", "T.", "", extra, i)
		fmt.Fprint(f, "    t,\n  )\n}\n")
	}
}

func generateSequenceT1(
	hkt func(string) string,
	extra []string) func(f *os.File, i int) {

	return func(f *os.File, i int) {
		tuple := tupleOf("T.", "T", i)

		fmt.Fprintf(f, "\n// SequenceT%d converts %d parameters of [%s] into a [%s].\n", i, i, hkt("T"), hkt(fmt.Sprintf("Tuple%d", i)))
		fmt.Fprintf(f, "func SequenceT%d[%s any](%s) %s {\n", i, typeParams(extra, i), seqBy(", ", 1, i, func(j int) string {
			return fmt.Sprintf("t%d %s", j, hktOf(hkt)(j))
		}), hkt(tuple))
		fmt.Fprintf(f, "  return A.SequenceT%d(\n", i)
		writeMapAp(f, "    ", "T.", "", extra, i)
		fmt.Fprintf(f, "%s  )\n}\n", seq("    t%d,\n", "", 1, i))
	}
}

// generateSequences1 generates SequenceT, SequenceTuple and TraverseTuple of
// the given arity for a monad with the extra leading type parameters.
func generateSequences1(hkt func(string) string, extra []string) func(f *os.File, i int) {
	return func(f *os.File, i int) {
		generateSequenceT1(hkt, extra)(f, i)
		generateSequenceTuple1(hkt, extra)(f, i)
		generateTraverseTuple1(hkt, extra)(f, i)
	}
}
