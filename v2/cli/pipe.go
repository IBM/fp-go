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
	"strings"

	F "github.com/IBM/fp-go/v2/function"
	S "github.com/IBM/fp-go/v2/string"
	C "github.com/urfave/cli/v3"
)

func generateUnsliced(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Unsliced%[1]d converts a function taking a slice parameter into a function with %[1]d parameters\n", i)
	fmt.Fprintf(f, "func Unsliced%d[F ~func([]T) R, T, R any](f F) func(%s) R {\n", i, seqBy(", ", 1, i, F.Constant1[int]("T")))
	params := seq("t%d", ", ", 1, i)
	if i > 0 {
		params += " T"
	}
	fmt.Fprintf(f, "  return func(%s) R {\n", params)
	fmt.Fprintf(f, "    return f([]T{%s})\n  }\n}\n", seq("t%d", ", ", 1, i))
}

// leading renders the first i parameters of a variadic function, each followed by a comma.
func leading(format string, i int) string {
	return seq(format+", ", "", 1, i)
}

// writeVariadic writes name<i> converting a function taking i parameters and
// a final from argument into one with a final to argument.
func writeVariadic(f *os.File, name string, i int, from, to, param, arg string) {
	types := leading("T%d", i)
	fmt.Fprintf(f, "func %s%d[%sV, R any](f func(%s%sV) R) func(%s%sV) R {\n", name, i, types, types, from, types, to)
	fmt.Fprintf(f, "  return func(%s%s) R {\n", leading("t%[1]d T%[1]d", i), param)
	fmt.Fprintf(f, "    return f(%s%s)\n  }\n}\n", leading("t%d", i), arg)
}

func generateVariadic(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Variadic%[1]d converts a function taking %[1]d parameters and a final slice into a function with %[1]d parameters but a final variadic argument\n", i)
	writeVariadic(f, "Variadic", i, "[]", "...", "v ...V", "v")
}

func generateUnvariadic(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Unvariadic%[1]d converts a function taking %[1]d parameters and a final variadic argument into a function with %[1]d parameters but a final slice argument\n", i)
	writeVariadic(f, "Unvariadic", i, "...", "[]", "v []V", "v...")
}

func generateNullary(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Nullary%d creates a parameter less function from a parameter less function and %d functions. When executed the first parameter less function gets executed and then the result is piped through the remaining functions\n", i, i-1)
	fmt.Fprintf(f, "func Nullary%d[F1 ~func() T1%s%s any](f1 F1%s) func() T%d {\n", i, seqBy("", 2, i, F.Flow2(fType, S.Prepend(", "))), seq(", T%d", "", 1, i), seq(", f%[1]d F%[1]d", "", 2, i), i)
	fmt.Fprintf(f, "  return func() T%d {\n", i)
	fmt.Fprintf(f, "    return Pipe%d(f1()%s)\n  }\n}\n", i-1, seq(", f%d", "", 2, i))
}

// fType renders the function type Fj ~func(T<j-1>) T<j>.
func fType(j int) string {
	return fmt.Sprintf("F%[1]d ~func(T%[2]d) T%[1]d", j, j-1)
}

func generateFlow(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Flow%[1]d creates a function that takes an initial value t0 and successively applies %[1]d functions where the input of a function is the return value of the previous function\n// The final return value is the result of the last function application\n", i)
	fmt.Fprintf(f, "func Flow%d[%s%s any](%s) func(T0) T%d {\n", i, seqBy(", ", 1, i, fType), seq(", T%d", "", 0, i), seq("f%[1]d F%[1]d", ", ", 1, i), i)
	fmt.Fprintf(f, "  return func(t0 T0) T%d {\n", i)
	fmt.Fprintf(f, "    return Pipe%d(t0%s)\n  }\n}\n", i, seq(", f%d", "", 1, i))
}

func generatePipe(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Pipe%[1]d takes an initial value t0 and successively applies %[1]d functions where the input of a function is the return value of the previous function\n// The final return value is the result of the last function application\n", i)
	fmt.Fprintf(f, "func Pipe%d[%s any](t0 T0%s) T%d {\n", i, joinAll(", ")(indices(1, i, fType), indices(0, i, S.Format[int]("T%d"))), seq(", f%[1]d F%[1]d", "", 1, i), i)
	fmt.Fprintf(f, "  return %st0%s\n}\n", seqBy("", 1, i, func(j int) string { return fmt.Sprintf("f%d(", i+1-j) }), strings.Repeat(")", i))
}

func recurseCurry(f *os.File, indent string, total, count int) {
	if count == 1 {
		fmt.Fprintf(f, "%[1]sreturn func(t%[2]d T%[2]d) T%[3]d {\n", indent, total-1, total)
		fmt.Fprintf(f, "%[1]s  return f(t0%[2]s)\n%[1]s}\n", indent, seq(", t%d", "", 1, total-1))
	} else {
		fmt.Fprintf(f, "%sreturn%s T%d {\n", indent, seq(" func(t%[1]d T%[1]d)", "", total-count, total-1), total)
		recurseCurry(f, "  "+indent, total, count-1)
		fmt.Fprintf(f, "%s}\n", indent)
	}
}

func generateCurry(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Curry%[1]d takes a function with %[1]d parameters and returns a cascade of functions each taking only one parameter.\n// The inverse function is [Uncurry%[1]d]\n", i)
	fmt.Fprintf(f, "func Curry%[1]d[FCT ~func(T0%[2]s) T%[1]d%[3]s any](f FCT) func(T0)%[4]s T%[1]d {\n", i, seq(", T%d", "", 1, i-1), seq(", T%d", "", 0, i), seq(" func(T%d)", "", 1, i-1))
	recurseCurry(f, "  ", i, i)
	fmt.Fprint(f, "}\n")
}

func generateUncurry(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Uncurry%[1]d takes a cascade of %[1]d functions each taking only one parameter and returns a function with %[1]d parameters .\n// The inverse function is [Curry%[1]d]\n", i)
	fmt.Fprintf(f, "func Uncurry%[1]d[FCT ~func(T0)%[2]s T%[1]d%[3]s any](f FCT) func(%[4]s) T%[1]d {\n", i, seq(" func(T%d)", "", 1, i-1), seq(", T%d", "", 0, i), seq("T%d", ", ", 0, i-1))
	fmt.Fprintf(f, "  return func(%s) T%d {\n", seq("t%[1]d T%[1]d", ", ", 0, i-1), i)
	fmt.Fprintf(f, "    return f%s\n  }\n}\n", seq("(t%d)", "", 0, i-1))
}

// PipeCommand creates the command that generates pipe, flow, curry and the related helpers of package function.
func PipeCommand() *C.Command {
	return generatorCommand("pipe", "generate code for pipe, flow, curry, etc", "Code generation for pipe, flow, curry, etc", false, func(f, _ *os.File, pkg string, count int) {
		writeHeader(f, "\n", pkg, "\n")
		arities(f, 0, 0, generatePipe, generateVariadic, generateUnvariadic, generateUnsliced)
		arities(f, 1, count, generatePipe, generateFlow, generateNullary, generateCurry, generateUncurry, generateVariadic, generateUnvariadic, generateUnsliced)
	})
}
