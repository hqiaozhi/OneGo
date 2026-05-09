package overview

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/overview/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GetOverview(ctx context.Context, req *v1.GetOverviewReq) (res *v1.GetOverviewRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	return c.overviewLogic.GetOverview(ctx, int(userId))
}
