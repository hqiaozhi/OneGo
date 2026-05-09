package git

import "context"

func (g *Git) GenerateSSHKey(ctx context.Context, userId int, authorName, authorEmail string) (string, string, error) {
	return g.SVC.Git.GenerateSSHKey(ctx, userId, authorName, authorEmail)
}

func (g *Git) TestGitConnection(ctx context.Context, userId int, repoURL string) error {
	return g.SVC.Git.TestConnection(ctx, userId, repoURL)
}
