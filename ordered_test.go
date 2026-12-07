// Copyright 2021 Andrew Werner.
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

package btree

import (
	"cmp"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"testing"
)

type namedInt int32

// TestOrderedMatchesCompare drives a MakeOrderedMap and a
// MakeMap(cmp.Compare) with the same random operations and requires that
// every result agrees. Keys are drawn from a small domain so that inserts,
// overwrites, hits and misses all occur.
func TestOrderedMatchesCompare(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		testOrderedMatchesCompare(t, func(r *rand.Rand) int { return r.Intn(3000) - 1500 })
	})
	t.Run("uint8", func(t *testing.T) {
		testOrderedMatchesCompare(t, func(r *rand.Rand) uint8 { return uint8(r.Intn(256)) })
	})
	t.Run("named", func(t *testing.T) {
		testOrderedMatchesCompare(t, func(r *rand.Rand) namedInt { return namedInt(r.Intn(3000)) })
	})
	t.Run("string", func(t *testing.T) {
		testOrderedMatchesCompare(t, func(r *rand.Rand) string { return strconv.Itoa(r.Intn(3000)) })
	})
	// NaN is unordered under <, but cmp.Compare sorts it before everything
	// else and equal to itself. The ordered map must do the same.
	t.Run("float64", func(t *testing.T) {
		testOrderedMatchesCompare(t, func(r *rand.Rand) float64 {
			switch r.Intn(20) {
			case 0:
				return math.NaN()
			case 1:
				return math.Inf(1)
			case 2:
				return math.Inf(-1)
			case 3:
				return math.Copysign(0, -1)
			}
			return float64(r.Intn(3000)) / 4
		})
	})
}

func testOrderedMatchesCompare[K cmp.Ordered](t *testing.T, gen func(*rand.Rand) K) {
	r := rand.New(rand.NewSource(1))
	ord := MakeOrderedMap[K, int]()
	ref := MakeMap[K, int](cmp.Compare[K])

	// same reports whether two keys are the same key under cmp.Compare, which
	// unlike == holds for NaN.
	same := func(a, b K) bool { return cmp.Compare(a, b) == 0 }

	collect := func(walk func(fn func(K, int) bool)) (ks []K, vs []int) {
		walk(func(k K, v int) bool {
			ks = append(ks, k)
			vs = append(vs, v)
			return true
		})
		return ks, vs
	}
	requireSameWalk := func(what string, a, b func(fn func(K, int) bool)) {
		t.Helper()
		ak, av := collect(a)
		bk, bv := collect(b)
		if len(ak) != len(bk) {
			t.Fatalf("%s: lengths differ: ordered %d, compare %d", what, len(ak), len(bk))
		}
		for i := range ak {
			if !same(ak[i], bk[i]) || av[i] != bv[i] {
				t.Fatalf("%s: item %d differs: ordered %v:%v, compare %v:%v",
					what, i, ak[i], av[i], bk[i], bv[i])
			}
		}
	}
	requireSameIter := func(what string, a, b *MapIterator[K, int]) {
		t.Helper()
		if a.Valid() != b.Valid() {
			t.Fatalf("%s: validity differs: ordered %v, compare %v", what, a.Valid(), b.Valid())
		}
		if a.Valid() && (!same(a.Cur(), b.Cur()) || a.Value() != b.Value()) {
			t.Fatalf("%s: position differs: ordered %v:%v, compare %v:%v",
				what, a.Cur(), a.Value(), b.Cur(), b.Value())
		}
	}

	const steps = 60_000
	for step := range steps {
		k := gen(r)
		what := fmt.Sprintf("step %d key %v", step, k)
		switch op := r.Intn(100); {
		case op < 45:
			ok1, ov1, o1 := ord.Upsert(k, step)
			ok2, ov2, o2 := ref.Upsert(k, step)
			if o1 != o2 || ov1 != ov2 || (o1 && !same(ok1, ok2)) {
				t.Fatalf("%s: Upsert differs: ordered (%v,%v,%v), compare (%v,%v,%v)",
					what, ok1, ov1, o1, ok2, ov2, o2)
			}
		case op < 70:
			ok1, ov1, o1 := ord.Delete(k)
			ok2, ov2, o2 := ref.Delete(k)
			if o1 != o2 || ov1 != ov2 || (o1 && !same(ok1, ok2)) {
				t.Fatalf("%s: Delete differs: ordered (%v,%v,%v), compare (%v,%v,%v)",
					what, ok1, ov1, o1, ok2, ov2, o2)
			}
		case op < 85:
			v1, o1 := ord.Get(k)
			v2, o2 := ref.Get(k)
			if o1 != o2 || v1 != v2 {
				t.Fatalf("%s: Get differs: ordered (%v,%v), compare (%v,%v)", what, v1, o1, v2, o2)
			}
		case op < 90:
			a, b := ord.Iterator(), ref.Iterator()
			a.SeekGE(k)
			b.SeekGE(k)
			requireSameIter(what+" SeekGE", &a, &b)
			// Stepping an iterator that is not Valid is not supported.
			if a.Valid() {
				a.Next()
				b.Next()
				requireSameIter(what+" SeekGE+Next", &a, &b)
			}
		case op < 95:
			a, b := ord.Iterator(), ref.Iterator()
			a.SeekLT(k)
			b.SeekLT(k)
			requireSameIter(what+" SeekLT", &a, &b)
			// Stepping an iterator that is not Valid is not supported.
			if a.Valid() {
				a.Prev()
				b.Prev()
				requireSameIter(what+" SeekLT+Prev", &a, &b)
			}
		default:
			k2 := gen(r)
			lo, hi := k, k2
			if cmp.Compare(lo, hi) > 0 {
				lo, hi = hi, lo
			}
			requireSameWalk(what+" AscendFrom",
				func(fn func(K, int) bool) { ord.AscendFrom(k, fn) },
				func(fn func(K, int) bool) { ref.AscendFrom(k, fn) })
			requireSameWalk(what+" DescendFrom",
				func(fn func(K, int) bool) { ord.DescendFrom(k, fn) },
				func(fn func(K, int) bool) { ref.DescendFrom(k, fn) })
			requireSameWalk(what+" AscendRange",
				func(fn func(K, int) bool) { ord.AscendRange(lo, hi, fn) },
				func(fn func(K, int) bool) { ref.AscendRange(lo, hi, fn) })
			requireSameWalk(what+" DescendRange",
				func(fn func(K, int) bool) { ord.DescendRange(hi, lo, fn) },
				func(fn func(K, int) bool) { ref.DescendRange(hi, lo, fn) })
		}
		if ord.Len() != ref.Len() {
			t.Fatalf("%s: Len differs: ordered %d, compare %d", what, ord.Len(), ref.Len())
		}
		// Occasionally continue on clones, so the fast path is exercised on
		// trees that share nodes copy-on-write.
		if step%5000 == 4999 {
			requireSameWalk(what+" full scan", ord.Ascend, ref.Ascend)
			ord, ref = ord.Clone(), ref.Clone()
		}
	}
	requireSameWalk("final scan", ord.Ascend, ref.Ascend)
}

func TestOrderedSet(t *testing.T) {
	s := MakeOrderedSet[string]()
	for _, k := range []string{"pear", "apple", "fig", "apple"} {
		s.Upsert(k)
	}
	if s.Len() != 3 {
		t.Fatalf("expected 3 items, got %d", s.Len())
	}
	var got []string
	s.Ascend(func(k string) bool { got = append(got, k); return true })
	want := []string{"apple", "fig", "pear"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
	if !s.Delete("fig") || s.Delete("fig") {
		t.Fatal("Delete should succeed once")
	}
}
