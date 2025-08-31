package main

import (
	"regexp"
	"strings"
	"unicode"
)

type TextStats struct {
	Characters      int
	CharactersNoSpaces int
	Words          int
	Sentences      int
	Paragraphs     int
	Lines          int
	AverageWordsPerSentence float64
	LongestWord    string
	ShortestWord   string
	ReadingTime    int // estimated reading time in seconds (200 WPM)
}

func AnalyzeText(text string) TextStats {
	if text == "" {
		return TextStats{}
	}

	stats := TextStats{
		Characters: len(text),
		CharactersNoSpaces: len(strings.ReplaceAll(text, " ", "")),
		Lines: countLines(text),
		Paragraphs: countParagraphs(text),
		Words: countWords(text),
		Sentences: countSentences(text),
	}

	words := extractWords(text)
	if len(words) > 0 {
		stats.LongestWord, stats.ShortestWord = findLongestAndShortest(words)
	}

	if stats.Sentences > 0 {
		stats.AverageWordsPerSentence = float64(stats.Words) / float64(stats.Sentences)
	}

	// Estimate reading time (200 words per minute)
	stats.ReadingTime = (stats.Words * 60) / 200

	return stats
}

func countLines(text string) int {
	if text == "" {
		return 0
	}
	return strings.Count(text, "\n") + 1
}

func countParagraphs(text string) int {
	if text == "" {
		return 0
	}
	
	// Split by double newlines or more
	paragraphs := regexp.MustCompile(`\n\s*\n`).Split(strings.TrimSpace(text), -1)
	count := 0
	for _, p := range paragraphs {
		if strings.TrimSpace(p) != "" {
			count++
		}
	}
	
	if count == 0 && strings.TrimSpace(text) != "" {
		return 1
	}
	
	return count
}

func countWords(text string) int {
	words := extractWords(text)
	return len(words)
}

func extractWords(text string) []string {
	// Split by whitespace and punctuation, keep only alphabetic words
	words := regexp.MustCompile(`[^\p{L}\p{N}]+`).Split(text, -1)
	var validWords []string
	
	for _, word := range words {
		word = strings.TrimSpace(word)
		if len(word) > 0 && hasLetter(word) {
			validWords = append(validWords, word)
		}
	}
	
	return validWords
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func countSentences(text string) int {
	if text == "" {
		return 0
	}
	
	// Count sentence-ending punctuation, but only if there are words
	words := extractWords(text)
	if len(words) == 0 {
		return 0
	}
	
	sentenceEnders := regexp.MustCompile(`[.!?]+`)
	matches := sentenceEnders.FindAllString(text, -1)
	return len(matches)
}

func findLongestAndShortest(words []string) (longest, shortest string) {
	if len(words) == 0 {
		return "", ""
	}
	
	longest = words[0]
	shortest = words[0]
	
	for _, word := range words[1:] {
		if len(word) > len(longest) {
			longest = word
		}
		if len(word) < len(shortest) {
			shortest = word
		}
	}
	
	return longest, shortest
}