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

package effect

import (
	"errors"
	"fmt"
	"strconv"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	"github.com/IBM/fp-go/v2/readeroption"
	"github.com/IBM/fp-go/v2/readerresult"
	R "github.com/IBM/fp-go/v2/result"
	S "github.com/IBM/fp-go/v2/string"
)

// exOpsNotFound is the error of the option examples.
var exOpsNotFound = errors.New("not found")

// exOpsPrint prints a value in the examples.
var exOpsPrint = io.Printf[int]("print %d\n")

// exOpsFactorRO reads the factor from the dependencies, failing for a zero factor.
func exOpsFactorRO(n int) readeroption.ReaderOption[exCombConfig, int] {
	return F.Flow2(exCombFactor, O.FromPredicate(N.MoreThan(n)))
}

func ExampleMonadMap() {
	fmt.Println(exCombRun(MonadMap(exCombScale(2), strconv.Itoa)))
	// Output:
	// 20 <nil>
}

func ExampleMonadMapTo() {
	fmt.Println(exCombRun(MonadMapTo(exCombScale(2), "done")))
	// Output:
	// done <nil>
}

func ExampleMapTo() {
	fmt.Println(exCombRun(F.Pipe1(exCombScale(2), MapTo[exCombConfig, int]("done"))))
	// Output:
	// done <nil>
}

func ExampleMonadChain() {
	fmt.Println(exCombRun(MonadChain(exCombParse("4"), exCombScale)))
	// Output:
	// 40 <nil>
}

func ExampleMonadChainFirst() {
	fmt.Println(exCombRun(MonadChainFirst(exCombParse("4"), exCombScale)))
	// Output:
	// 4 <nil>
}

func ExampleMonadTap() {
	fmt.Println(exCombRun(MonadTap(exCombParse("4"), exCombScale)))
	// Output:
	// 4 <nil>
}

func ExampleMonadAp() {
	fmt.Println(exCombRun(MonadAp(Of[exCombConfig](N.Add(1)), exCombScale(4))))
	// Output:
	// 41 <nil>
}

func ExampleMonadApSeq() {
	fmt.Println(exCombRun(MonadApSeq(Of[exCombConfig](N.Add(1)), exCombScale(4))))
	// Output:
	// 41 <nil>
}

func ExampleMonadApPar() {
	fmt.Println(exCombRun(MonadApPar(Of[exCombConfig](N.Add(1)), exCombScale(4))))
	// Output:
	// 41 <nil>
}

func ExampleMonadFlap() {
	fmt.Println(exCombRun(MonadFlap(Of[exCombConfig](N.Mul(3)), 7)))
	// Output:
	// 21 <nil>
}

func ExampleFlap() {
	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](N.Mul(3)), Flap[exCombConfig, int](7))))
	// Output:
	// 21 <nil>
}

func ExampleMonadMapLeft() {
	fmt.Println(exCombRun(MonadMapLeft(exCombParse("x"), F.Constant1[error](exOpsNotFound))))
	// Output:
	// 0 not found
}

func ExampleMapLeft() {
	fmt.Println(exCombRun(F.Pipe1(
		exCombParse("x"),
		MapLeft[exCombConfig, int](F.Constant1[error](exOpsNotFound)),
	)))
	// Output:
	// 0 not found
}

func ExampleMonadFold() {
	fmt.Println(exCombRun(MonadFold(
		exCombParse("x"),
		F.Constant1[error](Of[exCombConfig]("invalid")),
		F.Flow2(strconv.Itoa, Of[exCombConfig, string]),
	)))
	// Output:
	// invalid <nil>
}

func ExampleFold() {
	describe := Fold(
		F.Constant1[error](Of[exCombConfig]("invalid")),
		F.Flow3(exCombScale, Map[exCombConfig](strconv.Itoa), Map[exCombConfig](S.Format[string]("scaled %s"))),
	)

	fmt.Println(exCombRun(describe(exCombParse("4"))))
	fmt.Println(exCombRun(describe(exCombParse("x"))))
	// Output:
	// scaled 40 <nil>
	// invalid <nil>
}

func ExampleGetOrElse() {
	fmt.Println(exCombRun(F.Pipe1(exCombParse("x"), GetOrElse[exCombConfig](F.Constant1[error](-1)))))
	// Output:
	// -1 <nil>
}

func ExampleOrElse() {
	fmt.Println(exCombRun(F.Pipe1(exCombParse("x"), OrElse(F.Constant1[error](Asks(exCombFactor))))))
	// Output:
	// 10 <nil>
}

func ExampleFromOption() {
	fromOption := FromOption[exCombConfig, int](lazy.Of(exOpsNotFound))

	fmt.Println(exCombRun(fromOption(O.Some(4))))
	fmt.Println(exCombRun(fromOption(O.None[int]())))
	// Output:
	// 4 <nil>
	// 0 not found
}

func ExampleFromPredicate() {
	positive := FromPredicate[exCombConfig](N.MoreThan(0), F.Constant1[int](exOpsNotFound))

	fmt.Println(exCombRun(positive(4)))
	fmt.Println(exCombRun(positive(-4)))
	// Output:
	// 4 <nil>
	// 0 not found
}

func ExampleChainOptionK() {
	first := ChainOptionK[exCombConfig, []int, int](lazy.Of(exOpsNotFound))(A.Head[int])

	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](A.From(3, 4)), first)))
	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](A.Empty[int]()), first)))
	// Output:
	// 3 <nil>
	// 0 not found
}

func ExampleFromReaderOption() {
	fmt.Println(exCombRun(FromReaderOption[exCombConfig, int](lazy.Of(exOpsNotFound))(exOpsFactorRO(0))))
	// Output:
	// 10 <nil>
}

func ExampleChainReaderOptionK() {
	fmt.Println(exCombRun(F.Pipe1(
		Of[exCombConfig](20),
		ChainReaderOptionK[exCombConfig, int, int](lazy.Of(exOpsNotFound))(exOpsFactorRO),
	)))
	// Output:
	// 0 not found
}

func ExampleChainFirstReaderOptionK() {
	fmt.Println(exCombRun(F.Pipe1(
		Of[exCombConfig](5),
		ChainFirstReaderOptionK[exCombConfig, int, int](lazy.Of(exOpsNotFound))(exOpsFactorRO),
	)))
	// Output:
	// 5 <nil>
}

func ExampleTapReaderOptionK() {
	fmt.Println(exCombRun(F.Pipe1(
		Of[exCombConfig](5),
		TapReaderOptionK[exCombConfig, int, int](lazy.Of(exOpsNotFound))(exOpsFactorRO),
	)))
	// Output:
	// 5 <nil>
}

// exOpsTimesFactor multiplies a number by the factor of the dependencies.
func exOpsTimesFactor(n int) reader.Reader[exCombConfig, int] {
	return F.Flow2(exCombFactor, N.Mul(n))
}

func ExampleMonadChainReaderK() {
	fmt.Println(exCombRun(MonadChainReaderK(Of[exCombConfig](4), exOpsTimesFactor)))
	// Output:
	// 40 <nil>
}

func ExampleMonadChainFirstReaderK() {
	fmt.Println(exCombRun(MonadChainFirstReaderK(Of[exCombConfig](4), exOpsTimesFactor)))
	// Output:
	// 4 <nil>
}

func ExampleMonadTapReaderK() {
	fmt.Println(exCombRun(MonadTapReaderK(Of[exCombConfig](4), exOpsTimesFactor)))
	// Output:
	// 4 <nil>
}

func ExampleChainFirstReaderK() {
	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](4), ChainFirstReaderK(exOpsTimesFactor))))
	// Output:
	// 4 <nil>
}

func ExampleTapReaderK() {
	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](4), TapReaderK(exOpsTimesFactor))))
	// Output:
	// 4 <nil>
}

// exOpsPrintTimesFactor prints a number multiplied by the factor of the dependencies.
func exOpsPrintTimesFactor(n int) readerio.ReaderIO[exCombConfig, int] {
	return F.Flow2(exOpsTimesFactor(n), exOpsPrint)
}

func ExampleMonadChainReaderIOK() {
	fmt.Println(exCombRun(MonadChainReaderIOK(Of[exCombConfig](4), exOpsPrintTimesFactor)))
	// Output:
	// print 40
	// 40 <nil>
}

func ExampleMonadChainFirstReaderIOK() {
	fmt.Println(exCombRun(MonadChainFirstReaderIOK(Of[exCombConfig](4), exOpsPrintTimesFactor)))
	// Output:
	// print 40
	// 4 <nil>
}

func ExampleMonadTapReaderIOK() {
	fmt.Println(exCombRun(MonadTapReaderIOK(Of[exCombConfig](4), exOpsPrintTimesFactor)))
	// Output:
	// print 40
	// 4 <nil>
}

func ExampleChainFirstReaderIOK() {
	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](4), ChainFirstReaderIOK(exOpsPrintTimesFactor))))
	// Output:
	// print 40
	// 4 <nil>
}

func ExampleTapReaderIOK() {
	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](4), TapReaderIOK(exOpsPrintTimesFactor))))
	// Output:
	// print 40
	// 4 <nil>
}

// exOpsDivideFactor divides the factor of the dependencies by a number, failing for zero.
func exOpsDivideFactor(n int) readerresult.ReaderResult[exCombConfig, int] {
	return func(c exCombConfig) Result[int] {
		return F.Pipe2(
			n,
			R.FromPredicate(N.MoreThan(0), F.Constant1[int](errors.New("division by zero"))),
			R.Map(F.Flip(N.Div[int])(c.Factor)),
		)
	}
}

func ExampleMonadChainReaderResultK() {
	fmt.Println(exCombRun(MonadChainReaderResultK(Of[exCombConfig](2), exOpsDivideFactor)))
	// Output:
	// 5 <nil>
}

func ExampleChainReaderResultK() {
	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](0), ChainReaderResultK(exOpsDivideFactor))))
	// Output:
	// 0 division by zero
}

func ExampleMonadChainFirstReaderResultK() {
	fmt.Println(exCombRun(MonadChainFirstReaderResultK(Of[exCombConfig](2), exOpsDivideFactor)))
	// Output:
	// 2 <nil>
}

func ExampleMonadTapReaderResultK() {
	fmt.Println(exCombRun(MonadTapReaderResultK(Of[exCombConfig](2), exOpsDivideFactor)))
	// Output:
	// 2 <nil>
}

func ExampleChainFirstReaderResultK() {
	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](2), ChainFirstReaderResultK(exOpsDivideFactor))))
	// Output:
	// 2 <nil>
}

func ExampleTapReaderResultK() {
	fmt.Println(exCombRun(F.Pipe1(Of[exCombConfig](0), TapReaderResultK(exOpsDivideFactor))))
	// Output:
	// 0 division by zero
}

func ExampleSequenceArray() {
	fmt.Println(exCombRun(SequenceArray(A.From(exCombScale(1), exCombScale(2), exCombScale(3)))))
	// Output:
	// [10 20 30] <nil>
}

func ExampleSequenceArraySeq() {
	fmt.Println(exCombRun(SequenceArraySeq(A.From(exCombScale(1), exCombParse("x"), exCombScale(3)))))
	// Output:
	// [] strconv.Atoi: parsing "x": invalid syntax
}

func ExampleTraverseRecord() {
	fmt.Println(exCombRun(TraverseRecord[string](exCombParse)(map[string]string{"a": "1", "b": "2"})))
	// Output:
	// map[a:1 b:2] <nil>
}

func ExampleTraverseRecordSeq() {
	fmt.Println(exCombRun(TraverseRecordSeq[string](exCombScale)(map[string]int{"a": 1, "b": 2})))
	// Output:
	// map[a:10 b:20] <nil>
}

func ExampleSequenceRecord() {
	fmt.Println(exCombRun(SequenceRecord(map[string]Effect[exCombConfig, int]{"a": exCombScale(1), "b": exCombScale(2)})))
	// Output:
	// map[a:10 b:20] <nil>
}

func ExampleSequenceRecordSeq() {
	fmt.Println(exCombRun(SequenceRecordSeq(map[string]Effect[exCombConfig, int]{"a": exCombScale(1), "b": exCombParse("x")})))
	// Output:
	// map[] strconv.Atoi: parsing "x": invalid syntax
}
