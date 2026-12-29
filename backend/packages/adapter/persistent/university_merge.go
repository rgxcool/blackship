package persistent

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"common/domainerror"
	"models"
)

// mergeRule says how one value is chosen from the sources. Columns in one rule
// always come from the same source, so an amount never gets another's currency.
type mergeRule struct {
	columns []string
	content bool // the more complete value wins, not the newest
	fill    bool // missing keys are filled in from the other sources
	combine bool // a list that joins the entries of every source
}

var (
	universityMergeRules = mergeRules(slices.Concat(refreshedUniversityShared, copiedUniversityPrivate),
		[]string{"basic_description", "education_levels", "university_info", "properties"},
		[]string{"university_info", "properties", "requirements", "english_requirements", "financial_requirements"},
		[]string{"institution_service_country_id", "institution_id"})
	courseMergeRules = mergeRules(slices.Concat(comparedCourseShared, copiedCoursePrivate),
		[]string{"specialization", "campus_location", "tags", "pathway"},
		nil,
		[]string{"tuition_fee", "fee_currency"},
		[]string{"duration", "duration_unit", "duration_months"},
		[]string{"level", "level_code"},
		[]string{"faculty", "faculty_code"})
)

// mergeRules gives every column its own rule, except the columns grouped in together.
func mergeRules(columns, content, fill []string, together ...[]string) []mergeRule {
	var rules []mergeRule
	for _, column := range columns {
		group := []string{column}
		if i := slices.IndexFunc(together, func(g []string) bool { return slices.Contains(g, column) }); i >= 0 {
			if together[i][0] != column {
				continue // added with the first column of its group
			}
			group = together[i]
		}
		rules = append(rules, mergeRule{group, slices.Contains(content, column), slices.Contains(fill, column), column == "campuses"})
	}
	return rules
}

func isPrivateColumn(column string) bool {
	return slices.Contains(copiedUniversityPrivate, column) || slices.Contains(copiedCoursePrivate, column)
}

// columnValue reads a column, taking a private one from its owner's key.
func columnValue(record map[string]any, column, owner string) any {
	if !isPrivateColumn(column) {
		return record[column]
	}
	byOwner, _ := record[column].(map[string]any)
	return byOwner[owner]
}

// mergeSources is everything known about one university. Asterconsult's own
// record, if there is one, comes first; its owner is "".
type mergeSources struct {
	universities []map[string]any
	owners       []string
	courses      []map[string]any
	changed      changeDates
	choices      map[mergeChoiceKey]int // source per field; removed once applied
}

type mergeChoiceKey struct{ courseID, field string }

func loadMergeSources(tx *gorm.DB, id string, read func(tx *gorm.DB, table, where string, args ...any) ([]map[string]any, error)) (*mergeSources, error) {
	var src universityModel
	if err := tx.Where("university_id = ?", id).Take(&src).Error; err != nil {
		return nil, translate(err)
	}
	s := &mergeSources{}
	var err error
	if s.universities, err = read(tx, "university", "country_iso = ? AND deleted_at IS NULL AND (slug = ? OR match_key = ?)",
		src.CountryISO, src.Slug, src.MatchKey); err != nil {
		return nil, err
	}
	slices.SortStableFunc(s.universities, func(a, b map[string]any) int {
		rank := func(u map[string]any) int { return min(1, len(recordString(u, "created_by_enterprise_id"))) }
		return cmp.Compare(rank(a), rank(b))
	})
	ids := make([]string, len(s.universities))
	for i, u := range s.universities {
		ids[i] = recordString(u, "university_id")
		s.owners = append(s.owners, recordString(u, "created_by_enterprise_id"))
	}
	if s.courses, err = read(tx, "course", "university_id IN ? AND deleted_at IS NULL", ids); err != nil {
		return nil, err
	}
	for _, c := range s.courses {
		ids = append(ids, recordString(c, "course_id"))
	}
	var logs []directoryLogModel
	if err := tx.Select("entity_id, action, changes, changed_at").Where("entity_id IN ?", ids).Order("log_id").Find(&logs).Error; err != nil {
		return nil, err
	}
	s.changed = newChangeDates(s, logs)
	return s, nil
}

// version changes whenever any of the records does.
func (s *mergeSources) version() string {
	var parts []string
	for _, u := range s.universities {
		parts = append(parts, fmt.Sprint(u["university_id"], ":", u["updated_version"]))
	}
	for _, c := range s.courses {
		parts = append(parts, fmt.Sprint(c["course_id"], ":", c["updated_version"]))
	}
	slices.Sort(parts)
	sum := sha256.Sum256([]byte(strings.Join(parts, ",")))
	return hex.EncodeToString(sum[:8])
}

func (s *mergeSources) coursesOf() [][]map[string]any {
	out := make([][]map[string]any, len(s.universities))
	for i, u := range s.universities {
		for _, c := range s.courses {
			if c["university_id"] == u["university_id"] {
				out[i] = append(out[i], c)
			}
		}
	}
	return out
}

// changeDates holds when each column of a record last really changed, from the
// activity log: updated_at also moves when a save changed nothing or something
// else. A zero time marks an Asterconsult value that a copy or merge put there,
// so it never competes with the partner it came from. "*" is the default.
type changeDates map[string]map[string]time.Time

func newChangeDates(s *mergeSources, logs []directoryLogModel) changeDates {
	dates := changeDates{}
	owners := map[string]string{}
	track := func(record map[string]any, id, owner string) {
		// Records can be older than the log. A copy also moves Asterconsult's
		// updated_at, so its own records use created_at.
		column := "updated_at"
		if owner == "" {
			column = "created_at"
		}
		at, _ := record[column].(time.Time)
		dates[id], owners[id] = map[string]time.Time{"*": at}, owner
	}
	courseIDs := map[string][]string{} // Asterconsult's courses by name
	for i, courses := range s.coursesOf() {
		track(s.universities[i], recordString(s.universities[i], "university_id"), s.owners[i])
		for _, c := range courses {
			id := recordString(c, "course_id")
			track(c, id, s.owners[i])
			if s.owners[i] == "" {
				name := recordString(c, "course_name")
				courseIDs[name] = append(courseIDs[name], id)
			}
		}
	}

	for _, entry := range logs {
		var changes map[string]change
		if dates[entry.EntityID] == nil || json.Unmarshal(entry.Changes.V, &changes) != nil {
			continue
		}
		if entry.Action != actionCopy {
			owner := owners[entry.EntityID]
			for column, c := range changes {
				// another enterprise's private value on this record is not a change to it
				if isPrivateColumn(column) && reflect.DeepEqual(
					columnValue(map[string]any{column: c.Old}, column, owner), columnValue(map[string]any{column: c.New}, column, owner)) {
					continue
				}
				dates[entry.EntityID][column] = entry.ChangedAt
			}
			continue
		}
		for field, c := range changes {
			names, _ := c.New.([]any)
			switch {
			case field == "university_created":
				dates[entry.EntityID]["*"] = time.Time{}
			case field == "courses_added":
				for _, name := range names {
					text, _ := name.(string)
					for _, id := range courseIDs[text] {
						dates[id]["*"] = time.Time{}
					}
				}
			case field == "course_ids_added": // still right after a rename
				for _, id := range names {
					if text, _ := id.(string); dates[text] != nil {
						dates[text]["*"] = time.Time{}
					}
				}
			case strings.HasPrefix(field, "course "): // "course <name> [<id>]: <column>"
				open, end := strings.LastIndex(field, "["), strings.LastIndex(field, "]: ")
				if open >= 0 && end > open && dates[field[open+1:end]] != nil {
					dates[field[open+1:end]][field[end+3:]] = time.Time{}
				}
			default:
				dates[entry.EntityID][field] = time.Time{}
			}
		}
		// a value the admin chose counts as our team's edit; "<record id>:<column>"
		chosen, _ := changes["source_chosen"].New.([]any)
		for _, item := range chosen {
			text, _ := item.(string)
			if i := strings.LastIndex(text, ":"); i > 0 && dates[text[:i]] != nil {
				dates[text[:i]][text[i+1:]] = entry.ChangedAt
			}
		}
	}
	return dates
}

func (d changeDates) of(id, column string) time.Time {
	if at, ok := d[id][column]; ok {
		return at
	}
	return d[id]["*"]
}

// merge chooses the value of every column. records has one entry per source,
// nil if that source does not have it.
func (s *mergeSources) merge(records []map[string]any, idColumn string, rules []mergeRule) []models.MergedValue {
	out := []models.MergedValue{}
	for _, rule := range rules {
		out = append(out, s.apply(rule, records, idColumn)...)
	}
	return out
}

type candidate struct {
	source int
	values []any
	at     time.Time
}

func (s *mergeSources) apply(rule mergeRule, records []map[string]any, idColumn string) []models.MergedValue {
	var filled []candidate
	for i, record := range records {
		c := candidate{source: i}
		blank := true
		for _, column := range rule.columns {
			value := columnValue(record, column, s.owners[i])
			c.values = append(c.values, value)
			blank = blank && isBlank(value)
			if at := s.changed.of(recordString(record, idColumn), column); at.After(c.at) {
				c.at = at
			}
		}
		if !blank {
			filled = append(filled, c)
		}
	}
	if len(filled) == 0 {
		return nil
	}
	slices.SortStableFunc(filled, func(a, b candidate) int { return b.at.Compare(a.at) })

	// values that came from an earlier copy only count when nobody else has one
	running := slices.DeleteFunc(slices.Clone(filled), func(c candidate) bool { return c.at.IsZero() })
	if len(running) == 0 {
		running = filled
	}
	if rule.content || rule.combine {
		// our team's edit stays until a partner changes the field after it
		if team := slices.IndexFunc(running, func(c candidate) bool { return s.owners[c.source] == "" }); team >= 0 {
			running = running[:team+1]
		}
	}
	suggested, winner := running, running[0]
	if rule.content {
		best := 0
		for _, c := range running {
			best = max(best, completeness(c.values[0]))
		}
		suggested = slices.DeleteFunc(slices.Clone(running), func(c candidate) bool {
			score := completeness(c.values[0])
			if _, isText := c.values[0].(string); isText {
				return score*10 < best*8 // about as long: the newer text wins
			}
			return score < best
		})
		winner = suggested[0]
	}
	differs := func(c candidate) bool { return !sameValues(c.values, winner.values) }
	sameTime := func(c candidate) bool { return c.at.Equal(winner.at) && differs(c) }

	reason := models.MergeNewest
	switch {
	case len(filled) == 1:
		reason = models.MergeOnly
	case !slices.ContainsFunc(filled, differs):
		reason = models.MergeSame
	case slices.ContainsFunc(suggested, sameTime):
		reason = models.MergeTie
	case winner.source != running[0].source || slices.ContainsFunc(running, sameTime):
		reason = models.MergeMoreComplete
	}

	options := mergeOptions(winner, filled)
	key := mergeChoiceKey{field: rule.columns[0]}
	if idColumn == "course_id" {
		key.courseID = recordString(records[slices.IndexFunc(records, func(r map[string]any) bool { return r != nil })], idColumn)
	}
	if source, ok := s.choices[key]; ok {
		if i := slices.IndexFunc(filled, func(c candidate) bool { return c.source == source }); i >= 0 {
			delete(s.choices, key)
			winner, reason = filled[i], models.MergeChosen
		}
	}

	also := []int{}
	if object, ok := winner.values[0].(map[string]any); ok && rule.fill && reason != models.MergeChosen {
		object = maps.Clone(object)
		for _, c := range filled {
			other, _ := c.values[0].(map[string]any)
			used := false
			for k, v := range other {
				if isBlank(object[k]) && !isBlank(v) {
					object[k], used = v, true
				}
			}
			if used {
				also = append(also, c.source)
			}
		}
		winner.values = []any{object}
	}

	if rule.combine && reason != models.MergeChosen {
		// what Asterconsult already has stays, even if it came from an earlier copy
		sources := slices.Clone(running)
		for _, c := range filled {
			if s.owners[c.source] == "" && c.at.IsZero() && c.source != winner.source {
				sources = append(sources, c)
			}
		}
		combined := []any{}
		for _, c := range sources {
			items, _ := c.values[0].([]any)
			before := len(combined)
			combined = appendNewItems(combined, items)
			if len(combined) > before && c.source != winner.source {
				also = append(also, c.source)
			}
		}
		winner.values = []any{combined}
		if len(also) > 0 {
			reason = models.MergeCombined
		}
	}

	var out []models.MergedValue
	for i, column := range rule.columns {
		var current any
		if s.owners[0] == "" {
			current = columnValue(records[0], column, "")
		}
		value := winner.values[i]
		if isBlank(value) && isBlank(current) {
			continue
		}
		if sameValues([]any{value}, []any{current}) {
			value = current // only the order or letter case differs
		}
		merged := models.MergedValue{Field: column, Value: value, Current: current, Changed: !reflect.DeepEqual(value, current),
			Source: winner.source, AlsoFrom: also, Reason: reason, Group: rule.columns[0], Options: []models.MergeOption{}}
		if len(options) > 1 {
			for _, option := range options {
				merged.Options = append(merged.Options, models.MergeOption{Sources: option.sources, Value: option.values[i]})
			}
		}
		if !winner.at.IsZero() {
			merged.ChangedAt = &winner.at
		}
		out = append(out, merged)
	}
	return out
}

type mergeOption struct {
	sources []int
	values  []any
}

// mergeOptions lists the different values, the suggested one first.
func mergeOptions(winner candidate, filled []candidate) []mergeOption {
	options := []mergeOption{{[]int{winner.source}, winner.values}}
	for _, c := range filled {
		if c.source == winner.source {
			continue
		}
		if i := slices.IndexFunc(options, func(o mergeOption) bool { return sameValues(o.values, c.values) }); i >= 0 {
			options[i].sources = append(options[i].sources, c.source)
		} else {
			options = append(options, mergeOption{[]int{c.source}, c.values})
		}
	}
	return options
}

// appendNewItems adds the entries that are not in the list yet, so the newest
// source's details win. The list keeps a single main campus.
func appendNewItems(list, items []any) []any {
	isMain := func(item any) bool {
		object, _ := item.(map[string]any)
		return object["is_main"] == true
	}
	for _, item := range items {
		if slices.ContainsFunc(list, func(have any) bool { return sameItem(have, item) }) {
			continue
		}
		if isMain(item) && slices.ContainsFunc(list, isMain) {
			object := maps.Clone(item.(map[string]any))
			object["is_main"] = false
			item = object
		}
		list = append(list, item)
	}
	return list
}

func sameValues(a, b []any) bool {
	return slices.EqualFunc(a, b, func(x, y any) bool {
		if xs, ok := x.([]any); ok {
			if ys, ok := y.([]any); ok {
				return compareLists([][]any{xs, ys}) == models.ComparisonSame
			}
		}
		return (isBlank(x) && isBlank(y)) || sameValue(x, y)
	})
}

// completeness is the length of the visible text, or how many values an object or list has filled in.
func completeness(v any) int {
	if text, ok := v.(string); ok {
		return utf8.RuneCountInString(visibleText(text))
	}
	return filledValues(v)
}

func filledValues(v any) int {
	n := 0
	switch x := v.(type) {
	case map[string]any:
		for _, item := range x {
			n += filledValues(item)
		}
	case []any:
		for _, item := range x {
			n += filledValues(item)
		}
	default:
		if !isBlank(v) {
			n = 1
		}
	}
	return n
}

// SaveMerged writes the chosen values to Asterconsult's record, creating it as a
// draft if needed. version is the comparison the admin looked at; if a record
// changed since, nothing is saved. skipCourseIDs are the courses they left out
// and choices the fields where they picked another value than the suggested one.
func (r *UniversityRepository) SaveMerged(ctx context.Context, id, version string, skipCourseIDs []string, choices []models.MergeChoice) (*models.UniversityCopyResult, error) {
	res := &models.UniversityCopyResult{}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		s, err := loadMergeSources(tx, id, jsonRows)
		if err != nil {
			return err
		}
		if s.version() != version {
			return domainerror.ErrUniversityChanged
		}
		s.choices = map[mergeChoiceKey]int{}
		for _, c := range choices {
			if !slices.Contains(skipCourseIDs, c.CourseID) {
				s.choices[mergeChoiceKey{c.CourseID, c.Field}] = c.Source
			}
		}
		var chosen []string
		noteChosen := func(id string, values []models.MergedValue) {
			for _, v := range values {
				if v.Reason == models.MergeChosen {
					chosen = append(chosen, id+":"+v.Field)
				}
			}
		}
		newest := -1
		for i, u := range s.universities {
			at, _ := u["updated_at"].(time.Time)
			if s.owners[i] == "" {
				continue
			}
			if newest < 0 {
				newest = i
			} else if best, _ := s.universities[newest]["updated_at"].(time.Time); at.After(best) {
				newest = i
			}
		}
		if newest < 0 {
			return domainerror.ErrUniversityInvalidInput // no partner has it, so there is nothing to merge
		}

		partners := partnerNames(s)
		used := map[int]bool{}
		changes := copyChanges{}
		merged := s.merge(s.universities, "university_id", universityMergeRules)
		if s.owners[0] == "" {
			res.UniversityID = recordString(s.universities[0], "university_id")
			diff, err := writeMerged(tx, "university", res.UniversityID, s.universities[0], merged)
			if err != nil {
				return translate(err)
			}
			res.UniversityUpdated = len(diff) > 0
			maps.Copy(changes, diff)
		} else {
			var src universityModel
			if err := tx.Where("university_id = ?", s.universities[newest]["university_id"]).Take(&src).Error; err != nil {
				return err
			}
			if err := createCopy(tx, src, s.owners[newest], res); err != nil {
				return err
			}
			created, err := jsonRows(tx, "university", "university_id = ?", res.UniversityID)
			if err != nil {
				return err
			}
			if _, err := writeMerged(tx, "university", res.UniversityID, created[0], merged); err != nil {
				return translate(err)
			}
			changes["university_created"] = change{New: true}
		}
		sourceOf := map[string]string{}
		note := func(prefix string, values []models.MergedValue) {
			for _, v := range values {
				if v.Changed && s.owners[v.Source] != "" {
					sourceOf[prefix+v.Field] = partners[v.Source]
					used[v.Source] = true
				}
			}
		}
		note("", merged)
		noteChosen(res.UniversityID, merged)

		var added, updated []string
		addedBySlug := map[string][]models.MergedValue{}
		for _, group := range groupCourses(s.coursesOf()) {
			first := slices.IndexFunc(group, func(c map[string]any) bool { return c != nil })
			base := group[first]
			courseID, name := recordString(base, "course_id"), recordString(base, "course_name")
			if slices.Contains(skipCourseIDs, courseID) {
				res.CoursesSkipped++
				continue
			}
			merged := s.merge(group, "course_id", courseMergeRules)
			if s.owners[first] == "" {
				diff, err := writeMerged(tx, "course", courseID, base, merged)
				if err != nil {
					return mapError(err)
				}
				noteChosen(courseID, merged)
				if len(diff) == 0 {
					res.CoursesSkipped++
					continue
				}
				updated = append(updated, name)
				for field, c := range diff {
					changes[fmt.Sprintf("course %s [%s]: %s", name, courseID, field)] = c
				}
			} else {
				source := maps.Clone(base)
				for _, v := range merged {
					source[v.Field] = v.Value
					if isPrivateColumn(v.Field) {
						source[v.Field] = map[string]any{s.owners[first]: v.Value}
					}
				}
				values, err := copiedCourseValues(source, s.owners[first], res.UniversityID)
				if err != nil {
					return err
				}
				if err := tx.Table("course").Create(values).Error; err != nil {
					return mapError(err)
				}
				added = append(added, recordString(source, "course_name"))
				addedBySlug[recordString(source, "slug")] = merged
			}
			note("course "+name+": ", merged)
		}
		if len(updated) > 0 {
			changes["courses_updated"] = change{New: updated}
		}
		if len(added) > 0 {
			var rows []struct{ CourseID, Slug string }
			if err := tx.Table("course").Select("course_id, slug").Where("university_id = ? AND slug IN ? AND deleted_at IS NULL",
				res.UniversityID, slices.Collect(maps.Keys(addedBySlug))).Scan(&rows).Error; err != nil {
				return err
			}
			var ids []string
			for _, row := range rows {
				ids = append(ids, row.CourseID)
				noteChosen(row.CourseID, addedBySlug[row.Slug])
			}
			changes["courses_added"] = change{New: added}
			changes["course_ids_added"] = change{New: ids}
		}
		res.CoursesCopied, res.CoursesUpdated = len(added), len(updated)
		if len(s.choices) > 0 {
			return domainerror.ErrUniversityInvalidInput // a choice names a field or source that is not there
		}
		if len(chosen) > 0 {
			changes["source_chosen"] = change{New: chosen}
		}
		if len(changes) == 0 {
			return nil
		}

		var names []string
		for i := range s.universities {
			if used[i] {
				names = append(names, partners[i])
			}
		}
		changes["source_partner"] = change{New: strings.Join(names, ", ")}
		changes["source_of_values"] = change{New: sourceOf}
		return logCopy(tx, res.UniversityID, changes)
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func partnerNames(s *mergeSources) []string {
	names := make([]string, len(s.universities))
	for i, u := range s.universities {
		names[i] = "Asterconsult"
		if s.owners[i] != "" {
			names[i] = firstNonBlank(strings.TrimSpace(recordString(u, "created_by_enterprise_name")), s.owners[i])
		}
	}
	return names
}

// writeMerged updates the columns of an Asterconsult record that differ and
// returns what changed. Other enterprises' private values on it are kept.
func writeMerged(tx *gorm.DB, table, id string, row map[string]any, merged []models.MergedValue) (copyChanges, error) {
	patch := map[string]any{}
	diff := copyChanges{}
	for _, v := range merged {
		current := columnValue(row, v.Field, "")
		if reflect.DeepEqual(v.Value, current) {
			continue
		}
		diff[v.Field] = change{Old: current, New: v.Value}
		patch[v.Field] = v.Value
		if isPrivateColumn(v.Field) {
			byOwner := map[string]any{}
			if stored, ok := row[v.Field].(map[string]any); ok {
				maps.Copy(byOwner, stored)
			}
			if byOwner[""] = v.Value; isBlank(v.Value) {
				delete(byOwner, "")
			}
			patch[v.Field] = byOwner
		}
	}
	if len(patch) == 0 {
		return nil, nil
	}
	values, err := databaseCopyValues(table, patch)
	if err != nil {
		return nil, err
	}
	idColumn, err := recordIDColumn(table)
	if err != nil {
		return nil, err
	}
	values["updated_at"] = gorm.Expr("now()")
	values["updated_version"] = gorm.Expr("updated_version + ?", 1)
	return diff, tx.Table(table).Where(idColumn+" = ?", id).Updates(values).Error
}
