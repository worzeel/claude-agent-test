package main

import (
	"math"
	"strings"
	"testing"
)

// TestAnalyzeText_EmptyText ensures that an empty string returns an empty TextStats
func TestAnalyzeText_EmptyText(t *testing.T) {
	text := ""
	stats := AnalyzeText(text)

	// All fields should be zero/empty for an empty string
	if stats.Characters != 0 || stats.CharactersNoSpaces != 0 || 
	   stats.Words != 0 || stats.Sentences != 0 || 
	   stats.Paragraphs != 0 || stats.Lines != 0 || 
	   stats.AverageWordsPerSentence != 0 || 
	   stats.LongestWord != "" || stats.ShortestWord != "" || 
	   stats.ReadingTime != 0 {
		t.Errorf("AnalyzeText() for empty string should return all zero/empty values")
	}
}

// TestAnalyzeText_BasicText tests a simple paragraph with multiple sentences
func TestAnalyzeText_BasicText(t *testing.T) {
	text := "Hello world! This is a test paragraph. It has multiple sentences."
	stats := AnalyzeText(text)

	// Character count tests
	expectedChars := len(text)
	expectedCharsNoSpaces := len(text) - strings.Count(text, " ")
	if stats.Characters != expectedChars {
		t.Errorf("Expected %d characters, got %d", expectedChars, stats.Characters)
	}
	if stats.CharactersNoSpaces != expectedCharsNoSpaces {
		t.Errorf("Expected %d characters without spaces, got %d", expectedCharsNoSpaces, stats.CharactersNoSpaces)
	}

	// Word count test
	expectedWords := 11
	if stats.Words != expectedWords {
		t.Errorf("Expected %d words, got %d", expectedWords, stats.Words)
	}

	// Sentences count test
	expectedSentences := 3
	if stats.Sentences != expectedSentences {
		t.Errorf("Expected %d sentences, got %d", expectedSentences, stats.Sentences)
	}

	// Paragraphs count test
	expectedParagraphs := 1
	if stats.Paragraphs != expectedParagraphs {
		t.Errorf("Expected %d paragraphs, got %d", expectedParagraphs, stats.Paragraphs)
	}

	// Lines count test
	expectedLines := 1
	if stats.Lines != expectedLines {
		t.Errorf("Expected %d lines, got %d", expectedLines, stats.Lines)
	}

	// Average words per sentence test
	expectedAvgWordsPerSentence := float64(expectedWords) / float64(expectedSentences)
	if math.Abs(stats.AverageWordsPerSentence - expectedAvgWordsPerSentence) > 0.001 {
		t.Errorf("Expected average words per sentence of %.2f, got %.2f", 
			expectedAvgWordsPerSentence, stats.AverageWordsPerSentence)
	}

	// Longest and shortest word tests
	expectedLongestWord := "paragraph"
	expectedShortestWord := "a"
	if stats.LongestWord != expectedLongestWord {
		t.Errorf("Expected longest word '%s', got '%s'", expectedLongestWord, stats.LongestWord)
	}
	if stats.ShortestWord != expectedShortestWord {
		t.Errorf("Expected shortest word '%s', got '%s'", expectedShortestWord, stats.ShortestWord)
	}

	// Reading time test (200 WPM)
	expectedReadingTime := (expectedWords * 60) / 200
	if stats.ReadingTime != expectedReadingTime {
		t.Errorf("Expected reading time of %d seconds, got %d", expectedReadingTime, stats.ReadingTime)
	}
}

// TestAnalyzeText_MultiParagraphText tests text with multiple paragraphs
func TestAnalyzeText_MultiParagraphText(t *testing.T) {
	text := "First paragraph. With multiple sentences!\n\nSecond paragraph. Another test."
	stats := AnalyzeText(text)

	expectedParagraphs := 2
	if stats.Paragraphs != expectedParagraphs {
		t.Errorf("Expected %d paragraphs, got %d", expectedParagraphs, stats.Paragraphs)
	}

	expectedLines := 3
	if stats.Lines != expectedLines {
		t.Errorf("Expected %d lines, got %d", expectedLines, stats.Lines)
	}
}

// TestAnalyzeText_EdgeCases covers various edge case scenarios
func TestAnalyzeText_EdgeCases(t *testing.T) {
	testCases := []struct {
		name           string
		text           string
		expectedWords  int
		expectedChars  int
		expectedSents  int
	}{
		{
			name:           "Only punctuation",
			text:           "!@#$%^&*()_+",
			expectedWords:  0,
			expectedChars:  12,
			expectedSents:  0,
		},
		{
			name:           "Single word",
			text:           "Hello",
			expectedWords:  1,
			expectedChars:  5,
			expectedSents:  0,
		},
		{
			name:           "Numbers with punctuation",
			text:           "123! 456? 789.",
			expectedWords:  0,
			expectedChars:  14,
			expectedSents:  0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			stats := AnalyzeText(tc.text)

			if stats.Words != tc.expectedWords {
				t.Errorf("Expected %d words, got %d", tc.expectedWords, stats.Words)
			}
			if stats.Characters != tc.expectedChars {
				t.Errorf("Expected %d characters, got %d", tc.expectedChars, stats.Characters)
			}
			if stats.Sentences != tc.expectedSents {
				t.Errorf("Expected %d sentences, got %d", tc.expectedSents, stats.Sentences)
			}
		})
	}
}

// TestHelperFunctions tests individual helper functions
func TestHelperFunctions(t *testing.T) {
	// Test countLines
	t.Run("CountLines", func(t *testing.T) {
		testCases := []struct {
			text     string
			expected int
		}{
			{"", 0},
			{"Single line", 1},
			{"Multiple\nLines", 2},
			{"Three\nLines\nTest", 3},
		}

		for _, tc := range testCases {
			result := countLines(tc.text)
			if result != tc.expected {
				t.Errorf("countLines(%q) = %d, want %d", tc.text, result, tc.expected)
			}
		}
	})

	// Test countParagraphs
	t.Run("CountParagraphs", func(t *testing.T) {
		testCases := []struct {
			text     string
			expected int
		}{
			{"", 0},
			{"Single paragraph", 1},
			{"First paragraph\n\nSecond paragraph", 2},
			{"\n\nMultiple\n\n\nEmpty\n\nParagraphs\n\n", 3},
		}

		for _, tc := range testCases {
			result := countParagraphs(tc.text)
			if result != tc.expected {
				t.Errorf("countParagraphs(%q) = %d, want %d", tc.text, result, tc.expected)
			}
		}
	})

	// Test extractWords
	t.Run("ExtractWords", func(t *testing.T) {
		testCases := []struct {
			text     string
			expected []string
		}{
			{"", nil},
			{"Hello world!", []string{"Hello", "world"}},
			{"Numbers 123 and symbols @#$", []string{"Numbers", "and", "symbols"}},
			{"Hyphenated-word test", []string{"Hyphenated", "word", "test"}},
		}

		for _, tc := range testCases {
			result := extractWords(tc.text)
			if !equalStringSlices(result, tc.expected) {
				t.Errorf("extractWords(%q) = %v, want %v", tc.text, result, tc.expected)
			}
		}
	})

	// Test findLongestAndShortest
	t.Run("FindLongestAndShortest", func(t *testing.T) {
		testCases := []struct {
			words           []string
			expectedLong    string
			expectedShort   string
		}{
			{[]string{"a", "ab", "abc"}, "abc", "a"},
			{[]string{"hello", "world"}, "hello", "hello"},
			{[]string{"one"}, "one", "one"},
			{nil, "", ""},
		}

		for _, tc := range testCases {
			long, short := findLongestAndShortest(tc.words)
			if long != tc.expectedLong || short != tc.expectedShort {
				t.Errorf("findLongestAndShortest(%v) = (%s, %s), want (%s, %s)", 
					tc.words, long, short, tc.expectedLong, tc.expectedShort)
			}
		}
	})
}

// Helper function to compare string slices
func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}