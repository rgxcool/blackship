package persistent

import "strings"

// likePattern matches term as a literal substring: %, _ and \ typed by the
// user are not treated as wildcards.
func likePattern(term string) string {
	return "%" + strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(term) + "%"
}

// matchesAsterconsult reports whether term is part of the "Asterconsult" label,
// which is shown as the partner name but not stored as one.
func matchesAsterconsult(term string) bool {
	return strings.Contains("asterconsult", strings.ToLower(term))
}
