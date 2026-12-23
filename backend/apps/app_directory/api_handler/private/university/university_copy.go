package privateuniversity

import (
	"context"

	"common"
	"models"
)

type CopyUniversityPayload struct {
	ID        string   `json:"id" minLength:"1" maxLength:"16"`
	CourseIDs []string `json:"course_ids" maxItems:"1000"`
}

func (h *Controller) HandleCopyUniversity(ctx context.Context, in *common.Request[CopyUniversityPayload]) (*common.Response[models.UniversityCopyResult], error) {
	res, err := h.svc.CopyToAsterconsult(ctx, in.Body.ID, in.Body.CourseIDs)
	if err != nil {
		return nil, err
	}
	return common.OK(*res), nil
}
