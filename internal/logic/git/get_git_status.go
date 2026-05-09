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
	return &GitStatusInfo{
		Synced:   synced,
		Status:   status,
		LastSync: lastSync,
	}, nil
}
