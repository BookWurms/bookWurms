package handlers

import (
	"errors"
	"strings"
)

// trims, and checks bytes length(2-200), returns error if too short or too long
func normalizeSearchQuery(rawQuery string) (string, error) {
	query := strings.TrimSpace(rawQuery)

	length := len(query)

	if length < 2 {
		return "", errors.New("query too short")
	}
	if length > 200 {
		return "", errors.New("query too long")
	}
	return query, nil
}
