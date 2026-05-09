package git

import (
	"context"

	"OneGo/internal/dao"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type SyncResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (s *Git) GitSync(ctx context.Context, userId int, message string) (*SyncResult, error) {
	if message == "" {
		message = "Sync bookmarks"
	}

	if !s.SVC.Git.IsRepoInitialized(ctx, userId) {
		err := s.SVC.Git.InitRepo(ctx, userId)
		if err != nil {
			return &SyncResult{Success: false, Message: "Init repo failed: " + err.Error()}, err
		}
	}

	err := s.SVC.Git.Pull(ctx, userId)
	if err != nil {
		return &SyncResult{Success: false, Message: "Pull failed: " + err.Error()}, err
	}

	// 从仓库读取并导入书签（如果有）
	err = s.SVC.Git.SyncBookmarksFromRepo(ctx, userId)
	if err != nil {
		g.Log().Warningf(ctx, "Import bookmarks from repo failed: %v", err)
	}

	// 将本地书签写入仓库
	err = s.SVC.Git.SyncBookmarksToRepo(ctx, userId)
	if err != nil {
		return &SyncResult{Success: false, Message: "Write bookmarks failed: " + err.Error()}, err
	}

	err = s.SVC.Git.Commit(ctx, userId, message)
	if err != nil {
		return &SyncResult{Success: false, Message: "Commit failed: " + err.Error()}, err
	}

	err = s.SVC.Git.Push(ctx, userId, message)
	if err != nil {
		return &SyncResult{Success: false, Message: "Push failed: " + err.Error()}, err
	}

	// 更新最后同步时间
	_, err = dao.GitConfigs.Ctx(ctx).
		Where(dao.GitConfigs.Columns().UserId, userId).
		Data(g.Map{
			dao.GitConfigs.Columns().LastSyncAt: gtime.Now(),
		}).
		Update()
	if err != nil {
		g.Log().Warningf(ctx, "Failed to update last sync time: %v", err)
	}

	return &SyncResult{Success: true, Message: "Sync success"}, nil
}
