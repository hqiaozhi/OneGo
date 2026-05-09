package git

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/git/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GitRollback(ctx context.Context, req *v1.GitRollbackReq) (res *v1.GitRollbackRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	result, err := c.gitLogic.GitRollback(ctx, int(userId), req.Hash)
	if err != nil {
		return &v1.GitRollbackRes{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &v1.GitRollbackRes{
		Success: result.Success,
		Message: result.Message,
	}, nil
}
