package git

import (
	"context"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
)

type GitStatusInfo struct {
	Synced   bool   `json:"synced"`
	Status   string `json:"status"`
	LastSync string `json:"lastSync"`
}

func (g *Git) GetGitStatus(ctx context.Context, userId int) (*GitStatusInfo, error) {
	status, _ := g.SVC.Git.GetStatus(ctx, userId)

	// 获取最后同步时间
	var config entity.GitConfigs
	var lastSync string
	err := dao.GitConfigs.Ctx(ctx).Where(dao.GitConfigs.Columns().UserId, userId).Scan(&config)
	if err == nil && config.LastSyncAt != nil {
		lastSync = config.LastSyncAt.String()
	}

	synced := status == ""

	// 显示最后提交信息
	displayStatus := status
	if synced {
		// 尝试获取最后一个提交信息
		commits, _ := g.SVC.Git.GetLog(ctx, userId, 1)
		if len(commits) > 0 {
			lastCommit := commits[0]
			displayStatus = lastCommit.Message
		} else {
			displayStatus = "暂无提交记录"
		}
	}

	return &GitStatusInfo{
		Synced:   synced,
		Status:   displayStatus,
		LastSync: lastSync,
	}, nil
}
