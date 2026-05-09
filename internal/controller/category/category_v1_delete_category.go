package category

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/category/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) DeleteCategory(ctx context.Context, req *v1.DeleteCategoryReq) (res *v1.DeleteCategoryRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	err = c.categoryLogic.DeleteCategory(ctx, int(userId), req.Id)
	if err != nil {
		return nil, err
	}

	return &v1.DeleteCategoryRes{}, nil
}
