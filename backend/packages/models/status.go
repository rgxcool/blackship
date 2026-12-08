package models

type Status string

const (
	StatusDraft     Status = "DRAFT"
	StatusPublished Status = "PUBLISHED"
)

func (s Status) IsValid() bool {
	return s == StatusDraft || s == StatusPublished
}
