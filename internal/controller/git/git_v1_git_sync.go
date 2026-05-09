package git

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/git/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GitSync(ctx context.Context, req *v1.GitSyncReq) (res *v1.GitSyncRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.gitLogic.GitSync(ctx, int(userId), req.Message)
	if err != nil {
		return &v1.GitSyncRes{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &v1.GitSyncRes{
		Success: result.Success,
		Message: result.Message,
	}, nil
}
