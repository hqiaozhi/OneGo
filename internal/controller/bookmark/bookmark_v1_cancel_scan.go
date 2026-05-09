package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) CancelScan(ctx context.Context, req *v1.CancelScanReq) (res *v1.CancelScanRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	success := c.bookmarkLogic.CancelScanTask(int(userId))
	return &v1.CancelScanRes{
		Success: success,
	}, nil
}
