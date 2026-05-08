package git

import (
	"context"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	ggit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/urfave/cli/v3"
)

type GitService interface {
	ConfigManager
	AuthManager
	RepoManager
}

type Git struct {
	ctx       context.Context
	cliCmd    *cli.Command
	config    *GitConfig
	repo      *ggit.Repository
	fs        billy.Filesystem
	storer    *memory.Storage
	hasCloned bool
}

func New(ctx context.Context, cmd *cli.Command) GitService {
	gitService := &Git{
		ctx:    ctx,
		cliCmd: cmd,
		config: &GitConfig{
			Branch:      "main",
			AuthorName:  "OneGo",
			AuthorEmail: "onego@example.com",
		},
		fs:     memfs.New(),
		storer: memory.NewStorage(),
	}
	gitService.loadConfig()
	return gitService
}
