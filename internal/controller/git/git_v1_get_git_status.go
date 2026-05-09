package git

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/git/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GetGitStatus(ctx context.Context, req *v1.GetGitStatusReq) (res *v1.GetGitStatusRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	status, err := c.gitLogic.GetGitStatus(ctx, int(userId))
	if err != nil {
		return nil, err
	}

	return &v1.GetGitStatusRes{
		Synced:   status.Synced,
		Status:   status.Status,
		LastSync: status.LastSync,
	}, nil
}
