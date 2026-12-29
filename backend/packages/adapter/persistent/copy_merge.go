package persistent

import (
	"html"
	"reflect"
	"regexp"
	"strings"
)

// Formatting only: an image or a link target still counts as content.
var formattingTags = regexp.MustCompile(`(?i)</?(p|br|div|span|ol|ul|li|strong|b|em|i|u|h[1-6])(\s[^>]*)?/?>`)

// visibleText is what a person reads: the CRM's text editor saves an empty note as "<p></p>".
func visibleText(s string) string {
	return strings.TrimSpace(html.UnescapeString(formattingTags.ReplaceAllString(s, " ")))
}

func isBlank(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return visibleText(x) == ""
	case map[string]any:
		return len(x) == 0
	case []any:
		return len(x) == 0
	}
	return false
}

// sameItem says whether two list entries are the same thing: text ignoring case,
// named objects (campuses) by name and city, anything else by exact value.
func sameItem(a, b any) bool {
	if x, ok := a.(string); ok {
		y, ok := b.(string)
		return ok && strings.EqualFold(strings.TrimSpace(x), strings.TrimSpace(y))
	}
	x, xok := a.(map[string]any)
	y, yok := b.(map[string]any)
	if xok && yok {
		text := func(m map[string]any, k string) string {
			s, _ := m[k].(string)
			return strings.ToLower(strings.TrimSpace(s))
		}
		if text(x, "name") != "" && text(y, "name") != "" {
			cx, cy := text(x, "city"), text(y, "city")
			return text(x, "name") == text(y, "name") && (cx == cy || cx == "" || cy == "")
		}
	}
	return reflect.DeepEqual(a, b)
}
