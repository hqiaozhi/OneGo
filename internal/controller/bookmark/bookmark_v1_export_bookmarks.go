package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) ExportBookmarks(ctx context.Context, req *v1.ExportBookmarksReq) (res *v1.ExportBookmarksRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.bookmarkLogic.ExportBookmarks(ctx, int(userId), req.CategoryId, req.Ids, req.Format)
	if err != nil {
		return nil, err
	}

	return &v1.ExportBookmarksRes{
		Data:     result.Data,
		Filename: result.Filename,
		Format:   result.Format,
	}, nil
}
