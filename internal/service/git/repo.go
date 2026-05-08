package git

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-billy/v5/util"
	ggit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/go-git/go-git/v5/storage/memory"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

func (git *Git) getSSHAuth() *ssh.PublicKeys {
	if git.config.PrivateKey == "" {
		return nil
	}
	auth, err := ssh.NewPublicKeys("git", []byte(git.config.PrivateKey), "")
	if err != nil {
		g.Log().Warningf(git.ctx, "create ssh auth failed: %v", err)
		return nil
	}
	return auth
}

func (git *Git) Clone() error {
	if git.config.RepoURL == "" {
		return fmt.Errorf("repo url not configured")
	}

	if git.hasCloned && git.repo != nil {
		g.Log().Infof(git.ctx, "repo already exists in memory, skip clone")
		return nil
	}

	git.fs = memfs.New()
	git.storer = memory.NewStorage()

	cloneOptions := &ggit.CloneOptions{
		URL:           git.config.RepoURL,
		ReferenceName: plumbing.NewBranchReferenceName(git.config.Branch),
		SingleBranch:  true,
		Auth:          git.getSSHAuth(),
	}

	repo, err := ggit.Clone(git.storer, git.fs, cloneOptions)
	if err != nil {
		return fmt.Errorf("clone repo failed: %w", err)
	}

	git.repo = repo
	git.hasCloned = true
	g.Log().Infof(git.ctx, "clone repo success in memory")
	return nil
}

func (git *Git) Pull() error {
	if !git.IsRepoInitialized() {
		return fmt.Errorf("repo not initialized")
	}

	worktree, err := git.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	pullOptions := &ggit.PullOptions{
		ReferenceName: plumbing.NewBranchReferenceName(git.config.Branch),
		SingleBranch:  true,
		Auth:          git.getSSHAuth(),
	}

	err = worktree.Pull(pullOptions)
	if err != nil && err != ggit.NoErrAlreadyUpToDate {
		return fmt.Errorf("pull failed: %w", err)
	}

	g.Log().Infof(git.ctx, "pull success")
	return nil
}

func (git *Git) Push(message string) error {
	if err := git.Add("."); err != nil {
		return err
	}
	if err := git.Commit(message); err != nil {
		return err
	}

	pushOptions := &ggit.PushOptions{
		RemoteName: "origin",
		RefSpecs: []config.RefSpec{
			config.RefSpec(fmt.Sprintf("refs/heads/%s:refs/heads/%s", git.config.Branch, git.config.Branch)),
		},
		Auth: git.getSSHAuth(),
	}

	err := git.repo.Push(pushOptions)
	if err != nil {
		return fmt.Errorf("push failed: %w", err)
	}

	g.Log().Infof(git.ctx, "push success")
	return nil
}

func (git *Git) Add(filePath string) error {
	if !git.IsRepoInitialized() {
		return fmt.Errorf("repo not initialized")
	}

	worktree, err := git.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	_, err = worktree.Add(filePath)
	if err != nil {
		return fmt.Errorf("add file failed: %w", err)
	}

	return nil
}

func (git *Git) Commit(message string) error {
	if !git.IsRepoInitialized() {
		return fmt.Errorf("repo not initialized")
	}

	worktree, err := git.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	status, err := worktree.Status()
	if err != nil {
		return fmt.Errorf("get status failed: %w", err)
	}

	if status.IsClean() {
		g.Log().Infof(git.ctx, "nothing to commit")
		return nil
	}

	if message == "" {
		message = fmt.Sprintf("auto commit at %s", gtime.Now().Format("2006-01-02 15:04:05"))
	}

	_, err = worktree.Commit(message, &ggit.CommitOptions{
		Author: &object.Signature{
			Name:  git.config.AuthorName,
			Email: git.config.AuthorEmail,
			When:  gtime.Now().Time,
		},
	})
	if err != nil {
		return fmt.Errorf("commit failed: %w", err)
	}

	g.Log().Infof(git.ctx, "commit success")
	return nil
}

func (git *Git) WriteString(filePath string, content string) error {
	return git.WriteFile(filePath, []byte(content))
}

func (git *Git) ReadString(filePath string) (string, error) {
	data, err := git.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (git *Git) InitRepo() error {
	if git.IsRepoInitialized() {
		g.Log().Infof(git.ctx, "repo already initialized")
		return nil
	}

	git.fs = memfs.New()
	git.storer = memory.NewStorage()

	repo, err := ggit.Init(git.storer, git.fs)
	if err != nil {
		return fmt.Errorf("init repo failed: %w", err)
	}

	git.repo = repo
	git.hasCloned = true

	if git.config.RepoURL != "" {
		_, err = git.repo.CreateRemote(&config.RemoteConfig{
			Name: "origin",
			URLs: []string{git.config.RepoURL},
		})
		if err != nil {
			g.Log().Warningf(git.ctx, "create remote failed: %v", err)
		}
	}

	g.Log().Infof(git.ctx, "init repo success in memory")
	return nil
}

func (git *Git) IsRepoInitialized() bool {
	return git.repo != nil && git.hasCloned
}

func (git *Git) WriteFile(filePath string, content []byte) error {
	if !git.IsRepoInitialized() {
		return fmt.Errorf("repo not initialized")
	}

	cleanPath := filepath.Clean(filePath)
	dir := filepath.Dir(cleanPath)

	if dir != "." && dir != "" {
		if err := git.fs.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create dir failed: %w", err)
		}
	}

	file, err := git.fs.Create(cleanPath)
	if err != nil {
		return fmt.Errorf("create file failed: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			g.Log().Warningf(git.ctx, "close file failed: %v", err)
		}
	}()

	_, err = file.Write(content)
	if err != nil {
		return fmt.Errorf("write content failed: %w", err)
	}

	g.Log().Infof(git.ctx, "write file success: %s", filePath)
	return nil
}

func (git *Git) ReadFile(filePath string) ([]byte, error) {
	if !git.IsRepoInitialized() {
		return nil, fmt.Errorf("repo not initialized")
	}

	cleanPath := filepath.Clean(filePath)
	file, err := git.fs.Open(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("open file failed: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			g.Log().Warningf(git.ctx, "close file failed: %v", err)
		}
	}()

	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read file failed: %w", err)
	}

	return content, nil
}

func (git *Git) Mkdir(dirPath string) error {
	if !git.IsRepoInitialized() {
		return fmt.Errorf("repo not initialized")
	}

	cleanPath := filepath.Clean(dirPath)
	if err := git.fs.MkdirAll(cleanPath, 0755); err != nil {
		return fmt.Errorf("create dir failed: %w", err)
	}

	g.Log().Infof(git.ctx, "mkdir success: %s", dirPath)
	return nil
}

func (git *Git) MkdirAll(dirPath string) error {
	if !git.IsRepoInitialized() {
		return fmt.Errorf("repo not initialized")
	}

	cleanPath := filepath.Clean(dirPath)
	if err := git.fs.MkdirAll(cleanPath, 0755); err != nil {
		return fmt.Errorf("create dirs failed: %w", err)
	}

	g.Log().Infof(git.ctx, "mkdirall success: %s", dirPath)
	return nil
}

func (git *Git) Remove(filePath string) error {
	if !git.IsRepoInitialized() {
		return fmt.Errorf("repo not initialized")
	}

	cleanPath := filepath.Clean(filePath)
	if err := git.fs.Remove(cleanPath); err != nil {
		return fmt.Errorf("remove failed: %w", err)
	}

	g.Log().Infof(git.ctx, "remove success: %s", filePath)
	return nil
}

func (git *Git) RemoveAll(dirPath string) error {
	if !git.IsRepoInitialized() {
		return fmt.Errorf("repo not initialized")
	}

	cleanPath := filepath.Clean(dirPath)
	if err := util.RemoveAll(git.fs, cleanPath); err != nil {
		return fmt.Errorf("remove all failed: %w", err)
	}

	g.Log().Infof(git.ctx, "removeall success: %s", dirPath)
	return nil
}

func (git *Git) ListDir(dirPath string) ([]string, error) {
	if !git.IsRepoInitialized() {
		return nil, fmt.Errorf("repo not initialized")
	}

	cleanPath := filepath.Clean(dirPath)
	files, err := git.fs.ReadDir(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("list dir failed: %w", err)
	}

	var fileNames []string
	for _, file := range files {
		fileNames = append(fileNames, file.Name())
	}

	g.Log().Infof(git.ctx, "listdir success: %s (%d items)", dirPath, len(fileNames))
	return fileNames, nil
}

func (git *Git) IsDir(filePath string) bool {
	if !git.IsRepoInitialized() {
		return false
	}

	cleanPath := filepath.Clean(filePath)
	stat, err := git.fs.Stat(cleanPath)
	if err != nil {
		return false
	}
	return stat.IsDir()
}

func (git *Git) IsFile(filePath string) bool {
	if !git.IsRepoInitialized() {
		return false
	}

	cleanPath := filepath.Clean(filePath)
	stat, err := git.fs.Stat(cleanPath)
	if err != nil {
		return false
	}
	return !stat.IsDir()
}

func (git *Git) Exists(filePath string) bool {
	if !git.IsRepoInitialized() {
		return false
	}

	cleanPath := filepath.Clean(filePath)
	_, err := git.fs.Stat(cleanPath)
	return err == nil
}

func (git *Git) GetStatus() (string, error) {
	if !git.IsRepoInitialized() {
		return "", fmt.Errorf("repo not initialized")
	}

	worktree, err := git.repo.Worktree()
	if err != nil {
		return "", fmt.Errorf("get worktree failed: %w", err)
	}

	status, err := worktree.Status()
	if err != nil {
		return "", fmt.Errorf("get status failed: %w", err)
	}

	return status.String(), nil
}

func (git *Git) GetLog(limit int) ([]CommitInfo, error) {
	if !git.IsRepoInitialized() {
		return nil, fmt.Errorf("repo not initialized")
	}

	if limit <= 0 {
		limit = 10
	}

	logOpts := &ggit.LogOptions{
		All: true,
	}

	commits, err := git.repo.Log(logOpts)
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

func (git *Git) Reset() error {
	git.repo = nil
	git.fs = memfs.New()
	git.storer = memory.NewStorage()
	git.hasCloned = false
	g.Log().Infof(git.ctx, "repo reset success")
	return nil
}

func (git *Git) Checkout(branch string) error {
	if !git.IsRepoInitialized() {
		return fmt.Errorf("repo not initialized")
	}

	worktree, err := git.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	err = worktree.Checkout(&ggit.CheckoutOptions{
		Branch: plumbing.NewBranchReferenceName(branch),
	})
	if err != nil {
		return fmt.Errorf("checkout branch failed: %w", err)
	}

	git.config.Branch = branch
	if err := git.SaveConfig(); err != nil {
		g.Log().Warningf(git.ctx, "save config after checkout failed: %v", err)
	}

	g.Log().Infof(git.ctx, "checkout to branch %s success", branch)
	return nil
}
