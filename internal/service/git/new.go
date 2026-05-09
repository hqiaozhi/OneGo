package git

import (
	"context"
	"sync"
	"time"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/memfs"
	ggit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/urfave/cli/v3"
)

type gitSession struct {
	repo   *ggit.Repository
	fs     billy.Filesystem
	storer *memory.Storage
	cloned bool
}

type Git struct {
	ctx         context.Context
	cliCmd      *cli.Command
	sessions    map[int]*gitSession
	mu          sync.RWMutex
	syncTicker  *time.Ticker
	syncStop    chan struct{}
	syncStarted bool
}

func New(ctx context.Context, cmd *cli.Command) GitService {
	return &Git{
		ctx:      ctx,
		cliCmd:   cmd,
		sessions: make(map[int]*gitSession),
		syncStop: make(chan struct{}),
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

// StartAutoSync 启动自动同步，每12小时同步一次
func (git *Git) StartAutoSync() {
	if git.syncStarted {
		g.Log().Infof(git.ctx, "Auto sync already started")
		return
	}

	git.syncStarted = true
	git.syncTicker = time.NewTicker(12 * time.Hour)

	go func() {
		g.Log().Infof(git.ctx, "Auto sync started, will sync every 12 hours")
		for {
			select {
			case <-git.syncTicker.C:
				g.Log().Infof(git.ctx, "Auto sync triggered")
				git.performAutoSync()
			case <-git.syncStop:
				g.Log().Infof(git.ctx, "Auto sync stopped")
				return
			}
		}
	}()
}

// StopAutoSync 停止自动同步
func (git *Git) StopAutoSync() {
	if git.syncTicker != nil {
		git.syncTicker.Stop()
	}
	close(git.syncStop)
	git.syncStarted = false
}
