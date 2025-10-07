package desel

import "strings"

// joinStrings joins an array of strings into a single string
// with a separator (sep) provided.
// This function is equivalent to strings.Join(arr, sep).
func joinStrings(arr []string, sep string) string {
	return strings.Join(arr, sep)
}

// makePlaceholders makes a string placeholder for SQL queries.
// For example, if n = 3, it will return "?,?,?"
func makePlaceholders(n int) string {
	q := make([]string, n)
	for i := range q {
		q[i] = "?"
	}
	return strings.Join(q, ",")
}
