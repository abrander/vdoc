package vdoc

import (
	"testing"
)

func TestTextSplit(t *testing.T) {
	text := "This is a test string that will be split into chunks. Some are reallyyyyyyyyy long."
	chunks := splitText(text, 10)

	expected := []string{
		"This is",
		"a test",
		"string",
		"that",
		"will be",
		"split",
		"into",
		"chunks.",
		"Some are",
		"reallyyyyy",
		"yyyy long.",
	}

	if len(chunks) != len(expected) {
		t.Fatalf("Expected %d chunks, got %d", len(expected), len(chunks))
	}

	for i, chunk := range chunks {
		if chunk != expected[i] {
			t.Errorf("Expected chunk %d to be '%s', got '%s'", i, expected[i], chunk)
		}
	}
}

func TestTextSplitWithNewlines(t *testing.T) {
	text := "Line 1\nLine 2 is a bit longer\nLine 3"
	chunks := splitText(text, 15)

	expected := []string{
		"Line 1",
		"Line 2 is a",
		"bit longer",
		"Line 3",
	}

	if len(chunks) != len(expected) {
		t.Fatalf("Expected %d chunks, got %d", len(expected), len(chunks))
	}

	for i, chunk := range chunks {
		if chunk != expected[i] {
			t.Errorf("Expected chunk %d to be '%s', got '%s'", i, expected[i], chunk)
		}
	}
}

func TestTextSplitWithSpaces(t *testing.T) {
	text := "This    is a test    string with   multiple spaces."
	chunks := splitText(text, 10)

	expected := []string{
		"This",
		"is a",
		"test",
		"string",
		"with",
		"multiple",
		"spaces.",
	}

	if len(chunks) != len(expected) {
		t.Fatalf("Expected %d chunks, got %d", len(expected), len(chunks))
	}

	for i, chunk := range chunks {
		if chunk != expected[i] {
			t.Errorf("Expected chunk %d to be '%s', got '%s'", i, expected[i], chunk)
		}
	}
}

func TestTextSplitNegative(t *testing.T) {
	text := "This is a test string."
	chunks := splitText(text, -5)

	if len(chunks) != 0 {
		t.Fatalf("Expected 0 chunks for negative maxChunkSize, got %d", len(chunks))
	}
}

func TestTextSplitZero(t *testing.T) {
	text := "This is a test string."
	chunks := splitText(text, 0)

	if len(chunks) != 0 {
		t.Fatalf("Expected 0 chunks for zero maxChunkSize, got %d", len(chunks))
	}
}

func TestTextSplitLargeChunkSize(t *testing.T) {
	text := "This is a test string."
	chunks := splitText(text, 100)

	expected := []string{
		"This is a test string.",
	}

	if len(chunks) != len(expected) {
		t.Fatalf("Expected %d chunks, got %d", len(expected), len(chunks))
	}

	for i, chunk := range chunks {
		if chunk != expected[i] {
			t.Errorf("Expected chunk %d to be '%s', got '%s'", i, expected[i], chunk)
		}
	}
}

func TestTextSplitMultiByte(t *testing.T) {
	text := "这是一个测试字符串。This is a test string."
	chunks := splitText(text, 10)

	expected := []string{
		"这是一个测试字符串。",
		"This is",
		"a test",
		"string.",
	}

	if len(chunks) != len(expected) {
		t.Fatalf("Expected %d chunks, got %d", len(expected), len(chunks))
	}

	for i, chunk := range chunks {
		if chunk != expected[i] {
			t.Errorf("Expected chunk %d to be '%s', got '%s'", i, expected[i], chunk)
		}
	}
}

func TestSingleWord(t *testing.T) {
	tests := []struct {
		text     string
		expected bool
	}{
		{"hello", true},
		{"hello world", false},
		{"   ", false},
		{"", true},
		{"single-word", true},
	}

	for _, test := range tests {
		result := singleWord(test.text)
		if result != test.expected {
			t.Errorf("Expected singleWord('%s') to be %v, got %v", test.text, test.expected, result)
		}
	}
}
