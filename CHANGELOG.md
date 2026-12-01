# Changelog

All notable changes to [anacrolix/btree](https://github.com/anacrolix/btree) are documented in this file.

## [v0.2.0] - 2026-12-02

Adds callback-based traversal to `Map` and `Set`, makes `Get` about a third faster, and fixes
cloned trees losing their values.

Changes:

- Fix `Clone`d trees: cloned nodes copied keys but not values, so values read back as zero after
  a clone (`8a04328`)
- Add `Ascend`, `AscendFrom`, `AscendRange`, `Descend`, `DescendFrom`, `DescendRange`, `Min` and
  `Max` to `Map`, and `Ascend`, `Min` and `Max` to `Set`. They walk the tree directly, without
  allocating an iterator (`22e04f0`)
- `Get` walks the tree directly instead of seeking an iterator: about 36% faster (geomean) across
  tree sizes (`5c97040`)
- Reclaimed nodes clear only their used slots, saving up to about 1 KB of writes per node
  (`8a04328`)
- More tests, ported from google/btree and inspired by tidwall/btree (`6f8243d`, `89e944b`)
- A separate `bench` module compares this package with google/btree, tidwall/btree and
  ajwerner/btree, including erigon's usage patterns; results are in the README (`2a4456f`,
  `610de1b`, `3ab566b`, `2835f54`, `b7559e1`, `e688941`, `a230420`, `1876032`)
