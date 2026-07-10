package main

import (
	"strings"
)

func cleanInput(text string) []string {
	// Split the input text into words and return a slice of strings
	// in lowercase with hanging whitespace removed.
	t := strings.Fields(strings.ToLower(text))
	return t
}
