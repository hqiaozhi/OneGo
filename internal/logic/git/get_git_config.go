package git

import "context"

type GitConfigInfo struct {
	RepoURL     string `json:"repoUrl"`
	PublicKey   string `json:"publicKey"`
	Branch      string `json:"branch"`
	Path        string `json:"path"`
	AuthorName  string `json:"authorName"`
	AuthorEmail string `json:"authorEmail"`
}

func (g *Git) GetGitConfig(ctx context.Context, userId int) (*GitConfigInfo, error) {
	config, err := g.SVC.Git.GetConfig(ctx, userId)
	if err != nil {
		return nil, err
	}
	return &GitConfigInfo{
		RepoURL:     config.RepoURL,
		PublicKey:   config.PublicKey,
		Branch:      config.Branch,
		Path:        config.Path,
		AuthorName:  config.AuthorName,
		AuthorEmail: config.AuthorEmail,
	}, nil
}
