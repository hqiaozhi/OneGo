package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) FetchFavicon(ctx context.Context, req *v1.FetchFaviconReq) (res *v1.FetchFaviconRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.bookmarkLogic.FetchFavicon(ctx, int(userId), req.Url)
	if err != nil {
		return nil, err
	}

	return &v1.FetchFaviconRes{
		Icon: result.Icon,
	}, nil
}
