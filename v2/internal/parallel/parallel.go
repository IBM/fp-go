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

// Package parallel contains the parallel core shared by the applicative
// operations of the IO based stacks.
package parallel

import "sync"

// result holds the value computed by the goroutine started by Run.
type result[B any] struct {
	wg sync.WaitGroup
	b  B
}

func (p *result[B]) run(second func() B) {
	defer p.wg.Done()
	p.b = second()
}

// Run executes second on a new goroutine and first on the calling one and
// returns both results once both have finished.
//
// Type Parameters:
//   - A: Result type of first
//   - B: Result type of second
//
// Parameters:
//   - first: The computation executed on the calling goroutine
//   - second: The computation executed on a new goroutine
//
// Returns:
//   - A: The result of first
//   - B: The result of second
func Run[A, B any](first func() A, second func() B) (A, B) {
	// one heap object instead of a channel: a buffered channel costs an extra
	// allocation, an unbuffered one leaks the goroutine if first panics
	p := new(result[B])
	p.wg.Add(1)
	go p.run(second)
	a := first()
	p.wg.Wait()
	return a, p.b
}
