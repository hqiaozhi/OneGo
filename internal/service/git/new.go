package git

import (
	"context"
	"sync"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	ggit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/urfave/cli/v3"
)

type gitSession struct {
	repo   *ggit.Repository
	fs     billy.Filesystem
	storer *memory.Storage
	cloned bool
}

type Git struct {
	ctx      context.Context
	cliCmd   *cli.Command
	sessions map[int]*gitSession
	mu       sync.RWMutex
}

func New(ctx context.Context, cmd *cli.Command) GitService {
	return &Git{
		ctx:      ctx,
		cliCmd:   cmd,
		sessions: make(map[int]*gitSession),
	}
}

func (git *Git) getSession(userId int) *gitSession {
	git.mu.RLock()
	defer git.mu.RUnlock()
	return git.sessions[userId]
}

func (git *Git) getOrCreateSession(userId int) *gitSession {
	git.mu.Lock()
	defer git.mu.Unlock()

	if session, ok := git.sessions[userId]; ok {
		return session
	}

	session := &gitSession{
		fs:     memfs.New(),
		storer: memory.NewStorage(),
	}
	git.sessions[userId] = session
	return session
}
