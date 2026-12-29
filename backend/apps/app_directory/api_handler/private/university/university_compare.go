package privateuniversity

import (
	"context"

	"common"
	"mapper/rest_mapper"
	"models"
)

func (h *Controller) HandleCompareUniversity(ctx context.Context, in *rest_mapper.GetUniversityByIDRequest) (*common.Response[models.UniversityComparison], error) {
	res, err := h.svc.Compare(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	return common.OK(*res), nil
}

type SaveUniversitySummaryPayload struct {
	ID            string               `json:"id" minLength:"1" maxLength:"16"`
	Version       string               `json:"version" minLength:"1" maxLength:"64" doc:"From compare-university"`
	SkipCourseIDs []string             `json:"skip_course_ids,omitempty" maxItems:"5000"`
	Choices       []models.MergeChoice `json:"choices,omitempty" maxItems:"5000"`
}

func (h *Controller) HandleSaveUniversitySummary(ctx context.Context, in *common.Request[SaveUniversitySummaryPayload]) (*common.Response[models.UniversityCopyResult], error) {
	res, err := h.svc.SaveMerged(ctx, in.Body.ID, in.Body.Version, in.Body.SkipCourseIDs, in.Body.Choices)
	if err != nil {
		return nil, err
	}
	return common.OK(*res), nil
}
