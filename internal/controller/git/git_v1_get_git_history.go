package git

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/git/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GetGitHistory(ctx context.Context, req *v1.GetGitHistoryReq) (res *v1.GetGitHistoryRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	history, err := c.gitLogic.GetGitHistory(ctx, int(userId), req.Limit)
	if err != nil {
		return nil, err
	}

	res = &v1.GetGitHistoryRes{
		List: make([]*v1.CommitInfo, 0, len(history)),
	}
	for _, item := range history {
		res.List = append(res.List, &v1.CommitInfo{
			Hash:    item.Hash,
			Message: item.Message,
			Author:  item.Author,
			Time:    item.Time,
		})
	}
	return res, nil
}
