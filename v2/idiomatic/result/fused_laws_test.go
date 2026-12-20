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

package result_test

// Some operations of the idiomatic Result are fused into single closures.
// These tests pin every fused implementation to the generic derivation it
// replaced, so that the two cannot drift apart: same results and the same
// calls of the callbacks in the same order, for successful and failing
// inputs and callbacks.

import (
	"errors"
	"fmt"
	"testing"

	R "github.com/IBM/fp-go/v2/idiomatic/result"
	"github.com/IBM/fp-go/v2/internal/catch"
	L "github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/optics/lens"
	"github.com/stretchr/testify/assert"
)

type (
	pinCodeError struct{ Code int }

	pinState struct {
		X int
		Y string
	}

	pinIn struct {
		a   int
		err error
	}
)

func (e *pinCodeError) Error() string { return fmt.Sprintf("code %d", e.Code) }

var (
	errPin      = errors.New("pin")
	errPinOther = errors.New("pin other")
	pinCode     = &pinCodeError{Code: 7}

	pinInputs = []pinIn{
		{1, nil},
		{-1, nil},
		{0, errPin},
		{0, fmt.Errorf("wrapped: %w", errPin)},
		{0, errPinOther},
		{0, pinCode},
		{0, fmt.Errorf("wrapped: %w", pinCode)},
	}
)

// pinTracer records the calls of the traced callbacks.
type pinTracer struct {
	log []string
}

func (tr *pinTracer) add(s string) {
	tr.log = append(tr.log, s)
}

func (tr *pinTracer) recoverErr(err error) (int, error) {
	tr.add("recover:" + err.Error())
	if errors.Is(err, errPinOther) {
		return 0, errPinOther
	}
	return 42, nil
}

func (tr *pinTracer) recoverCode(e *pinCodeError) (int, error) {
	tr.add(fmt.Sprintf("recoverCode:%d", e.Code))
	if e.Code > 5 {
		return e.Code, nil
	}
	return 0, e
}

func (tr *pinTracer) mapCode(e *pinCodeError) error {
	tr.add(fmt.Sprintf("mapCode:%d", e.Code))
	return errPinOther
}

func (tr *pinTracer) tapCode(e *pinCodeError) (string, error) {
	tr.add(fmt.Sprintf("tapCode:%d", e.Code))
	return "", errPinOther
}

func (tr *pinTracer) lens() lens.Lens[pinState, int] {
	return lens.MakeLens(
		func(s pinState) int { tr.add(fmt.Sprintf("get:%d", s.X)); return s.X },
		func(s pinState, x int) pinState { tr.add(fmt.Sprintf("set:%d", x)); s.X = x; return s },
	)
}

func (tr *pinTracer) inc(x int) int {
	tr.add(fmt.Sprintf("inc:%d", x))
	return x + 1
}

type pinResult[A any] struct {
	a   A
	err error
	log []string
}

// pinOp runs the operator built by mk on in with a fresh tracer.
func pinOp[A, B any](mk func(*pinTracer) R.Operator[A, B], a A, err error) pinResult[B] {
	tr := &pinTracer{}
	b, berr := mk(tr)(a, err)
	return pinResult[B]{b, berr, tr.log}
}

func pinBoth[A, B any](t *testing.T, name string, a A, err error, fused, generic func(*pinTracer) R.Operator[A, B]) {
	t.Helper()
	assert.Equal(t, pinOp(generic, a, err), pinOp(fused, a, err), "%s(%v, %v)", name, a, err)
}

func TestFusedLaws_Catch(t *testing.T) {
	for _, in := range pinInputs {
		pinBoth(t, "CatchAs", in.a, in.err,
			func(tr *pinTracer) R.Operator[int, int] { return R.CatchAs(tr.recoverCode) },
			func(tr *pinTracer) R.Operator[int, int] {
				return R.OrElse(catch.OnMatchI(catch.ErrorAs[*pinCodeError], tr.recoverCode))
			})
		pinBoth(t, "CatchIs", in.a, in.err,
			func(tr *pinTracer) R.Operator[int, int] { return R.CatchIs(errPin, tr.recoverErr) },
			func(tr *pinTracer) R.Operator[int, int] {
				return R.OrElse(catch.OnMatchI(catch.ErrorIs(errPin), tr.recoverErr))
			})
		pinBoth(t, "MapErrorAs", in.a, in.err,
			func(tr *pinTracer) R.Operator[int, int] { return R.MapErrorAs[*pinCodeError, int](tr.mapCode) },
			func(tr *pinTracer) R.Operator[int, int] { return catch.MapErrorAs(R.MapLeft[int], tr.mapCode) })
		pinBoth(t, "TapErrorAs", in.a, in.err,
			func(tr *pinTracer) R.Operator[int, int] { return R.TapErrorAs[*pinCodeError, int](tr.tapCode) },
			func(tr *pinTracer) R.Operator[int, int] {
				return R.TapLeft[int](catch.OnMatchI(catch.ErrorAs[*pinCodeError], tr.tapCode))
			})
	}
}

func TestFusedLaws_LetL(t *testing.T) {
	for _, in := range []struct {
		s   pinState
		err error
	}{{pinState{X: 1, Y: "a"}, nil}, {pinState{X: 2}, errPin}} {
		pinBoth(t, "LetL", in.s, in.err,
			func(tr *pinTracer) R.Operator[pinState, pinState] { return R.LetL(tr.lens(), tr.inc) },
			func(tr *pinTracer) R.Operator[pinState, pinState] {
				l, f := tr.lens(), tr.inc
				mod := L.LensModify[pinState](f)(l)
				return func(s pinState, err error) (pinState, error) {
					if err != nil {
						return R.Left[pinState](err)
					}
					return R.Of(mod(s))
				}
			})
	}
}

// pinTraverseRecord is the body of TraverseRecordWithIndexG before the result
// map was pre-sized.
func pinTraverseRecord[K comparable, A, B any](f func(K, A) (B, error)) R.Kleisli[map[K]A, map[K]B] {
	return func(ga map[K]A) (map[K]B, error) {
		bs := make(map[K]B)
		for k, a := range ga {
			b, err := f(k, a)
			if err != nil {
				return R.Left[map[K]B](err)
			}
			bs[k] = b
		}
		return R.Of(bs)
	}
}

func TestFusedLaws_TraverseRecord(t *testing.T) {
	k := func(a int) (string, error) {
		if a < 0 {
			return "", errPin
		}
		return fmt.Sprint(a), nil
	}
	ik := func(key string, a int) (string, error) { return k(a) }
	for _, in := range []map[string]int{nil, {}, {"a": 1}, {"a": 1, "b": 2, "c": 3}, {"a": 1, "b": -1}} {
		wb, werr := pinTraverseRecord(ik)(in)
		b, err := R.TraverseRecord[string](k)(in)
		assert.Equal(t, wb, b, "TraverseRecord(%v)", in)
		assert.Equal(t, werr, err, "TraverseRecord(%v)", in)
		b, err = R.TraverseRecordWithIndex(ik)(in)
		assert.Equal(t, wb, b, "TraverseRecordWithIndex(%v)", in)
		assert.Equal(t, werr, err, "TraverseRecordWithIndex(%v)", in)
	}
}
