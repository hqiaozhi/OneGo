package git

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/git/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GetGitConfig(ctx context.Context, req *v1.GetGitConfigReq) (res *v1.GetGitConfigRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	config, err := c.gitLogic.GetGitConfig(ctx, int(userId))
	if err != nil {
		return nil, err
	}

	return &v1.GetGitConfigRes{
		Config: &v1.GitConfig{
			RepoURL:     config.RepoURL,
			PrivateKey:  config.PrivateKey,
			PublicKey:   config.PublicKey,
			Branch:      config.Branch,
			AuthorName:  config.AuthorName,
			AuthorEmail: config.AuthorEmail,
		},
	}, nil
}
