package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) UpdateBookmark(ctx context.Context, req *v1.UpdateBookmarkReq) (res *v1.UpdateBookmarkRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	err = c.bookmarkLogic.UpdateBookmark(ctx, int(userId), req.Id, req.CategoryId, req.Name, req.Url, req.Description, req.Icon, req.Tags, req.IsPublic, req.Sort)
	if err != nil {
		return nil, err
	}

	return &v1.UpdateBookmarkRes{}, nil
}
