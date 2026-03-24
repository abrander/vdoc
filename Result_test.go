package vdoc

import (
	"testing"
)

func TestResultsLen(t *testing.T) {
	results := results{
		{Similarity: 0.9},
		{Similarity: 0.7},
		{Similarity: 0.5},
	}

	if results.Len() != 3 {
		t.Errorf("expected length 3, got %d", results.Len())
	}
}

func TestResultsLess(t *testing.T) {
	results := results{
		{Similarity: 0.5},
		{Similarity: 0.9},
	}

	if results.Less(0, 1) {
		t.Error("expected results[0].Similarity < results[1].Similarity to be true")
	}
}

func TestResultsSwap(t *testing.T) {
	results := results{
		{Similarity: 0.5},
		{Similarity: 0.9},
	}

	results.Swap(0, 1)

	if results[0].Similarity != 0.9 || results[1].Similarity != 0.5 {
		t.Error("expected elements to be swapped")
	}
}

func TestResultsSort(t *testing.T) {
	results := results{
		{Similarity: 0.3},
		{Similarity: 0.9},
		{Similarity: 0.1},
		{Similarity: 0.7},
	}

	results.Sort()

	expected := []float32{0.9, 0.7, 0.3, 0.1}
	for i, r := range results {
		if r.Similarity != expected[i] {
			t.Errorf("expected similarity %f at index %d, got %f", expected[i], i, r.Similarity)
		}
	}
}

func TestResultsSortEmpty(t *testing.T) {
	results := results{}
	results.Sort()

	if results.Len() != 0 {
		t.Error("expected empty results after sorting")
	}
}

func TestResultsSortSingle(t *testing.T) {
	results := results{{Similarity: 0.5}}
	results.Sort()

	if results.Len() != 1 || results[0].Similarity != 0.5 {
		t.Error("expected single result unchanged")
	}
}

func TestResultsSortAlreadySorted(t *testing.T) {
	results := results{
		{Similarity: 0.9},
		{Similarity: 0.7},
		{Similarity: 0.5},
	}

	results.Sort()

	expected := []float32{0.9, 0.7, 0.5}
	for i, r := range results {
		if r.Similarity != expected[i] {
			t.Errorf("expected similarity %f at index %d, got %f", expected[i], i, r.Similarity)
		}
	}
}

func TestResultsSortReverseSorted(t *testing.T) {
	results := results{
		{Similarity: 0.1},
		{Similarity: 0.3},
		{Similarity: 0.5},
	}

	results.Sort()

	expected := []float32{0.5, 0.3, 0.1}
	for i, r := range results {
		if r.Similarity != expected[i] {
			t.Errorf("expected similarity %f at index %d, got %f", expected[i], i, r.Similarity)
		}
	}
}
