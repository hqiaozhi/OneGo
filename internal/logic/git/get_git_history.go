package git

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

type CommitInfo struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
	Author  string `json:"author"`
	Time    string `json:"time"`
}

func (s *Git) GetGitHistory(ctx context.Context, userId int, limit int) ([]*CommitInfo, error) {
	if limit <= 0 {
		limit = 20
	}

	// 自动初始化/拉取仓库
	if !s.SVC.Git.IsRepoInitialized(ctx, userId) {
		g.Log().Infof(ctx, "Repo not initialized, attempting to clone for user %d", userId)
		if err := s.SVC.Git.Clone(ctx, userId); err != nil {
			g.Log().Warningf(ctx, "Clone failed for user %d: %v, still trying to get local history", userId, err)
		} else {
			g.Log().Infof(ctx, "Clone success for user %d", userId)
		}
	} else {
		g.Log().Infof(ctx, "Attempting to pull latest changes for user %d", userId)
		if err := s.SVC.Git.Pull(ctx, userId); err != nil {
			g.Log().Warningf(ctx, "Pull failed for user %d: %v, still trying to get history", userId, err)
		} else {
			g.Log().Infof(ctx, "Pull success for user %d", userId)
		}
	}

	commits, err := s.SVC.Git.GetLog(ctx, userId, limit)
	if err != nil {
		return nil, err
	}

	result := make([]*CommitInfo, 0, len(commits))
	for _, c := range commits {
		result = append(result, &CommitInfo{
			Hash:    c.Hash,
			Message: c.Message,
			Author:  c.Author,
			Time:    c.Time,
		})
	}
	return result, nil
}
