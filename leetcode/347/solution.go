package solution

import "container/heap"

func topKFrequent(nums []int, k int) []int {
	numberOfOccurences := make(map[int]int)
	for _, x := range nums {
		numberOfOccurences[x]++
	}

	topK := Heap{}

	for key, v := range numberOfOccurences {
		heap.Push(&topK, HeapElement{
			Num:        key,
			Occurences: v,
		})
	}

	result := make([]int, 0, k)
	for i := 0; i < k; i++ {
		elem := heap.Pop(&topK).(HeapElement)
		result = append(result, elem.Num)
	}

	return result
}

type Heap []HeapElement

func (h Heap) Len() int {
	return len(h)
}

func (h Heap) Less(i, j int) bool {
	return h[i].Occurences > h[j].Occurences
}

func (h Heap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *Heap) Push(x any) { *h = append(*h, x.(HeapElement)) }

func (h *Heap) Pop() any {
	old := *h
	tmp := old[len(old)-1]
	*h = old[0 : len(old)-1]
	return tmp
}

type HeapElement struct {
	Num        int
	Occurences int
}
