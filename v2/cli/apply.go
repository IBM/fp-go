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

	C "github.com/urfave/cli/v3"
)

// writeApplyHelper writes one of the SequenceT, SequenceTuple and TraverseTuple
// helpers of internal/apply. They share their type parameters and pipeline and
// differ in the doc comment, the per-value type parameters, the value parameters
// and the format of the value fed into the k-th step of the pipeline.
func writeApplyHelper(f *os.File, i int, doc, name, typeParams, params, value string) {
	tuple := tupleOf("", "T", i)
	// hkt is the higher kinded type of the pipeline after the first j-1 steps
	hkt := func(j int) string {
		if j < i {
			return "HKT_F" + seq("_T%d", "", j+1, i)
		}
		return fmt.Sprintf("HKT_TUPLE%d", i)
	}
	fmt.Fprintf(f, "%sfunc %s%d[\n", doc, name, i)
	// map as the starting point
	fmt.Fprintf(f, "  MAP ~func(%s T.%s) func(HKT_T1) %s,\n", seq("func(T%d)", " ", 1, i), tuple, hkt(1))
	// the applicatives
	for j := 1; j < i; j++ {
		fmt.Fprintf(f, "  AP%d ~func(HKT_T%d) func(%s) %s,\n", j, j+1, hkt(j), hkt(j+1))
	}
	fmt.Fprint(f, typeParams)
	fmt.Fprint(f, seq("  HKT_T%[1]d, // HKT[T%[1]d]\n", "", 1, i))
	for j := 1; j < i; j++ {
		fmt.Fprintf(f, "  %s, // HKT[%sT.%s]\n", hkt(j), seq("func(T%d) ", "", j+1, i), tuple)
	}
	fmt.Fprintf(f, "  HKT_TUPLE%d any, // HKT[%s]\n](\n", i, tuple)
	// the callbacks
	fmt.Fprintf(f, "  fmap MAP,\n%s", seq("  fap%[1]d AP%[1]d,\n", "", 1, i-1))
	fmt.Fprintf(f, "%s) HKT_TUPLE%d {\n", params, i)
	fmt.Fprintf(f, "  return F.Pipe%d(\n    %s,\n", i, fmt.Sprintf(value, 1))
	fmt.Fprintf(f, "    fmap(tupleConstructor%d[%s]()),\n", i, seq("T%d", ", ", 1, i))
	for j := 1; j < i; j++ {
		fmt.Fprintf(f, "    fap%d(%s),\n", j, fmt.Sprintf(value, j+1))
	}
	fmt.Fprint(f, ")\n}\n")
}

func generateTraverseTuple(f *os.File, i int) {
	writeApplyHelper(f, i,
		fmt.Sprintf("\n// TraverseTuple%[1]d is a utility function used to implement the sequence operation for higher kinded types based only on map and ap.\n// The function takes a [Tuple%[1]d] of base types and %[1]d functions that transform these based types into higher higher kinded types. It returns a higher kinded type of a [Tuple%[1]d] with the resolved values.\n", i),
		"TraverseTuple",
		seq("  F%[1]d ~func(A%[1]d) HKT_T%[1]d,\n", "", 1, i)+seq("  A%[1]d, T%[1]d,\n", "", 1, i),
		seq("  f%[1]d F%[1]d,\n", "", 1, i)+fmt.Sprintf("  t T.Tuple%d[%s],\n", i, seq("A%d", ", ", 1, i)),
		"f%[1]d(t.F%[1]d)",
	)
}

func generateSequenceTuple(f *os.File, i int) {
	writeApplyHelper(f, i,
		fmt.Sprintf("\n// SequenceTuple%[1]d is a utility function used to implement the sequence operation for higher kinded types based only on map and ap.\n// The function takes a [Tuple%[1]d] of higher higher kinded types and returns a higher kinded type of a [Tuple%[1]d] with the resolved values.\n", i),
		"SequenceTuple",
		seq("  T%d,\n", "", 1, i),
		fmt.Sprintf("  t T.Tuple%d[%s],\n", i, seq("HKT_T%d", ", ", 1, i)),
		"t.F%d",
	)
}

func generateSequenceT(f *os.File, i int) {
	writeApplyHelper(f, i,
		fmt.Sprintf("\n// SequenceT%[1]d is a utility function used to implement the sequence operation for higher kinded types based only on map and ap.\n// The function takes %[1]d higher higher kinded types and returns a higher kinded type of a [Tuple%[1]d] with the resolved values.\n", i),
		"SequenceT",
		seq("  T%d,\n", "", 1, i),
		seq("  t%[1]d HKT_T%[1]d,\n", "", 1, i),
		"t%d",
	)
}

func generateTupleConstructor(f *os.File, i int) {
	types := seq("T%d", ", ", 1, i)
	fmt.Fprintf(f, "\n// tupleConstructor%[1]d returns a curried version of [T.MakeTuple%[1]d]\n", i)
	fmt.Fprintf(f, "func tupleConstructor%d[%s any]()%s T.Tuple%d[%s] {\n", i, types, seq(" func(T%d)", "", 1, i), i, types)
	fmt.Fprintf(f, "  return F.Curry%[1]d(T.MakeTuple%[1]d[%s])\n}\n", i, types)
}

// ApplyCommand creates the command that generates the sequence operations of internal/apply.
func ApplyCommand() *C.Command {
	return generatorCommand("apply", "generate code for the sequence operations of apply", "", false, func(f, _ *os.File, pkg string, count int) {
		writeImports(f, pkg, `
import (
	F "github.com/IBM/fp-go/v2/function"
	T "github.com/IBM/fp-go/v2/tuple"
)
`)
		arities(f, 1, count, generateTupleConstructor, generateSequenceT, generateSequenceTuple, generateTraverseTuple)
	})
}
