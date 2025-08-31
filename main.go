package main

import "fmt"

func main() {
	// Demo the text analysis service
	sampleText := `This is a sample paragraph for testing our text analysis service. It contains multiple sentences! 
	
Some have different lengths. This paragraph demonstrates various text statistics that could be useful for editors.

The service analyzes character counts, word counts, sentences, and more interesting metrics.`

	stats := AnalyzeText(sampleText)
	
	fmt.Printf("Text Analysis Results:\n")
	fmt.Printf("Characters: %d\n", stats.Characters)
	fmt.Printf("Characters (no spaces): %d\n", stats.CharactersNoSpaces)
	fmt.Printf("Words: %d\n", stats.Words)
	fmt.Printf("Sentences: %d\n", stats.Sentences)
	fmt.Printf("Paragraphs: %d\n", stats.Paragraphs)
	fmt.Printf("Lines: %d\n", stats.Lines)
	fmt.Printf("Average words per sentence: %.2f\n", stats.AverageWordsPerSentence)
	fmt.Printf("Longest word: %s\n", stats.LongestWord)
	fmt.Printf("Shortest word: %s\n", stats.ShortestWord)
	fmt.Printf("Estimated reading time: %d seconds\n", stats.ReadingTime)
}
