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

package apply

import (
	F "github.com/IBM/fp-go/v2/function"
)

// MonadAp applies a function wrapped in two nested applicatives F and G to a
// value wrapped in the same nested applicatives.
func MonadAp[HKTGA, HKTGB, HKTGAB, HKTFGAB, HKTFGGAB, HKTFGA, HKTFGB any](
	fap func(HKTFGGAB, HKTFGA) HKTFGB,
	fmap func(HKTFGAB, func(HKTGAB) func(HKTGA) HKTGB) HKTFGGAB,
	gap func(HKTGAB, HKTGA) HKTGB,

	fab HKTFGAB,
	fa HKTFGA) HKTFGB {

	return fap(fmap(fab, F.Bind1st(F.Bind1st[HKTGAB, HKTGA, HKTGB], gap)), fa)
}

// Ap is the curried version of MonadAp.
func Ap[HKTGA, HKTGB, HKTGAB, HKTFGAB, HKTFGGAB, HKTFGA, HKTFGB any](
	fap func(HKTFGA) func(HKTFGGAB) HKTFGB,
	fmap func(func(HKTGAB) func(HKTGA) HKTGB) func(HKTFGAB) HKTFGGAB,
	gap func(HKTGA) func(HKTGAB) HKTGB,

	fa HKTFGA) func(HKTFGAB) HKTFGB {

	return F.Flow2(
		fmap(F.Flip(gap)),
		fap(fa),
	)
}

// MonadApFirst combines two effectful computations, keeping only the result of
// the first.
func MonadApFirst[HKTGA, HKTGB, HKTGBA, A, B any](
	fap func(HKTGBA, HKTGB) HKTGA,
	fmap func(HKTGA, func(A) func(B) A) HKTGBA,

	first HKTGA,
	second HKTGB,
) HKTGA {
	return fap(
		fmap(first, F.Constant1[B, A]),
		second,
	)
}

// ApFirst is the curried version of MonadApFirst.
func ApFirst[HKTGA, HKTGB, HKTGBA, A, B any](
	fap func(HKTGB) func(HKTGBA) HKTGA,
	fmap func(func(A) func(B) A) func(HKTGA) HKTGBA,

	second HKTGB,
) func(HKTGA) HKTGA {
	return F.Flow2(
		fmap(F.Constant1[B, A]),
		fap(second),
	)
}

// MonadApSecond combines two effectful computations, keeping only the result of
// the second.
func MonadApSecond[HKTGA, HKTGB, HKTGBB, A, B any](
	fap func(HKTGBB, HKTGB) HKTGB,
	fmap func(HKTGA, func(A) func(B) B) HKTGBB,

	first HKTGA,
	second HKTGB,
) HKTGB {
	return fap(
		fmap(first, F.Constant1[A](F.Identity[B])),
		second,
	)
}

// ApSecond is the curried version of MonadApSecond.
func ApSecond[HKTGA, HKTGB, HKTGBB, A, B any](
	fap func(HKTGB) func(HKTGBB) HKTGB,
	fmap func(func(A) func(B) B) func(HKTGA) HKTGBB,

	second HKTGB,
) func(HKTGA) HKTGB {
	return F.Flow2(
		fmap(F.Constant1[A](F.Identity[B])),
		fap(second),
	)
}

// MonadApS attaches the result of an independent computation to the state using
// the setter key (do-notation ApS).
func MonadApS[S1, S2, B, HKTBGBS2, HKTS1, HKTS2, HKTB any](
	fap func(HKTBGBS2, HKTB) HKTS2,
	fmap func(HKTS1, func(S1) func(B) S2) HKTBGBS2,
	fa HKTS1,
	key func(B) func(S1) S2,
	fb HKTB,
) HKTS2 {
	return fap(fmap(fa, F.Flip(key)), fb)
}

// ApS is the curried version of MonadApS.
func ApS[S1, S2, B, HKTBGBS2, HKTS1, HKTS2, HKTB any](
	fap func(HKTB) func(HKTBGBS2) HKTS2,
	fmap func(func(S1) func(B) S2) func(HKTS1) HKTBGBS2,
	key func(B) func(S1) S2,
	fb HKTB,
) func(HKTS1) HKTS2 {
	return F.Flow2(
		fmap(F.Flip(key)),
		fap(fb),
	)
}
