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

package generic_test

import (
	"testing"
	"time"

	"github.com/IBM/fp-go/v2/io"
	R "github.com/IBM/fp-go/v2/retry"
	G "github.com/IBM/fp-go/v2/retry/generic"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

// recorder instantiates Retrying for IO with a fake delay that records the requested
// durations instead of sleeping, so the tests are deterministic and fast.
type recorder struct {
	delays   []time.Duration
	statuses []R.RetryStatus
	runs     int
}

func (r *recorder) delay(d time.Duration) func(io.IO[R.RetryStatus]) io.IO[R.RetryStatus] {
	return func(ma io.IO[R.RetryStatus]) io.IO[R.RetryStatus] {
		return func() R.RetryStatus {
			r.delays = append(r.delays, d)
			return ma()
		}
	}
}

// action returns the result of results[i] for the i-th run, and the last one afterwards
func (r *recorder) action(results ...int) func(R.RetryStatus) io.IO[int] {
	return func(status R.RetryStatus) io.IO[int] {
		return func() int {
			r.statuses = append(r.statuses, status)
			r.runs++
			return results[min(r.runs, len(results))-1]
		}
	}
}

func (r *recorder) retrying(policy R.RetryPolicy, action func(R.RetryStatus) io.IO[int], check func(int) bool) io.IO[int] {
	return G.Retrying(
		io.Chain[int, tailrec.Trampoline[R.RetryStatus, int]],
		io.Map[R.RetryStatus, tailrec.Trampoline[R.RetryStatus, int]],
		io.Of[tailrec.Trampoline[R.RetryStatus, int]],
		io.Of[R.RetryStatus],
		r.delay,
		io.TailRec,
		policy,
		action,
		check,
	)
}

func isNegative(n int) bool { return n < 0 }

func TestRetrying_Success(t *testing.T) {
	t.Run("first result accepted runs the action once without delay", func(t *testing.T) {
		r := &recorder{}
		res := r.retrying(R.LimitRetries(5), r.action(1), isNegative)
		assert.Equal(t, 1, res())
		assert.Equal(t, 1, r.runs)
		assert.Empty(t, r.delays)
		assert.Equal(t, []R.RetryStatus{R.DefaultRetryStatus}, r.statuses)
	})

	t.Run("stops at the first accepted result", func(t *testing.T) {
		r := &recorder{}
		policy := R.Monoid.Concat(R.LimitRetries(10), R.ConstantDelay(5*time.Millisecond))
		res := r.retrying(policy, r.action(-1, -2, 3, -4), isNegative)
		assert.Equal(t, 3, res())
		assert.Equal(t, 3, r.runs)
		assert.Equal(t, []time.Duration{5 * time.Millisecond, 5 * time.Millisecond}, r.delays)
	})
}

func TestRetrying_Failure(t *testing.T) {
	t.Run("exhausted policy returns the last result after n+1 runs", func(t *testing.T) {
		for n := range uint(5) {
			r := &recorder{}
			policy := R.Monoid.Concat(R.LimitRetries(n), R.ExponentialBackoff(time.Millisecond))
			res := r.retrying(policy, r.action(-1, -2, -3, -4, -5, -6), isNegative)
			assert.Equal(t, -int(n)-1, res())
			assert.Equal(t, int(n)+1, r.runs)
			assert.Len(t, r.delays, int(n))
			for i, d := range r.delays {
				assert.Equal(t, time.Millisecond<<i, d)
			}
			// the action sees the status produced by the policy
			for i, s := range r.statuses {
				assert.Equal(t, uint(i), s.IterNumber)
				if i > 0 {
					assert.Equal(t, r.statuses[i-1].CumulativeDelay+r.delays[i-1], s.CumulativeDelay)
				}
			}
		}
	})
}

func TestRetrying_EdgeCases(t *testing.T) {
	t.Run("construction runs no effect", func(t *testing.T) {
		r := &recorder{}
		res := r.retrying(R.LimitRetries(3), r.action(-1), isNegative)
		assert.Equal(t, 0, r.runs)
		assert.Empty(t, r.delays)
		assert.Equal(t, -1, res())
		assert.Equal(t, 4, r.runs)
	})

	t.Run("each run of the result re-executes the retry loop", func(t *testing.T) {
		r := &recorder{}
		res := r.retrying(R.LimitRetries(1), r.action(-1), isNegative)
		res()
		res()
		assert.Equal(t, 4, r.runs)
		assert.Len(t, r.delays, 2)
	})

	t.Run("deep retry chains are stack safe", func(t *testing.T) {
		r := &recorder{}
		res := r.retrying(R.LimitRetries(20000), r.action(-1), isNegative)
		assert.Equal(t, -1, res())
		assert.Equal(t, 20001, r.runs)
	})
}
