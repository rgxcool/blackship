package persistent

import (
	"reflect"
	"slices"
	"strings"
)

// mergeValue patches the Asterconsult value "old" with a partner's value "new".
// Both are decoded JSON.
//
//   - An empty new value never erases what Asterconsult already has.
//   - combine=false: only this partner ever filled the record, so its latest value wins.
//   - combine=true: several partners contributed. Objects merge key by key, lists
//     are joined without duplicates, and the latest copy wins on single values.
func mergeValue(old, new any, combine bool) any {
	if isBlank(new) {
		return old
	}
	if !combine || isBlank(old) {
		return new
	}
	switch n := new.(type) {
	case bool:
		return n || old == true
	case map[string]any:
		o, ok := old.(map[string]any)
		if !ok {
			return n
		}
		out := make(map[string]any, len(o)+len(n))
		for k, v := range o {
			out[k] = v
		}
		for k, v := range n {
			if merged := mergeValue(out[k], v, true); merged != nil {
				out[k] = merged
			}
		}
		return out
	case []any:
		o, ok := old.([]any)
		if !ok {
			return n
		}
		out := slices.Clone(o)
		for _, item := range n {
			i := slices.IndexFunc(out, func(have any) bool { return sameItem(have, item) })
			if i < 0 {
				out = append(out, item)
			} else if _, isObject := item.(map[string]any); isObject {
				out[i] = mergeValue(out[i], item, true)
			}
		}
		return out
	}
	return new
}

func isBlank(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(x) == ""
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
