package git

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/git/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) UpdateGitConfig(ctx context.Context, req *v1.UpdateGitConfigReq) (res *v1.UpdateGitConfigRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	err = c.gitLogic.UpdateGitConfig(ctx, int(userId), req.RepoURL, req.Branch, req.Path, req.AuthorName, req.AuthorEmail)
	if err != nil {
		return nil, err
	}

	return &v1.UpdateGitConfigRes{}, nil
}
