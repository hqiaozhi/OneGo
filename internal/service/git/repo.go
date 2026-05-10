package git

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"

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
		g.Log().Infof(ctx, "no private key found for user %d", userId)
		return nil, nil
	}

	g.Log().Infof(ctx, "found private key for user %d, length: %d", userId, len(config.PrivateKey))
	auth, err := ssh.NewPublicKeys("git", []byte(config.PrivateKey), "")
	if err != nil {
		g.Log().Warningf(ctx, "create ssh auth failed: %v", err)
		return nil, nil
	}
	g.Log().Infof(ctx, "ssh auth created successfully for user %d", userId)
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
	}
	if auth != nil {
		cloneOptions.Auth = auth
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
	}
	if auth != nil {
		pullOptions.Auth = auth
	}

	err = worktree.Pull(pullOptions)
	if err != nil && err != ggit.NoErrAlreadyUpToDate {
		// 如果错误是 "remote repository is empty"，我们跳过拉取
		if err.Error() == "remote repository is empty" {
			g.Log().Infof(ctx, "Remote repository is empty, skipping pull for user %d", userId)
			return nil
		}
		return fmt.Errorf("pull failed: %w", err)
	}

	g.Log().Infof(ctx, "pull success for user %d", userId)
	return nil
}

func (git *Git) Push(ctx context.Context, userId int, message string) error {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}

	auth, err := git.getSSHAuth(ctx, userId)
	if err != nil {
		return err
	}

	session := git.getSession(userId)

	// 对于空仓库，我们需要设置正确的 refspec，使用 + 表示强制推送
	pushOptions := &ggit.PushOptions{
		RemoteName: "origin",
		RefSpecs: []gitconfig.RefSpec{
			gitconfig.RefSpec(fmt.Sprintf("+refs/heads/%s:refs/heads/%s", config.Branch, config.Branch)),
		},
	}
	if auth != nil {
		pushOptions.Auth = auth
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

func (git *Git) RemoveFromGit(ctx context.Context, userId int, filePath string) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	worktree, err := session.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	// 先从文件系统删除
	err = git.Remove(ctx, userId, filePath)
	if err != nil {
		g.Log().Warningf(ctx, "Remove file from filesystem failed: %v", err)
	}

	// 然后从 Git 索引中移除
	_, err = worktree.Remove(filePath)
	if err != nil {
		return fmt.Errorf("remove file from git failed: %w", err)
	}

	g.Log().Infof(ctx, "Removed file from git: %s for user %d", filePath, userId)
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

	commitHash, err := worktree.Commit(message, &ggit.CommitOptions{
		Author: &object.Signature{
			Name:  config.AuthorName,
			Email: config.AuthorEmail,
			When:  gtime.Now().Time,
		},
	})
	if err != nil {
		return fmt.Errorf("commit failed: %w", err)
	}

	// 设置分支指向这个提交
	branchName := plumbing.NewBranchReferenceName(config.Branch)
	branchRef := plumbing.NewHashReference(branchName, commitHash)
	err = session.repo.Storer.SetReference(branchRef)
	if err != nil {
		g.Log().Warningf(ctx, "set branch reference failed: %v", err)
	}

	// 设置 HEAD 指向分支
	headRef := plumbing.NewSymbolicReference(plumbing.HEAD, branchName)
	err = session.repo.Storer.SetReference(headRef)
	if err != nil {
		g.Log().Warningf(ctx, "set head reference failed: %v", err)
	}

	g.Log().Infof(ctx, "commit success for user %d, hash: %s, branch: %s", userId, commitHash.String(), config.Branch)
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
		// 仓库未初始化时返回空状态
		return "", nil
	}

	session := git.getSession(userId)
	worktree, err := session.repo.Worktree()
	if err != nil {
		// 获取工作区失败时也返回空状态
		return "", nil
	}

	status, err := worktree.Status()
	if err != nil {
		// 获取状态失败时也返回空状态
		return "", nil
	}

	return status.String(), nil
}

func (git *Git) GetLog(ctx context.Context, userId int, limit int) ([]CommitInfo, error) {
	if !git.IsRepoInitialized(ctx, userId) {
		// 仓库未初始化时返回空列表
		return []CommitInfo{}, nil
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
		// 获取日志失败时也返回空列表
		return []CommitInfo{}, nil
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

func (git *Git) Checkout(ctx context.Context, userId int, ref string) error {
	if !git.IsRepoInitialized(ctx, userId) {
		return fmt.Errorf("repo not initialized")
	}

	session := git.getSession(userId)
	worktree, err := session.repo.Worktree()
	if err != nil {
		return fmt.Errorf("get worktree failed: %w", err)
	}

	// 尝试判断是否是 commit hash (通常是 40 个十六进制字符)
	var checkoutOpts *ggit.CheckoutOptions
	if len(ref) == 40 || len(ref) == 7 || len(ref) == 8 {
		// 可能是 commit hash
		checkoutOpts = &ggit.CheckoutOptions{
			Hash: plumbing.NewHash(ref),
		}
	} else {
		// 当作分支处理
		checkoutOpts = &ggit.CheckoutOptions{
			Branch: plumbing.NewBranchReferenceName(ref),
		}
	}

	err = worktree.Checkout(checkoutOpts)
	if err != nil {
		return fmt.Errorf("checkout failed: %w", err)
	}

	g.Log().Infof(ctx, "checkout to ref %s success for user %d", ref, userId)
	return nil
}

func (git *Git) TestConnection(ctx context.Context, userId int, repoURL string) error {
	g.Log().Infof(ctx, "TestConnection: repoURL=%s, userId=%d", repoURL, userId)

	auth, err := git.getSSHAuth(ctx, userId)
	if err != nil {
		g.Log().Errorf(ctx, "get ssh auth failed: %v", err)
		return fmt.Errorf("get ssh auth failed: %w", err)
	}

	if auth == nil {
		g.Log().Warningf(ctx, "no private key found for user %d, trying without auth", userId)
	} else {
		g.Log().Infof(ctx, "ssh auth created successfully from database")
	}

	g.Log().Infof(ctx, "attempting to list remote...")

	listOptions := &ggit.ListOptions{}
	if auth != nil {
		listOptions.Auth = auth
	}

	_, err = ggit.NewRemote(memory.NewStorage(), &gitconfig.RemoteConfig{
		Name: "origin",
		URLs: []string{repoURL},
	}).List(listOptions)

	if err != nil {
		// 如果错误是 "remote repository is empty"，说明连接成功，只是仓库是空的
		if err.Error() == "remote repository is empty" {
			g.Log().Infof(ctx, "git connection test success for user %d (empty repository)", userId)
			return nil
		}
		g.Log().Errorf(ctx, "test connection failed: %v", err)
		return fmt.Errorf("test connection failed: %w", err)
	}

	g.Log().Infof(ctx, "git connection test success for user %d", userId)
	return nil
}

// performAutoSync 执行自动同步，为所有有 git 配置的用户同步
func (git *Git) performAutoSync() {
	// 获取所有有 git 配置的用户
	var configs []entity.GitConfigs
	err := dao.GitConfigs.Ctx(git.ctx).Scan(&configs)
	if err != nil {
		g.Log().Errorf(git.ctx, "Failed to get git configs for auto sync: %v", err)
		return
	}

	if len(configs) == 0 {
		g.Log().Infof(git.ctx, "No git configs found for auto sync")
		return
	}

	g.Log().Infof(git.ctx, "Starting auto sync for %d users", len(configs))

	successCount := 0
	failCount := 0

	for _, config := range configs {
		// 跳过没有配置仓库地址的用户
		if config.RepoUrl == "" || config.PrivateKey == "" {
			g.Log().Infof(git.ctx, "Skipping user %d: incomplete git config", config.UserId)
			continue
		}

		userId := config.UserId
		g.Log().Infof(git.ctx, "Auto syncing for user %d", userId)

		// 我们需要一个新的 context 来避免与主 context 冲突
		userCtx := context.Background()

		// 初始化仓库（如果需要）
		if !git.IsRepoInitialized(userCtx, userId) {
			if err := git.InitRepo(userCtx, userId); err != nil {
				g.Log().Errorf(git.ctx, "Failed to init repo for user %d: %v", userId, err)
				failCount++
				continue
			}
		}

		// 拉取远程更新
		if err := git.Pull(userCtx, userId); err != nil {
			g.Log().Warningf(git.ctx, "Pull failed for user %d: %v", userId, err)
		}

		// 将本地书签同步到仓库（备份）
		if err := git.SyncBookmarksToRepo(userCtx, userId); err != nil {
			g.Log().Errorf(git.ctx, "Sync to repo failed for user %d: %v", userId, err)
			failCount++
			continue
		}

		// 提交
		commitMsg := "Auto sync at " + gtime.Now().Format("Y-m-d H:i:s")
		if err := git.Commit(userCtx, userId, commitMsg); err != nil {
			g.Log().Errorf(git.ctx, "Commit failed for user %d: %v", userId, err)
			failCount++
			continue
		}

		// 推送
		if err := git.Push(userCtx, userId, commitMsg); err != nil {
			g.Log().Errorf(git.ctx, "Push failed for user %d: %v", userId, err)
			failCount++
			continue
		}

		// 更新最后同步时间
		_, err = dao.GitConfigs.Ctx(userCtx).
			Where(dao.GitConfigs.Columns().UserId, userId).
			Data(g.Map{
				dao.GitConfigs.Columns().LastSyncAt: gtime.Now(),
			}).
			Update()
		if err != nil {
			g.Log().Warningf(git.ctx, "Failed to update last sync time for user %d: %v", userId, err)
		}

		successCount++
		g.Log().Infof(git.ctx, "Auto sync succeeded for user %d", userId)
	}

	g.Log().Infof(git.ctx, "Auto sync completed: %d succeeded, %d failed", successCount, failCount)
}
