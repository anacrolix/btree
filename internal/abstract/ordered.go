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

package abstract

import "cmp"

// MakeOrderedMap constructs a new Map whose keys are ordered by cmp.Compare.
//
// It behaves exactly like MakeMap(cmp.Compare[K], up), but searches within a
// node using the key type's native ordering instead of calling a comparison
// function for every probe.
func MakeOrderedMap[K cmp.Ordered, V, A any](up Updater[K, V, A]) Map[K, V, A] {
	m := MakeMap(cmp.Compare[K], up)
	m.cfg.search = findOrdered[K, V, A]
	return m
}

// findOrdered is the search used by MakeOrderedMap. It finds the first key
// that is not less than item, then checks that key for equality.
//
// cmp.Less is used rather than < so that floating-point NaNs order the same
// way cmp.Compare orders them. For every other key type the NaN checks
// compile away.
func findOrdered[K cmp.Ordered, V, A any](n *Node[K, V, A], item K) (index int, found bool) {
	keys := n.keys[:n.count]
	i, j := 0, len(keys)
	for i < j {
		h := int(uint(i+j) >> 1) // avoid overflow when computing h
		// i ≤ h < j
		if cmp.Less(keys[h], item) {
			i = h + 1
		} else {
			j = h
		}
	}
	return i, i < len(keys) && !cmp.Less(item, keys[i])
}
