package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) CreateBookmark(ctx context.Context, req *v1.CreateBookmarkReq) (res *v1.CreateBookmarkRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	id, err := c.bookmarkLogic.CreateBookmark(ctx, int(userId), req.CategoryId, req.Name, req.Url, req.Description, req.Icon, req.Tags, req.IsPublic, req.Sort)
	if err != nil {
		return nil, err
	}

	return &v1.CreateBookmarkRes{
		Id: int(id),
	}, nil
}
