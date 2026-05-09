package git

import "context"

type CommitInfo struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
	Author  string `json:"author"`
	Time    string `json:"time"`
}

func (g *Git) GetGitHistory(ctx context.Context, userId int, limit int) ([]*CommitInfo, error) {
	if limit <= 0 {
		limit = 20
	}

	commits, err := g.SVC.Git.GetLog(ctx, userId, limit)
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
