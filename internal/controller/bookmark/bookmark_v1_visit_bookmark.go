package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) VisitBookmark(ctx context.Context, req *v1.VisitBookmarkReq) (res *v1.VisitBookmarkRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	err = c.bookmarkLogic.VisitBookmark(ctx, int(userId), req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.VisitBookmarkRes{}, nil
}
