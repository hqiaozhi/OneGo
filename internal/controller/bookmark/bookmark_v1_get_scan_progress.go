package bookmark

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"OneGo/api/bookmark/v1"
	"OneGo/internal/controller/auth"
)

func (c *ControllerV1) GetScanProgress(ctx context.Context, req *v1.GetScanProgressReq) (res *v1.GetScanProgressRes, err error) {
	userId := auth.GetUserIdFromContext(ctx)
	if userId == 0 {
		return nil, gerror.New("未登录")
	}

	task, exists := c.bookmarkLogic.GetScanTaskProgress(int(userId))
	if !exists {
		return nil, gerror.New("没有进行中的扫描任务")
	}

	return &v1.GetScanProgressRes{
		TaskID:        task.TaskID,
		Status:        string(task.Status),
		TotalCount:    task.TotalCount,
		ScannedCount:  task.ScannedCount,
		FailedCount:   task.FailedCount,
		CurrentIndex:  task.CurrentIndex,
		CurrentURL:    task.CurrentURL,
		Error:         task.Error,
	}, nil
}
