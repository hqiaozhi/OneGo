package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) ImportBookmarks(ctx context.Context, req *v1.ImportBookmarksReq) (res *v1.ImportBookmarksRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.bookmarkLogic.ImportBookmarks(ctx, int(userId), req.CategoryId, req.Format, req.Data)
	if err != nil {
		return nil, err
	}

	return &v1.ImportBookmarksRes{
		ImportedCount: result.ImportedCount,
		SkippedCount:  result.SkippedCount,
		Errors:        result.Errors,
	}, nil
}
