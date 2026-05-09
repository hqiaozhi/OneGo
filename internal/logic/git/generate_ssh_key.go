package git

import "context"

func (g *Git) GenerateSSHKey(ctx context.Context, userId int) (string, error) {
	err := g.SVC.Git.GenerateSSHKey(ctx, userId)
	if err != nil {
		return "", err
	}
	return g.SVC.Git.GetPublicKey(ctx, userId)
}
