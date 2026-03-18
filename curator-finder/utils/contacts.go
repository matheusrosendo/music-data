package utils

import (
	"regexp"
)

func ExtractContactHints(description string) []string {
	hints := make([]string, 0)

	emailRegex := regexp.MustCompile(`[\w\.\-]+@[\w\.\-]+\.\w+`)
	emails := emailRegex.FindAllString(description, -1)
	hints = append(hints, emails...)

	instagramRegex := regexp.MustCompile(`@[\w\.]+`)
	instas := instagramRegex.FindAllString(description, -1)
	for _, insta := range instas {
		if !contains(hints, insta) {
			hints = append(hints, insta)
		}
	}

	urlRegex := regexp.MustCompile(`https?://[\w\.\-]+\.[\w\.\-/\?#=&]+`)
	urls := urlRegex.FindAllString(description, -1)
	hints = append(hints, urls...)

	phoneRegex := regexp.MustCompile(`(\+\d{2})?\s?\(?\d{2}\)?\s?\d{4,5}-?\d{4}`)
	phones := phoneRegex.FindAllString(description, -1)
	hints = append(hints, phones...)

	return hints
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
