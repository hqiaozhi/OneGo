package git

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
	ggit "github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

func (git *Git) getSSHAuth(ctx context.Context, userId int) (*ssh.PublicKeys, error) {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return nil, err
	}

	if config.PrivateKey == "" {
		return nil, nil
	}
	auth, err := ssh.NewPublicKeys("git", []byte(config.PrivateKey), "")
	if err != nil {
		g.Log().Warningf(ctx, "create ssh auth failed: %v", err)
		return nil, nil
	}
	return auth, nil
}

func (git *Git) Clone(ctx context.Context, userId int) error {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}

	if config.RepoURL == "" {
		return fmt.Errorf("repo url not configured")
	}

	session := git.getSession(userId)
	if session != nil && session.cloned && session.repo != nil {
		g.Log().Infof(ctx, "repo already exists in memory for user %d, skip clone", userId)
		return nil
	}

	session = git.getOrCreateSession(userId)
	session.fs = memfs.New()
	session.storer = memory.NewStorage()

	auth, err := git.getSSHAuth(ctx, userId)
	if err != nil {
		return err
	}

	cloneOptions := &ggit.CloneOptions{
		URL:           config.RepoURL,
		ReferenceName: plumbing.NewBranchReferenceName(config.Branch),
		SingleBranch:  true,
		Auth:          auth,
	}

	repo, err := ggit.Clone(session.storer, session.fs, cloneOptions)
	if err != nil {
		return fmt.Errorf("clone repo failed: %w", err)
	}

	session.repo = repo
	session.cloned = true
	g.Log().Infof(ctx, "clone repo success in memory for user %d", userId)
	return nil
}

func (git *Git) Pull(ctx context.Context, userId int) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	worktree, err := session.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}

	auth, err := git.getSSHAuth(ctx, userId)
	if err != nil {
		return err
	}

	pullOptions := &ggit.PullOptions{
		ReferenceName: plumbing.NewBranchReferenceName(config.Branch),
		SingleBranch:  true,
		Auth:          auth,
	}

	err = worktree.Pull(pullOptions)
	if err != nil && err != ggit.NoErrAlreadyUpToDate {
		return fmt.Errorf("pull failed: %w", err)
	}

	g.Log().Infof(ctx, "pull success for user %d", userId)
	return nil
}

func (git *Git) Push(ctx context.Context, userId int, message string) error {
	if err := git.Add(ctx, userId, "."); err != nil {
		return err
	}
	if err := git.Commit(ctx, userId, message); err != nil {
		return err
	}

	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}

	auth, err := git.getSSHAuth(ctx, userId)
	if err != nil {
		return err
	}

	session := git.getSession(userId)
	pushOptions := &ggit.PushOptions{
		RemoteName: "origin",
		RefSpecs: []gitconfig.RefSpec{
			gitconfig.RefSpec(fmt.Sprintf("refs/heads/%s:refs/heads/%s", config.Branch, config.Branch)),
		},
		Auth: auth,
	}

	err = session.repo.Push(pushOptions)
	if err != nil {
		return fmt.Errorf("push failed: %w", err)
	}

	g.Log().Infof(ctx, "push success for user %d", userId)
	return nil
}

func (git *Git) Add(ctx context.Context, userId int, filePath string) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	worktree, err := session.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	_, err = worktree.Add(filePath)
	if err != nil {
		return fmt.Errorf("add file failed: %w", err)
	}

	return nil
}

func (git *Git) Commit(ctx context.Context, userId int, message string) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	worktree, err := session.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	status, err := worktree.Status()
	if err != nil {
		return fmt.Errorf("get status failed: %w", err)
	}

	if status.IsClean() {
		g.Log().Infof(ctx, "nothing to commit for user %d", userId)
		return nil
	}

	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}

	if message == "" {
		message = fmt.Sprintf("auto commit at %s", gtime.Now().Format("2006-01-02 15:04:05"))
	}

	_, err = worktree.Commit(message, &ggit.CommitOptions{
		Author: &object.Signature{
			Name:  config.AuthorName,
			Email: config.AuthorEmail,
			When:  gtime.Now().Time,
		},
	})
	if err != nil {
		return fmt.Errorf("commit failed: %w", err)
	}

	g.Log().Infof(ctx, "commit success for user %d", userId)
	return nil
}

func (git *Git) WriteString(ctx context.Context, userId int, filePath string, content string) error {
	return git.WriteFile(ctx, userId, filePath, []byte(content))
}

func (git *Git) ReadString(ctx context.Context, userId int, filePath string) (string, error) {
	data, err := git.ReadFile(ctx, userId, filePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (git *Git) InitRepo(ctx context.Context, userId int) error {
	session := git.getSession(userId)
	if session != nil && session.cloned {
		g.Log().Infof(ctx, "repo already initialized for user %d", userId)
		return nil
	}

	session = git.getOrCreateSession(userId)
	session.fs = memfs.New()
	session.storer = memory.NewStorage()

	repo, err := ggit.Init(session.storer, session.fs)
	if err != nil {
		return fmt.Errorf("init repo failed: %w", err)
	}

	session.repo = repo
	session.cloned = true

	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}

	if config.RepoURL != "" {
		_, err = session.repo.CreateRemote(&gitconfig.RemoteConfig{
			Name: "origin",
			URLs: []string{config.RepoURL},
		})
		if err != nil {
			g.Log().Warningf(ctx, "create remote failed: %v", err)
		}
	}

	g.Log().Infof(ctx, "init repo success in memory for user %d", userId)
	return nil
}

func (git *Git) IsRepoInitialized(ctx context.Context, userId int) bool {
	session := git.getSession(userId)
	return session != nil && session.repo != nil && session.cloned
}

func (git *Git) WriteFile(ctx context.Context, userId int, filePath string, content []byte) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(filePath)
	dir := filepath.Dir(cleanPath)

	if dir != "." && dir != "" {
		if err := session.fs.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create dir failed: %w", err)
		}
	}

	file, err := session.fs.Create(cleanPath)
	if err != nil {
		return fmt.Errorf("create file failed: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			g.Log().Warningf(ctx, "close file failed: %v", err)
		}
	}()

	_, err = file.Write(content)
	if err != nil {
		return fmt.Errorf("write content failed: %w", err)
	}

	g.Log().Infof(ctx, "write file success: %s for user %d", filePath, userId)
	return nil
}

func (git *Git) ReadFile(ctx context.Context, userId int, filePath string) ([]byte, error) {
	if !git.IsRepoInitialized(ctx, userId) {
		return nil, fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(filePath)
	file, err := session.fs.Open(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("open file failed: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			g.Log().Warningf(ctx, "close file failed: %v", err)
		}
	}()

	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read file failed: %w", err)
	}

	return content, nil
}

func (git *Git) Mkdir(ctx context.Context, userId int, dirPath string) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(dirPath)
	if err := session.fs.MkdirAll(cleanPath, 0755); err != nil {
		return fmt.Errorf("create dir failed: %w", err)
	}

	g.Log().Infof(ctx, "mkdir success: %s for user %d", dirPath, userId)
	return nil
}

func (git *Git) MkdirAll(ctx context.Context, userId int, dirPath string) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(dirPath)
	if err := session.fs.MkdirAll(cleanPath, 0755); err != nil {
		return fmt.Errorf("create dirs failed: %w", err)
	}

	g.Log().Infof(ctx, "mkdirall success: %s for user %d", dirPath, userId)
	return nil
}

func (git *Git) Remove(ctx context.Context, userId int, filePath string) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(filePath)
	if err := session.fs.Remove(cleanPath); err != nil {
		return fmt.Errorf("remove failed: %w", err)
	}

	g.Log().Infof(ctx, "remove success: %s for user %d", filePath, userId)
	return nil
}

func (git *Git) RemoveAll(ctx context.Context, userId int, dirPath string) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(dirPath)
	if err := util.RemoveAll(session.fs, cleanPath); err != nil {
		return fmt.Errorf("remove all failed: %w", err)
	}

	g.Log().Infof(ctx, "removeall success: %s for user %d", dirPath, userId)
	return nil
}

func (git *Git) ListDir(ctx context.Context, userId int, dirPath string) ([]string, error) {
	if !git.IsRepoInitialized(ctx, userId) {
		return nil, fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(dirPath)
	files, err := session.fs.ReadDir(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("list dir failed: %w", err)
	}

	var fileNames []string
	for _, file := range files {
		fileNames = append(fileNames, file.Name())
	}

	g.Log().Infof(ctx, "listdir success: %s (%d items) for user %d", dirPath, len(fileNames), userId)
	return fileNames, nil
}

func (git *Git) IsDir(ctx context.Context, userId int, filePath string) bool {
	if !git.IsRepoInitialized(ctx, userId) {
		return false
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(filePath)
	stat, err := session.fs.Stat(cleanPath)
	if err != nil {
		return false
	}
	return stat.IsDir()
}

func (git *Git) IsFile(ctx context.Context, userId int, filePath string) bool {
	if !git.IsRepoInitialized(ctx, userId) {
		return false
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(filePath)
	stat, err := session.fs.Stat(cleanPath)
	if err != nil {
		return false
	}
	return !stat.IsDir()
}

func (git *Git) Exists(ctx context.Context, userId int, filePath string) bool {
	if !git.IsRepoInitialized(ctx, userId) {
		return false
	}

	session := git.getSession(userId)
	cleanPath := filepath.Clean(filePath)
	_, err := session.fs.Stat(cleanPath)
	return err == nil
}

func (git *Git) GetStatus(ctx context.Context, userId int) (string, error) {
	if !git.IsRepoInitialized(ctx, userId) {
		return "", fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	worktree, err := session.repo.Worktree()
	if err != nil {
		return "", fmt.Errorf("get worktree failed: %w", err)
	}

	status, err := worktree.Status()
	if err != nil {
		return "", fmt.Errorf("get status failed: %w", err)
	}

	return status.String(), nil
}

func (git *Git) GetLog(ctx context.Context, userId int, limit int) ([]CommitInfo, error) {
	if !git.IsRepoInitialized(ctx, userId) {
		return nil, fmt.Errorf("repo not initialized")
	}

	if limit <= 0 {
		limit = 10
	}

	session := git.getSession(userId)
	logOpts := &ggit.LogOptions{
		All: true,
	}

	commits, err := session.repo.Log(logOpts)
	if err != nil {
		return nil, fmt.Errorf("get log failed: %w", err)
	}
	defer commits.Close()

	var commitInfos []CommitInfo
	count := 0
	for {
		commit, err := commits.Next()
		if err != nil {
			break
		}
		if count >= limit {
			break
		}

		commitInfos = append(commitInfos, CommitInfo{
			Hash:    commit.Hash.String(),
			Message: commit.Message,
			Author:  fmt.Sprintf("%s <%s>", commit.Author.Name, commit.Author.Email),
			Time:    commit.Author.When.Format("2006-01-02 15:04:05"),
		})
		count++
	}

	return commitInfos, nil
}

func (git *Git) Reset(ctx context.Context, userId int) error {
	git.mu.Lock()
	defer git.mu.Unlock()

	if session, ok := git.sessions[userId]; ok {
		session.repo = nil
		session.fs = memfs.New()
		session.storer = memory.NewStorage()
		session.cloned = false
	}
	g.Log().Infof(ctx, "repo reset success for user %d", userId)
	return nil
}

func (git *Git) Checkout(ctx context.Context, userId int, branch string) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	worktree, err := session.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	err = worktree.Checkout(&ggit.CheckoutOptions{
		Branch: plumbing.NewBranchReferenceName(branch),
	})
	if err != nil {
		return fmt.Errorf("checkout branch failed: %w", err)
	}

	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}
	config.Branch = branch
	if err := git.SaveConfig(ctx, userId, config); err != nil {
		g.Log().Warningf(ctx, "save config after checkout failed: %v", err)
	}

	g.Log().Infof(ctx, "checkout to branch %s success for user %d", branch, userId)
	return nil
}
