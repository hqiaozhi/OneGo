package git

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/git/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) TestGitConnection(ctx context.Context, req *v1.TestGitConnectionReq) (res *v1.TestGitConnectionRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	err = c.gitLogic.TestGitConnection(ctx, int(userId), req.RepoURL)
	if err != nil {
		return &v1.TestGitConnectionRes{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &v1.TestGitConnectionRes{
		Success: true,
		Message: "连接测试成功",
	}, nil
}
