package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) BatchMoveBookmarks(ctx context.Context, req *v1.BatchMoveBookmarksReq) (res *v1.BatchMoveBookmarksRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.bookmarkLogic.BatchMove(ctx, int(userId), req.Ids, req.NewCategoryId)
	if err != nil {
		return nil, err
	}

	return &v1.BatchMoveBookmarksRes{
		MovedCount: result.MovedCount,
	}, nil
}
