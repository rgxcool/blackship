package persistent

import (
	"encoding/json"
	"testing"
)

func TestWithCopySourcePartner(t *testing.T) {
	for _, test := range []struct {
		name        string
		action      string
		changes     string
		partnerName string
		wantPartner string
	}{
		{
			name:        "fills missing partner name for old copy log",
			action:      "COPY",
			changes:     `{"university_created":{"new":true},"source_enterprise_id":{"new":"kiec"}}`,
			partnerName: "KIEC",
			wantPartner: "KIEC",
		},
		{
			name:        "preserves partner name saved with copy log",
			action:      "COPY",
			changes:     `{"source_partner":{"new":"Original Partner"}}`,
			partnerName: "KIEC",
			wantPartner: "Original Partner",
		},
		{
			name:        "does not modify non-copy log",
			action:      "UPDATE",
			changes:     `{"website":{"new":"https://example.com"}}`,
			partnerName: "KIEC",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := withCopySourcePartner(test.action, json.RawMessage(test.changes), test.partnerName)
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(got, &fields); err != nil {
				t.Fatal(err)
			}
			var sourcePartner struct {
				New string `json:"new"`
			}
			if err := json.Unmarshal(fields["source_partner"], &sourcePartner); err != nil && test.wantPartner != "" {
				t.Fatal(err)
			}
			if sourcePartner.New != test.wantPartner {
				t.Fatalf("source partner = %q, want %q", sourcePartner.New, test.wantPartner)
			}
		})
	}
}

func TestActivityLogSearchPatternEscapesWildcards(t *testing.T) {
	if got, want := activityLogSearchPattern(`a%_\b`), `%a\%\_\\b%`; got != want {
		t.Fatalf("search pattern = %q, want %q", got, want)
	}
}
