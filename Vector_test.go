package vdoc

import (
	"math"
	"testing"
)

func TestDot(t *testing.T) {
	v1 := []float32{1, 2, 3}
	v2 := []float32{4, 5, 6}

	expected := float32(32)
	result := dot(v1, v2)

	if result != expected {
		t.Errorf("Expected %f, got %f", expected, result)
	}
}

func TestCosineSimilarity(t *testing.T) {
	cases := []struct {
		v1       []float32
		v2       []float32
		expected float32
	}{
		{[]float32{1, 0, 0}, []float32{1, 0, 0}, 1},
		{[]float32{1, 0, 0}, []float32{0, 1, 0}, 0},
		{[]float32{1, 1, 0}, []float32{1, 1, 0}, 1},
		{[]float32{1, 1, 0}, []float32{-1, -1, 0}, -1},
	}

	for _, c := range cases {
		normalize(c.v2)

		v := NewVector(c.v1, "")
		result := v.cosineSimilarity(c.v2)

		if math.Abs(float64(result-c.expected)) > 1e-6 {
			t.Errorf("Expected %f, got %f", c.expected, result)
		}
	}
}

func TestCosineSimilarityZeroVector(t *testing.T) {
	v := &Vector{vector: []float32{0, 0, 0}}
	result := v.cosineSimilarity([]float32{1, 2, 3})

	if result != 0 {
		t.Errorf("Expected 0 for zero vector, got %f", result)
	}
}

func TestCosineSimilarityOtherZeroVector(t *testing.T) {
	v := &Vector{vector: []float32{1, 2, 3}}
	result := v.cosineSimilarity([]float32{0, 0, 0})

	if result != 0 {
		t.Errorf("Expected 0 for zero vector, got %f", result)
	}
}

func TestCosineSimilarityBothZeroVectors(t *testing.T) {
	v := &Vector{vector: []float32{0, 0, 0}}
	result := v.cosineSimilarity([]float32{0, 0, 0})

	if result != 0 {
		t.Errorf("Expected 0 for zero vectors, got %f", result)
	}
}

func TestCosineSimilarityDifferentLengths(t *testing.T) {
	v := &Vector{vector: []float32{1, 2, 3}}
	result := v.cosineSimilarity([]float32{1, 2})

	if result != 0 {
		t.Errorf("Expected 0 for different vector lengths, got %f", result)
	}
}

func TestVectorMarshal(t *testing.T) {
	v := &Vector{
		vector:     []float32{1, 2, 3},
		documentID: "doc1",
	}

	data := v.marshal()

	expectedLength := 4 + 3*4 + 4 // int32 length + 3 float32 values + DocumentID length
	if len(data) != expectedLength {
		t.Errorf("Expected marshaled data length %d, got %d", expectedLength, len(data))
	}
}

func TestVectorUnmarshal(t *testing.T) {
	v := &Vector{
		vector:     []float32{1, 2, 3},
		documentID: "doc1",
	}

	data := v.marshal()

	var v2 Vector
	err := v2.unmarshal(data)
	if err != nil {
		t.Fatalf("Failed to unmarshal vector: %v", err)
	}

	if len(v2.vector) != len(v.vector) {
		t.Fatalf("Expected vector length %d, got %d", len(v.vector), len(v2.vector))
	}

	for i := range v.vector {
		if v.vector[i] != v2.vector[i] {
			t.Errorf("Expected vector value %f at index %d, got %f", v.vector[i], i, v2.vector[i])
		}
	}

	if v.documentID != v2.documentID {
		t.Errorf("Expected DocumentID '%s', got '%s'", v.documentID, v2.documentID)
	}
}

func TestUnmarshalError(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"Empty data", []byte{}},
		{"Invalid length", []byte{0, 0, 0}},
		{"Valid length but no vector data", []byte{1, 0, 0, 0}},
		{"Valid length vector data, but no id", []byte{1, 0, 0, 0, 1, 0, 0, 0}},
	}

	for _, c := range cases {
		var v Vector
		err := v.unmarshal(c.data)
		if err == nil {
			t.Errorf("Expected error for case '%s', but got none", c.name)
		}
	}
}
