package vdoc

import (
	"strings"
	"unicode"
)

// splitText divides the input text into chunks of a specified
// maximum size. The size is counted in UTF-8 runes to ensure
// that multi-byte characters are handled correctly. The
// function attempts to split the text at a newline or if that
// is not possible, at the last space before the maximum chunk
// size. If neither is found, it splits at the maximum chunk
// size. The resulting chunks are returned as a slice of strings.
func splitText(text string, maxChunkSize int) []string {
	if maxChunkSize <= 0 {
		return []string{}
	}

	if len(text) <= maxChunkSize {
		return []string{text}
	}

	var chunks []string

	for len(text) > 0 {
		// Convert to runes for safe counting
		runes := []rune(text)
		if len(runes) <= maxChunkSize {
			chunks = append(chunks, text)
			break
		}

		// Try to split at newline first, within first maxChunkSize runes
		chunkRunes := runes[:maxChunkSize]
		chunkStr := string(chunkRunes)
		newlineIdx := strings.LastIndex(chunkStr, "\n")

		if newlineIdx >= 0 && newlineIdx < len(chunkStr)-1 {
			chunks = append(chunks, chunkStr[:newlineIdx])
			text = text[newlineIdx+1:]
			continue
		}

		// Try to split at last space in first maxChunkSize runes
		// Strip trailing whitespace to avoid splitting after trailing spaces
		trimmed := strings.TrimRight(chunkStr, " \t\r\n")
		lastSpaceIdx := strings.LastIndex(trimmed, " ")
		if lastSpaceIdx >= 0 {
			// Find byte position of this space in original chunk
			spaceRunes := []rune(trimmed[:lastSpaceIdx+1])
			spaceBytePos := len(string(spaceRunes))
			chunks = append(chunks, strings.TrimSpace(chunkStr[:spaceBytePos-1])) // exclude space
			text = text[spaceBytePos:]

			continue
		}

		// Fallback: split at maxChunkSize runes
		chunks = append(chunks, string(runes[:maxChunkSize]))
		text = string(runes[maxChunkSize:])
	}

	return chunks
}

// singleWord checks if the input text consists of a single word
// without any whitespace. It returns true if the text is a single
// word, and false if it contains any spaces or other whitespace
// characters.
func singleWord(text string) bool {
	for _, r := range text {
		if unicode.IsSpace(r) {
			return false
		}
	}

	return true
}
