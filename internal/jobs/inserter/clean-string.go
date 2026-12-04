package inserter

import "strings"

func CleanString(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
