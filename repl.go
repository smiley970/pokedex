package main

import (
	"strings"
)

func cleanInput(text string) []string {
	clean := strings.Fields(strings.ToLower(text))
	return clean
}
