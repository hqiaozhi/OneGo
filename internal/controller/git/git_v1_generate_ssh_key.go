package git

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/git/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GenerateSSHKey(ctx context.Context, req *v1.GenerateSSHKeyReq) (res *v1.GenerateSSHKeyRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	publicKey, _, err := c.gitLogic.GenerateSSHKey(ctx, int(userId), req.AuthorName, req.AuthorEmail)
	if err != nil {
		return nil, err
	}

	return &v1.GenerateSSHKeyRes{
		PublicKey: publicKey,
	}, nil
}
