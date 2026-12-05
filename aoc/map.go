package aoc

import (
	"maps"
	"slices"
)

type Map[K comparable, V any] map[K]V

func (m Map[K, V]) Keys() []K {
	return slices.Collect(maps.Keys(m))
}

func (m Map[K, V]) KeysSorted(sortFunc func(aKey, bKey K, aVal, bVal V) int) []K {
	keys := m.Keys()
	slices.SortFunc(keys,
		func(a, b K) int {
			return sortFunc(a, b, m[a], m[b])
		})

	return keys
}
