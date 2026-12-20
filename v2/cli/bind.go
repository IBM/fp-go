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
	"slices"
	"strings"

	A "github.com/IBM/fp-go/v2/array"
	N "github.com/IBM/fp-go/v2/number"
	S "github.com/IBM/fp-go/v2/string"
	C "github.com/urfave/cli/v3"
)

// createCombinations returns all ascending selections of n - len(prev) values
// of all, each appended to prev.
func createCombinations(n int, all, prev []int) [][]int {
	l := len(prev)
	if l == n {
		return [][]int{prev}
	}
	var res [][]int
	for idx, val := range all {
		cpy := make([]int, l+1)
		copy(cpy, prev)
		cpy[l] = val

		res = append(res, createCombinations(n, all[idx+1:], cpy)...)
	}
	return res
}

// remaining returns the positions in [1, total] that are not part of comb.
func remaining(comb []int, total int) []int {
	return A.Filter(func(i int) bool { return !slices.Contains(comb, i) })(A.MakeBy(total, N.Inc[int]))
}

// seqOf renders format for every index and joins the results with sep.
func seqOf(format, sep string, idx []int) string {
	return strings.Join(A.Map(S.Format[int](format))(idx), sep)
}

func generateCombSingleBind(f *os.File, comb [][]int, total int) {
	for _, c := range comb {
		// remaining indexes
		rem := remaining(c, total)
		name := seqOf("%d", "", c)
		all := seq("T%d", ", ", 1, total)
		remTypes := seqOf("T%d", ", ", rem)

		// bind function
		fmt.Fprintf(f, "\n// Bind%sof%d takes a function with %d parameters and returns a new function with %d parameters that will bind these parameters to the positions [%s] of the original function.\n", name, total, total, len(c), seqOf("%d", ", ", c))
		fmt.Fprintf(f, "// The return value of is a function with the remaining %d parameters at positions [%s] of the original function.\n", len(rem), seqOf("%d", ", ", rem))
		fmt.Fprintf(f, "func Bind%sof%d[F ~func(%s) R%s, R any](f F) func(%s) func(%s) R {\n", name, total, all, seq(", T%d", "", 1, total), seqOf("T%d", ", ", c), remTypes)
		fmt.Fprintf(f, "  return func(%s) func(%s) R {\n", seqOf("t%[1]d T%[1]d", ", ", c), remTypes)
		fmt.Fprintf(f, "    return func(%s) R {\n", seqOf("t%[1]d T%[1]d", ", ", rem))
		fmt.Fprintf(f, "      return f(%s)\n    }\n  }\n}\n", seq("t%d", ", ", 1, total))

		// ignore function
		fmt.Fprintf(f, "\n// Ignore%sof%d takes a function with %d parameters and returns a new function with %d parameters that will ignore the values at positions [%s] and pass the remaining %d parameters to the original function\n", name, total, len(rem), total, seqOf("%d", ", ", c), len(rem))
		ignored := seqOf("T%d", ", ", c)
		if len(c) > 0 {
			ignored += " any, "
		}
		fmt.Fprintf(f, "func Ignore%sof%d[%sF ~func(%s) R%s, R any](f F) func(%s) R {\n", name, total, ignored, remTypes, seqOf(", T%d", "", rem), all)
		fmt.Fprintf(f, "  return func(%s) R {\n", seq("t%[1]d T%[1]d", ", ", 1, total))
		fmt.Fprintf(f, "      return f(%s)\n  }\n}\n", seqOf("t%d", ", ", rem))
	}
}

func generateSingleBind(f *os.File, total int) {
	fmt.Fprintf(f, "// Combinations for a total of %d arguments\n", total)
	// construct the indexes
	all := A.MakeBy(total, N.Inc[int])
	// for all permutations of a certain length
	for j := range total {
		// get combinations of that size
		generateCombSingleBind(f, createCombinations(j+1, all, []int{}), total)
	}
}

// BindCommand creates the command that generates the Bind and Ignore helpers of package function.
func BindCommand() *C.Command {
	return generatorCommand("bind", "generate code for binder functions etc", "Code generation for bind, etc", false, func(f, _ *os.File, pkg string, count int) {
		writeHeader(f, "\n", pkg, "\n")
		arities(f, 1, count-1, generateSingleBind)
	})
}
