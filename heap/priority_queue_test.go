package heap

import (
	"container/heap"
	"testing"

	"github.com/domonda/go-pretty"
)

func TestPriorityQueue(t *testing.T) {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)

	// Insert items using heap.Push (do not call pq.Push directly).
	heap.Push(&pq, &Item{Value: "low priority task", Priority: 10})
	urgent := &Item{Value: "urgent task", Priority: 1}
	heap.Push(&pq, urgent)
	heap.Push(&pq, &Item{Value: "medium task", Priority: 5})

	// Update an existing item's priority.
	pq.Update(urgent, "super urgent task", 0)
	result := pretty.Sprint(pq)
	t.Logf("%v", result)
	// Pop items in priority order using heap.Pop.
	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
		t.Logf("%d: %s\n", item.Priority, item.Value)
	}
}
