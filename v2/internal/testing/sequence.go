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

package testing

import (
	"fmt"
	"math/bits"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/array"
	"github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/pointed"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

// SequenceArrayTest tests if the sequence operation works in case the operation cannot error
func SequenceArrayTest[
	HKTA,
	HKTB,
	HKTAA any, // HKT[[]A]
](
	eq EQ.Eq[HKTB],

	pa pointed.Pointed[string, HKTA],
	pb pointed.Pointed[bool, HKTB],
	faa functor.Functor[[]string, bool, HKTAA, HKTB],
	seq func([]HKTA) HKTAA,
) func(count int) func(t *testing.T) {

	return func(count int) func(t *testing.T) {

		exp := array.MakeBy[[]string](count, S.Format[int]("TestData %d"))
		good := array.MonadMap[[]string, []HKTA](exp, pa.Of)

		return func(t *testing.T) {
			res := F.Pipe2(
				good,
				seq,
				faa.Map(func(act []string) bool {
					if array.IsEmpty[[]string, string](exp) {
						return assert.True(t, array.IsEmpty[[]string, string](act))
					}
					return assert.Equal(t, exp, act)
				}),
			)
			assert.True(t, eq.Equals(res, pb.Of(true)))
		}
	}
}

// SequenceArrayErrorTest tests if the sequence operation works in case the operation can error
func SequenceArrayErrorTest[
	HKTA,
	HKTB,
	HKTAA any, // HKT[[]A]
](
	eq EQ.Eq[HKTB],

	left func(error) HKTA,
	leftB func(error) HKTB,
	pa pointed.Pointed[string, HKTA],
	pb pointed.Pointed[bool, HKTB],
	faa functor.Functor[[]string, bool, HKTAA, HKTB],
	seq func([]HKTA) HKTAA,
) func(count int) func(t *testing.T) {

	return func(count int) func(t *testing.T) {

		expGood := array.MakeBy[[]string](count, S.Format[int]("TestData %d"))
		good := array.MonadMap[[]string, []HKTA](expGood, pa.Of)
		expBad := array.MakeBy[[]error](count, func(i int) error { return fmt.Errorf("ErrorData %d", i) })
		bad := array.MonadMap[[]error, []HKTA](expBad, left)

		total := 1 << count

		return func(t *testing.T) {
			// test the good case
			res := F.Pipe2(
				good,
				seq,
				faa.Map(func(act []string) bool {
					return assert.Equal(t, expGood, act)
				}),
			)
			assert.True(t, eq.Equals(res, pb.Of(true)))
			// iterate and test the bad cases
			for i := 1; i < total; i++ {
				// run the test
				t.Run(fmt.Sprintf("Bitmask test %d", i), func(t1 *testing.T) {
					// the actual values, bad where the bit mask is set
					act := array.MakeBy[[]HKTA](count, func(j int) HKTA {
						if i&(1<<j) == 0 {
							return good[j]
						}
						return bad[j]
					})
					// the expected error is the one at the lowest set bit
					exp := expBad[bits.TrailingZeros(uint(i))]
					// test the good case
					res := F.Pipe2(
						act,
						seq,
						faa.Map(func(act []string) bool {
							return assert.Equal(t, expGood, act)
						}),
					)
					// validate the error
					assert.True(t, eq.Equals(res, leftB(exp)))
				})
			}
		}
	}
}

// SequenceRecordTest tests if the sequence operation works in case the operation cannot error
func SequenceRecordTest[
	HKTA,
	HKTB,
	HKTAA any, // HKT[map[string]string]
](
	eq EQ.Eq[HKTB],

	pa pointed.Pointed[string, HKTA],
	pb pointed.Pointed[bool, HKTB],
	faa functor.Functor[map[string]string, bool, HKTAA, HKTB],
	seq func(map[string]HKTA) HKTAA,
) func(count int) func(t *testing.T) {

	return func(count int) func(t *testing.T) {

		exp := make(map[string]string)
		good := make(map[string]HKTA)
		for i := range count {
			key := fmt.Sprintf("KeyData %d", i)
			val := fmt.Sprintf("ValueData %d", i)
			exp[key] = val
			good[key] = pa.Of(val)
		}

		return func(t *testing.T) {
			res := F.Pipe2(
				good,
				seq,
				faa.Map(func(act map[string]string) bool {
					return assert.Equal(t, exp, act)
				}),
			)
			assert.True(t, eq.Equals(res, pb.Of(true)))
		}
	}
}
