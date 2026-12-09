package activitylog

import (
	"context"

	"common"
	port "directory/port/activity_log_port"
	"mapper/rest_mapper"
)

type Controller struct {
	usecase port.ActivityLogUsecase
}

func NewController(usecase port.ActivityLogUsecase) *Controller {
	return &Controller{usecase: usecase}
}

func (c *Controller) HandleList(ctx context.Context, input *rest_mapper.ActivityLogListRequest) (*common.Response[rest_mapper.ActivityLogListResponse], error) {
	result, err := c.usecase.List(ctx, input.ToFilter())
	if err != nil {
		return nil, err
	}
	return common.OK(rest_mapper.ToActivityLogListResponse(result.Items, result.Total, result.Page, result.Limit)), nil
}
