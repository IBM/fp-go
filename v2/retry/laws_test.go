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

package retry

import (
	"testing"
	"time"

	A "github.com/IBM/fp-go/v2/array"
	EQ "github.com/IBM/fp-go/v2/eq"
	M "github.com/IBM/fp-go/v2/monoid"
	MT "github.com/IBM/fp-go/v2/monoid/testing"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

// sampleStatuses is the set of retry states used to compare policies pointwise
var sampleStatuses = A.MakeBy(12, func(i int) RetryStatus {
	return RetryStatus{
		IterNumber:      uint(i),
		CumulativeDelay: time.Duration(i) * time.Second,
		PreviousDelay:   O.FromPredicate(func(d time.Duration) bool { return i > 0 })(time.Duration(i) * time.Millisecond),
	}
})

// samplePolicies is the set of policies used to test the laws of Monoid
func samplePolicies() []RetryPolicy {
	return []RetryPolicy{
		Monoid.Empty(),
		LimitRetries(0),
		LimitRetries(3),
		ConstantDelay(250 * time.Millisecond),
		ExponentialBackoff(10 * time.Millisecond),
		CapDelay(50*time.Millisecond, ExponentialBackoff(10*time.Millisecond)),
		Always(O.Some(time.Second)),
		Always(O.None[time.Duration]()),
	}
}

// tabulate evaluates a policy at all sample statuses, which turns a policy into a
// comparable value
func tabulate(p RetryPolicy) []Option[time.Duration] {
	return A.Map(p)(sampleStatuses)
}

// monoidAt observes Monoid at a single status: it combines constant policies and
// evaluates the result at s. Since Monoid is a function monoid, its laws hold exactly
// if the laws of monoidAt hold for every status.
func monoidAt(s RetryStatus) M.Monoid[Option[time.Duration]] {
	return M.MakeMonoid(
		func(x, y Option[time.Duration]) Option[time.Duration] {
			return Monoid.Concat(Always(x), Always(y))(s)
		},
		Monoid.Empty()(s),
	)
}

func TestMonoid_Laws(t *testing.T) {
	t.Run("identity and associativity hold pointwise", func(t *testing.T) {
		policies := samplePolicies()
		empty := Monoid.Empty()
		for _, p := range policies {
			assert.Equal(t, tabulate(p), tabulate(Monoid.Concat(p, empty)), "right identity")
			assert.Equal(t, tabulate(p), tabulate(Monoid.Concat(empty, p)), "left identity")
		}
		for _, a := range policies {
			for _, b := range policies {
				for _, c := range policies {
					assert.Equal(t,
						tabulate(Monoid.Concat(Monoid.Concat(a, b), c)),
						tabulate(Monoid.Concat(a, Monoid.Concat(b, c))),
						"associativity",
					)
				}
			}
		}
	})

	t.Run("monoid/testing laws at every sample status", func(t *testing.T) {
		data := []Option[time.Duration]{
			O.None[time.Duration](),
			O.Some(time.Duration(0)),
			O.Some(time.Millisecond),
			O.Some(time.Second),
			O.Some(time.Hour),
		}
		for _, s := range sampleStatuses {
			assert.True(t, MT.AssertLaws(t, monoidAt(s))(data))
		}
	})
}

func TestMonoid_Success(t *testing.T) {
	t.Run("empty always retries immediately", func(t *testing.T) {
		for _, s := range sampleStatuses {
			assert.Equal(t, O.Some(time.Duration(0)), Monoid.Empty()(s))
		}
	})

	t.Run("concat takes the larger delay", func(t *testing.T) {
		p := Monoid.Concat(ConstantDelay(time.Second), ExponentialBackoff(100*time.Millisecond))
		assert.Equal(t, O.Some(time.Second), p(RetryStatus{IterNumber: 0}))
		assert.Equal(t, O.Some(1600*time.Millisecond), p(RetryStatus{IterNumber: 4}))
	})

	t.Run("M.ConcatAll of policies is the same as Monoid.Concat", func(t *testing.T) {
		a, b := LimitRetries(2), ConstantDelay(time.Second)
		assert.Equal(t, tabulate(Monoid.Concat(a, b)), tabulate(M.ConcatAll(Monoid)([]RetryPolicy{a, b})))
	})
}

func TestMonoid_Failure(t *testing.T) {
	t.Run("None on either side wins", func(t *testing.T) {
		stop := LimitRetries(0)
		cont := ConstantDelay(time.Second)
		for _, s := range sampleStatuses {
			assert.Equal(t, O.None[time.Duration](), Monoid.Concat(stop, cont)(s))
			assert.Equal(t, O.None[time.Duration](), Monoid.Concat(cont, stop)(s))
		}
	})
}

func TestLimitRetries_Invariants(t *testing.T) {
	for n := range uint(6) {
		policy := LimitRetries(n)
		for _, s := range sampleStatuses {
			if s.IterNumber < n {
				assert.Equal(t, O.Some(time.Duration(0)), policy(s))
			} else {
				assert.Equal(t, O.None[time.Duration](), policy(s))
			}
		}
	}
}

func TestCapDelay_Invariants(t *testing.T) {
	maxDelay := 75 * time.Millisecond
	for _, p := range samplePolicies() {
		capped := CapDelay(maxDelay, p)
		for _, s := range sampleStatuses {
			assert.Equal(t, O.Map(func(d time.Duration) time.Duration { return min(d, maxDelay) })(p(s)), capped(s))
		}
	}

	t.Run("cap is idempotent", func(t *testing.T) {
		p := CapDelay(maxDelay, ExponentialBackoff(time.Millisecond))
		assert.Equal(t, tabulate(p), tabulate(CapDelay(maxDelay, p)))
	})

	t.Run("a larger cap has no effect on a smaller one", func(t *testing.T) {
		p := CapDelay(maxDelay, ExponentialBackoff(time.Millisecond))
		assert.Equal(t, tabulate(p), tabulate(CapDelay(time.Hour, p)))
	})
}

func TestExponentialBackoff_Invariants(t *testing.T) {
	policy := ExponentialBackoff(3 * time.Millisecond)
	for _, s := range sampleStatuses {
		assert.Equal(t, O.Some(3*time.Millisecond*time.Duration(uint(1)<<s.IterNumber)), policy(s))
	}
}

func TestAlways_Success(t *testing.T) {
	for _, s := range sampleStatuses {
		assert.True(t, Always(true)(s))
		assert.False(t, Always(false)(s))
		assert.Equal(t, "x", Always("x")(s))
	}
}

func TestApplyPolicy_Invariants(t *testing.T) {
	for _, p := range samplePolicies() {
		for _, s := range sampleStatuses {
			next := ApplyPolicy(p, s)
			delay := p(s)
			assert.Equal(t, s.IterNumber+1, next.IterNumber)
			assert.Equal(t, delay, next.PreviousDelay)
			assert.Equal(t, s.CumulativeDelay+O.GetOrElse(func() time.Duration { return 0 })(delay), next.CumulativeDelay)
		}
	}
}

func TestApplyPolicy_Integration(t *testing.T) {
	t.Run("limited policy stops after the documented number of retries", func(t *testing.T) {
		for n := range uint(5) {
			policy := Monoid.Concat(LimitRetries(n), ExponentialBackoff(time.Millisecond))
			status := DefaultRetryStatus
			retries := uint(0)
			for O.IsSome(policy(status)) {
				status = ApplyPolicy(policy, status)
				retries++
			}
			assert.Equal(t, n, retries)
			// 1 + 2 + 4 + ... = 2^n - 1
			assert.Equal(t, time.Duration((1<<n)-1)*time.Millisecond, status.CumulativeDelay)
		}
	})
}

func TestLenses_Laws(t *testing.T) {
	eqStatus := EQ.FromStrictEquals[RetryStatus]()
	for _, s := range sampleStatuses {
		LT.AssertLaws[RetryStatus](t, EQ.FromStrictEquals[uint](), eqStatus)(IterNumberLens)(s, 42)
		LT.AssertLaws[RetryStatus](t, EQ.FromStrictEquals[time.Duration](), eqStatus)(CumulativeDelayLens)(s, time.Minute)
		LT.AssertLaws[RetryStatus](t, EQ.FromStrictEquals[Option[time.Duration]](), eqStatus)(PreviousDelayLens)(s, O.Some(time.Hour))
		LT.AssertLaws[RetryStatus](t, EQ.FromStrictEquals[Option[time.Duration]](), eqStatus)(PreviousDelayLens)(s, O.None[time.Duration]())
		assert.Equal(t, s.IterNumber, IterNumber(s))
		assert.Equal(t, IterNumberLens.Get(s), IterNumber(s))
	}
}
