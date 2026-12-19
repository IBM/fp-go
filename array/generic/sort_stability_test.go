package generic

import (
	"testing"

	O "github.com/IBM/fp-go/ord"
)

type stableItem struct {
	key int
	idx int
}

// SortByKey documents a stable sort: elements that compare equal under the
// extracted key must keep their input order.
func TestSortByKeyIsStable(t *testing.T) {
	items := make([]stableItem, 100)
	for i := range items {
		items[i] = stableItem{key: i % 3, idx: i}
	}

	sorted := SortByKey[[]stableItem](O.FromStrictCompare[int](), func(it stableItem) int { return it.key })(items)

	for i := 1; i < len(sorted); i++ {
		if sorted[i].key == sorted[i-1].key && sorted[i].idx < sorted[i-1].idx {
			t.Fatalf("unstable sort: key %d has idx %d before %d at positions %d,%d", sorted[i].key, sorted[i-1].idx, sorted[i].idx, i-1, i)
		}
	}
}
