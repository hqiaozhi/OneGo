package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) BatchDeleteBookmarks(ctx context.Context, req *v1.BatchDeleteBookmarksReq) (res *v1.BatchDeleteBookmarksRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.bookmarkLogic.BatchDelete(ctx, int(userId), req.Ids)
	if err != nil {
		return nil, err
	}

	return &v1.BatchDeleteBookmarksRes{
		DeletedCount: result.DeletedCount,
	}, nil
}
