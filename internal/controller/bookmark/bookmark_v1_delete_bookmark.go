package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) DeleteBookmark(ctx context.Context, req *v1.DeleteBookmarkReq) (res *v1.DeleteBookmarkRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	err = c.bookmarkLogic.DeleteBookmark(ctx, int(userId), req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.DeleteBookmarkRes{}, nil
}
