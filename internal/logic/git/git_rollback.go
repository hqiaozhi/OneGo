package git

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

type RollbackResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (s *Git) GitRollback(ctx context.Context, userId int, hash string) (*RollbackResult, error) {
	g.Log().Infof(ctx, "Starting rollback to hash %s for user %d", hash, userId)
	
	// 1. 确保仓库已初始化
	if !s.SVC.Git.IsRepoInitialized(ctx, userId) {
		g.Log().Infof(ctx, "Repo not initialized, cloning for user %d", userId)
		if err := s.SVC.Git.Clone(ctx, userId); err != nil {
			g.Log().Errorf(ctx, "Clone failed for user %d: %v", userId, err)
			return nil, err
		}
		g.Log().Infof(ctx, "Clone success for user %d", userId)
	} else {
		// 2. 从远程拉取最新内容
		g.Log().Infof(ctx, "Pulling latest changes for user %d", userId)
		if err := s.SVC.Git.Pull(ctx, userId); err != nil {
			g.Log().Warningf(ctx, "Pull failed for user %d: %v, continuing with checkout", userId, err)
		} else {
			g.Log().Infof(ctx, "Pull success for user %d", userId)
		}
	}

	// 3. Checkout 到指定的 commit hash
	g.Log().Infof(ctx, "Checking out to hash %s for user %d", hash, userId)
	if err := s.SVC.Git.Checkout(ctx, userId, hash); err != nil {
		g.Log().Errorf(ctx, "Checkout failed for user %d: %v", userId, err)
		return nil, err
	}
	g.Log().Infof(ctx, "Checkout success to hash %s for user %d", hash, userId)

	// 4. 从仓库读取数据
	g.Log().Infof(ctx, "Reading bookmarks from repo for user %d", userId)
	data, err := s.SVC.Git.ReadBookmarksFromRepo(ctx, userId)
	if err != nil {
		g.Log().Errorf(ctx, "Read bookmarks failed for user %d: %v", userId, err)
		return nil, err
	}
	g.Log().Infof(ctx, "Read bookmarks success for user %d: %d categories, %d bookmarks", userId, len(data.Categories), len(data.Bookmarks))

	// 5. 将数据同步到本地数据库
	g.Log().Infof(ctx, "Syncing bookmarks to database for user %d", userId)
	if err := s.SVC.Git.DeserializeBookmarks(ctx, userId, data); err != nil {
		g.Log().Errorf(ctx, "Sync to database failed for user %d: %v", userId, err)
		return nil, err
	}
	g.Log().Infof(ctx, "Sync to database success for user %d", userId)

	return &RollbackResult{Success: true, Message: "Rollback success"}, nil
}
