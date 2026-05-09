package git

import "context"

func (g *Git) UpdateGitConfig(ctx context.Context, userId int, repoURL string, branch string, path string, authorName string, authorEmail string) error {
	config, err := g.SVC.Git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}
	config.RepoURL = repoURL
	config.Branch = branch
	config.Path = path
	config.AuthorName = authorName
	config.AuthorEmail = authorEmail
	return g.SVC.Git.SaveConfig(ctx, userId, config)
}
