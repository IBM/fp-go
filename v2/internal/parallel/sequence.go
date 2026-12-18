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

package parallel

import (
	"sync"
	"sync/atomic"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/option"
)

// The functions in this file replace the parallel Ap fold that the traversals
// of the IO based stacks used to build (one Map and one Ap closure, one
// goroutine and one result slot per element, plus append growth). They keep
// its semantics: every element runs on its own goroutine, all of them run even
// if one fails, the results keep the input order, the leftmost failure wins
// and an empty input yields a nil slice.
//
// All goroutines of a run start from one shared method value and claim the
// index of their element from an atomic counter, so a run costs one state
// object, one method value and the result slice, not one closure per element.

type seqState[B any] struct {
	wg   sync.WaitGroup
	next atomic.Int64
	fs   []func() B
	out  []B
}

func (st *seqState[B]) run() {
	defer st.wg.Done()
	i := st.next.Add(1) - 1
	st.out[i] = st.fs[i]()
}

// Sequence runs every computation on its own goroutine and collects the
// results in input order.
//
// Type Parameters:
//   - B: Result type of the computations
//
// Parameters:
//   - fs: The computations to run
//
// Returns:
//   - []B: The results in input order, nil for an empty input
func Sequence[B any](fs []func() B) []B {
	if len(fs) == 0 {
		return nil
	}
	st := &seqState[B]{fs: fs, out: make([]B, len(fs))}
	st.wg.Add(len(fs))
	run := st.run
	for range fs {
		go run()
	}
	st.wg.Wait()
	return st.out
}

type seqEitherState[E, B any] struct {
	wg sync.WaitGroup
	mu sync.Mutex
	// left is the index of the leftmost Left seen so far, len(out) if none
	left int
	e    E
	next atomic.Int64
	fs   []func() either.Either[E, B]
	out  []B
}

func (st *seqEitherState[E, B]) run() {
	defer st.wg.Done()
	i := int(st.next.Add(1) - 1)
	eb := st.fs[i]()
	b, e := either.Unwrap(eb)
	if either.IsLeft(eb) {
		st.mu.Lock()
		if i < st.left {
			st.left, st.e = i, e
		}
		st.mu.Unlock()
		return
	}
	st.out[i] = b
}

// SequenceEither runs every computation on its own goroutine and collects the
// Right values in input order. If any computation yields a Left, the Left of
// the leftmost one is returned. All computations run in either case.
//
// Type Parameters:
//   - E: Error type
//   - B: Value type
//
// Parameters:
//   - fs: The computations to run
//
// Returns:
//   - Either[E, []B]: The values in input order (nil for an empty input) or the leftmost Left
func SequenceEither[E, B any](fs []func() either.Either[E, B]) either.Either[E, []B] {
	if len(fs) == 0 {
		return either.Right[E, []B](nil)
	}
	st := &seqEitherState[E, B]{fs: fs, out: make([]B, len(fs)), left: len(fs)}
	st.wg.Add(len(fs))
	run := st.run
	for range fs {
		go run()
	}
	st.wg.Wait()
	if st.left < len(fs) {
		return either.Left[[]B](st.e)
	}
	return either.Right[E](st.out)
}

type seqOptionState[B any] struct {
	wg   sync.WaitGroup
	mu   sync.Mutex
	none bool
	next atomic.Int64
	fs   []func() option.Option[B]
	out  []B
}

func (st *seqOptionState[B]) run() {
	defer st.wg.Done()
	i := st.next.Add(1) - 1
	b, ok := option.Unwrap(st.fs[i]())
	if !ok {
		st.mu.Lock()
		st.none = true
		st.mu.Unlock()
		return
	}
	st.out[i] = b
}

// SequenceOption runs every computation on its own goroutine and collects the
// values in input order. If any computation yields None, the result is None.
// All computations run in either case.
//
// Type Parameters:
//   - B: Value type
//
// Parameters:
//   - fs: The computations to run
//
// Returns:
//   - Option[[]B]: The values in input order (nil for an empty input) or None
func SequenceOption[B any](fs []func() option.Option[B]) option.Option[[]B] {
	if len(fs) == 0 {
		return option.Some[[]B](nil)
	}
	st := &seqOptionState[B]{fs: fs, out: make([]B, len(fs))}
	st.wg.Add(len(fs))
	run := st.run
	for range fs {
		go run()
	}
	st.wg.Wait()
	if st.none {
		return option.None[[]B]()
	}
	return option.Some(st.out)
}
