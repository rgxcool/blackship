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
