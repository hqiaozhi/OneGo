package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) DeleteAllBookmarks(ctx context.Context, req *v1.DeleteAllBookmarksReq) (res *v1.DeleteAllBookmarksRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.bookmarkLogic.DeleteAll(ctx, int(userId))
	if err != nil {
		return nil, err
	}

	return &v1.DeleteAllBookmarksRes{
		DeletedCount: result.DeletedCount,
	}, nil
}
