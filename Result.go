package vdoc

import (
	"sort"
)

type Result struct {
	Document   *Document `json:"document"`
	Similarity float32   `json:"similarity"`
}

type results []Result

func (r results) Len() int {
	return len(r)
}

func (r results) Less(i, j int) bool {
	return r[i].Similarity > r[j].Similarity
}

func (r results) Swap(i, j int) {
	r[i], r[j] = r[j], r[i]
}

// Sort sorts the results in place by their similarity
// score in descending order.
func (r results) Sort() {
	sort.Sort(r)
}
