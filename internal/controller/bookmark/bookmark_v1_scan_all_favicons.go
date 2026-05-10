package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) ScanAllFavicons(ctx context.Context, req *v1.ScanAllFaviconsReq) (res *v1.ScanAllFaviconsRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.bookmarkLogic.ScanAllFavicons(ctx, int(userId), req.Mode)
	if err != nil {
		return nil, err
	}

	return &v1.ScanAllFaviconsRes{
		TaskID:     result.TaskID,
		IsNewTask:  result.IsNewTask,
		TotalCount: result.TotalCount,
	}, nil
}
