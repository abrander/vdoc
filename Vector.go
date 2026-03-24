package vdoc

import (
	"bytes"
	"encoding/binary"
	"math"
)

// FIXME: Make this private.
type Vector struct {
	vector     []float32
	documentID string
}

// NewVector creates a new Vector instance with the given vector
// and document ID.
// The vector is normalized to ensure consistent cosine similarity
// calculations. Please note that the input vector is modified in
// place for normalization, so if you need to keep the original
// vector, make a copy before calling this function.
func NewVector(vector []float32, documentID string) *Vector {
	v := &Vector{
		vector:     vector,
		documentID: documentID,
	}

	// this could be optional. Some providers return
	// normalized vectors, but for now we will just
	// normalize everything to be safe.
	normalize(v.vector)

	return v
}

// normalize performs L2 normalization on a float32 vector. It
// modifies the input vector in place. If the vector has zero
// length or a very small norm, it leaves the vector unchanged
// to avoid division by zero.
func normalize(vector []float32) {
	if len(vector) == 0 {
		return
	}

	var sumSquares float64

	// Compute L2 norm: sqrt(sum(x_i^2))
	for _, v := range vector {
		sumSquares += float64(v * v)
	}

	norm := float32(math.Sqrt(sumSquares))

	// Avoid division by zero or near-zero norms
	const eps = 1e-12
	if norm < eps {
		return
	}

	normInverse := 1.0 / norm

	for i, v := range vector {
		vector[i] = v * normInverse
	}
}

// dot computes the dot product of two float32 vectors. It assumes
// that the vectors have the same length. If they have different
// lengths, it will panic.
func dot(a []float32, b []float32) float32 {
	var result float32

	for i := range a {
		result += a[i] * b[i]
	}

	return result
}

// cosineSimilarity computes the cosine similarity between the
// vector and another vector. The other vector is expected to
// be normalized. If the vectors have different lengths, the
// function returns 0.
func (v *Vector) cosineSimilarity(other []float32) float32 {
	if len(v.vector) != len(other) {
		return 0
	}

	return dot(v.vector, other)
}

func (v *Vector) marshal() []byte {
	buf := bytes.NewBuffer(nil)

	_ = binary.Write(buf, binary.LittleEndian, int32(len(v.vector)))
	_ = binary.Write(buf, binary.LittleEndian, v.vector)
	_, _ = buf.WriteString(v.documentID)

	return buf.Bytes()
}

func (v *Vector) unmarshal(data []byte) error {
	buf := bytes.NewReader(data)

	var length int32
	err := binary.Read(buf, binary.LittleEndian, &length)
	if err != nil {
		return err
	}

	v.vector = make([]float32, length)

	err = binary.Read(buf, binary.LittleEndian, &v.vector)
	if err != nil {
		return err
	}

	id := make([]byte, buf.Len())
	n, err := buf.Read(id)
	if err != nil || n != len(id) {
		return err
	}

	v.documentID = string(id)

	return nil
}
