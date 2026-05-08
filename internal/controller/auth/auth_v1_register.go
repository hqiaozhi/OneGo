package auth

import (
	"context"

	v1 "OneGo/api/auth/v1"

	"github.com/gogf/gf/v2/errors/gerror"
)

func (c *ControllerV1) Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error) {
	if !c.authLogic.SVC.Cmd.Bool("enroll") {
		return nil, gerror.New("enroll mode is not supported")
	}
	userId, err := c.authLogic.Register(ctx, req.Username, req.Password, req.Nickname, req.Email)
	if err != nil {
		return nil, err
	}
	return &v1.RegisterRes{UserId: userId}, nil
}
