// Copyright 2026 Matt Joiner.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
// implied. See the License for the specific language governing
// permissions and limitations under the License.

package aug_test

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/anacrolix/btree/aug"
)

// TestCallbackTraversals checks every callback traversal against a sorted
// slice, across degrees and bounds that fall on, between and outside keys.
func TestCallbackTraversals(t *testing.T) {
	collect := func(f func(func(int, int) bool)) []int {
		var out []int
		f(func(k, v int) bool {
			if k != v {
				t.Fatalf("value %d for key %d", v, k)
			}
			out = append(out, k)
			return true
		})
		return out
	}
	filter := func(keys []int, keep func(int) bool) []int {
		var out []int
		for _, k := range keys {
			if keep(k) {
				out = append(out, k)
			}
		}
		return out
	}
	reversed := func(s []int) []int {
		s = slices.Clone(s)
		slices.Reverse(s)
		return s
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for _, degree := range []int{2, 3, 4, 16, 64} {
		for _, n := range []int{0, 1, 5, 100, 2000} {
			m := aug.New[int, int, struct{}](cmp.Compare[int], nil, aug.WithDegree(degree))
			if n%2 == 1 {
				// Exercise the < search used by NewOrdered too.
				m = aug.NewOrdered[int, int, struct{}](nil, aug.WithDegree(degree))
			}
			var keys []int
			for _, k := range rng.Perm(n * 2)[:n] {
				k *= 2 // leave gaps so bounds can fall between keys
				m.Upsert(k, k)
				keys = append(keys, k)
			}
			slices.Sort(keys)
			if got := collect(m.Ascend); !slices.Equal(got, keys) {
				t.Fatalf("degree %d n %d Ascend: got %v", degree, n, got)
			}
			if got := collect(m.Descend); !slices.Equal(got, reversed(keys)) {
				t.Fatalf("degree %d n %d Descend: got %v", degree, n, got)
			}
			for range 50 {
				a := rng.IntN(n*4+4) - 2
				b := rng.IntN(n*4+4) - 2
				check := func(name string, got, want []int) {
					t.Helper()
					if !slices.Equal(got, want) {
						t.Fatalf("degree %d n %d %s(%d, %d): got %v, want %v", degree, n, name, a, b, got, want)
					}
				}
				check("AscendFrom", collect(func(f func(int, int) bool) { m.AscendFrom(a, f) }),
					filter(keys, func(k int) bool { return k >= a }))
				check("AscendRange", collect(func(f func(int, int) bool) { m.AscendRange(a, b, f) }),
					filter(keys, func(k int) bool { return k >= a && k < b }))
				check("DescendFrom", collect(func(f func(int, int) bool) { m.DescendFrom(a, f) }),
					reversed(filter(keys, func(k int) bool { return k <= a })))
				check("DescendRange", collect(func(f func(int, int) bool) { m.DescendRange(a, b, f) }),
					reversed(filter(keys, func(k int) bool { return k <= a && k > b })))
			}
		}
	}
}

// TestCallbackTraversalsStop checks that each traversal stops as soon as fn
// returns false.
func TestCallbackTraversalsStop(t *testing.T) {
	m := aug.New[int, int, struct{}](cmp.Compare[int], nil, aug.WithDegree(2))
	for i := range 1000 {
		m.Upsert(i, i)
	}
	for name, f := range map[string]func(func(int, int) bool){
		"Ascend":       m.Ascend,
		"AscendFrom":   func(fn func(int, int) bool) { m.AscendFrom(100, fn) },
		"AscendRange":  func(fn func(int, int) bool) { m.AscendRange(100, 900, fn) },
		"Descend":      m.Descend,
		"DescendFrom":  func(fn func(int, int) bool) { m.DescendFrom(900, fn) },
		"DescendRange": func(fn func(int, int) bool) { m.DescendRange(900, 100, fn) },
	} {
		for stopAt := 1; stopAt < 300; stopAt += 37 {
			calls := 0
			f(func(int, int) bool {
				calls++
				return calls < stopAt
			})
			if calls != stopAt {
				t.Fatalf("%s: stopAt %d: fn called %d times", name, stopAt, calls)
			}
		}
	}
}
