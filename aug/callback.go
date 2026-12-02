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

package aug

// Callback-style traversals in the style of google/btree. Each walks the
// tree directly, like All, and stops when fn returns false. The Map must not
// be written during the traversal.

// Ascend calls fn for every entry in ascending key order.
func (t *Map[K, V, A]) Ascend(fn func(K, V) bool) {
	if t.root != nil {
		t.root.ascend(fn)
	}
}

// AscendFrom calls fn for every entry with key >= ge, in ascending order.
func (t *Map[K, V, A]) AscendFrom(ge K, fn func(K, V) bool) {
	if t.root != nil {
		t.root.ascendRange(&t.cfg, &ge, nil, fn)
	}
}

// AscendRange calls fn for every entry with ge <= key < lt, in ascending
// order.
func (t *Map[K, V, A]) AscendRange(ge, lt K, fn func(K, V) bool) {
	if t.root != nil && t.cfg.cmp(ge, lt) < 0 {
		t.root.ascendRange(&t.cfg, &ge, &lt, fn)
	}
}

// Descend calls fn for every entry in descending key order.
func (t *Map[K, V, A]) Descend(fn func(K, V) bool) {
	if t.root != nil {
		t.root.descend(fn)
	}
}

// DescendFrom calls fn for every entry with key <= le, in descending order.
func (t *Map[K, V, A]) DescendFrom(le K, fn func(K, V) bool) {
	if t.root != nil {
		t.root.descendRange(&t.cfg, &le, nil, fn)
	}
}

// DescendRange calls fn for every entry with gt < key <= le, in descending
// order.
func (t *Map[K, V, A]) DescendRange(le, gt K, fn func(K, V) bool) {
	if t.root != nil && t.cfg.cmp(gt, le) < 0 {
		t.root.descendRange(&t.cfg, &le, &gt, fn)
	}
}

// descendRange yields the entries of the subtree with keys in (gt, le] in
// descending order, where a nil bound is unconstrained. It returns false
// only when yield asked to stop.
func (n *Node[K, V, A]) descendRange(c *config[K, V, A], le, gt *K, yield func(K, V) bool) bool {
	if le == nil && gt == nil {
		return n.descend(yield)
	}
	leaf := n.IsLeaf()
	// j is the number of keys <= le.
	j := len(n.keys)
	if le != nil {
		i, found := n.find(c, *le)
		j = i
		if found {
			j++
		} else if !leaf && !n.children[i].descendRange(c, le, gt, yield) {
			// children[i] straddles le.
			return false
		}
	} else if !leaf && !n.children[j].descendRange(c, nil, gt, yield) {
		return false
	}
	for k := j - 1; k >= 0; k-- {
		if gt != nil && c.cmp(n.keys[k], *gt) <= 0 {
			return true
		}
		if !yield(n.keys[k], n.values[k]) {
			return false
		}
		if !leaf && !n.children[k].descendRange(c, nil, gt, yield) {
			return false
		}
	}
	return true
}
