package git

import (
	"context"
)

type GitConfig struct {
	RepoURL     string `json:"repo_url"`
	PrivateKey  string `json:"private_key"`
	PublicKey   string `json:"public_key"`
	Branch      string `json:"branch"`
	Path        string `json:"path"`
	AuthorName  string `json:"author_name"`
	AuthorEmail string `json:"author_email"`
}

type CommitInfo struct {
	Hash    string
	Message string
	Author  string
	Time    string
}

type ConfigManager interface {
	GetConfig(ctx context.Context, userId int) (*GitConfig, error)
	SaveConfig(ctx context.Context, userId int, config *GitConfig) error
	SetRepoURL(ctx context.Context, userId int, url string) error
	GetRepoURL(ctx context.Context, userId int) (string, error)
	SetBranch(ctx context.Context, userId int, branch string) error
	GetBranch(ctx context.Context, userId int) (string, error)
	SetAuthor(ctx context.Context, userId int, name, email string) error
	GetAuthorName(ctx context.Context, userId int) (string, error)
	GetAuthorEmail(ctx context.Context, userId int) (string, error)
	TestConnection(ctx context.Context, userId int, repoURL string) error
}

type AuthManager interface {
	GenerateSSHKey(ctx context.Context, userId int, authorName, authorEmail string) (string, string, error)
	GetPublicKey(ctx context.Context, userId int) (string, error)
	GetPrivateKey(ctx context.Context, userId int) (string, error)
}

type RepoManager interface {
	Clone(ctx context.Context, userId int) error
	Pull(ctx context.Context, userId int) error
	Push(ctx context.Context, userId int, message string) error
	Add(ctx context.Context, userId int, filePath string) error
	RemoveFromGit(ctx context.Context, userId int, filePath string) error
	Commit(ctx context.Context, userId int, message string) error
	InitRepo(ctx context.Context, userId int) error
	IsRepoInitialized(ctx context.Context, userId int) bool
	WriteFile(ctx context.Context, userId int, filePath string, content []byte) error
	ReadFile(ctx context.Context, userId int, filePath string) ([]byte, error)
	WriteString(ctx context.Context, userId int, filePath string, content string) error
	ReadString(ctx context.Context, userId int, filePath string) (string, error)
	Mkdir(ctx context.Context, userId int, dirPath string) error
	MkdirAll(ctx context.Context, userId int, dirPath string) error
	Remove(ctx context.Context, userId int, filePath string) error
	RemoveAll(ctx context.Context, userId int, dirPath string) error
	ListDir(ctx context.Context, userId int, dirPath string) ([]string, error)
	IsDir(ctx context.Context, userId int, filePath string) bool
	IsFile(ctx context.Context, userId int, filePath string) bool
	Exists(ctx context.Context, userId int, filePath string) bool
	GetStatus(ctx context.Context, userId int) (string, error)
	GetLog(ctx context.Context, userId int, limit int) ([]CommitInfo, error)
	Reset(ctx context.Context, userId int) error
	Checkout(ctx context.Context, userId int, branch string) error
}

type BookmarkSyncManager interface {
	GetRepoDir(userId int) string
	GetBookmarkFilePath(ctx context.Context, userId int) (string, error)
	SerializeBookmarks(ctx context.Context, userId int) (*SyncedData, error)
	WriteBookmarksToRepo(ctx context.Context, userId int) error
	DeserializeBookmarks(ctx context.Context, userId int, data *SyncedData) error
	ReadBookmarksFromRepo(ctx context.Context, userId int) (*SyncedData, error)
	SyncBookmarksToRepo(ctx context.Context, userId int) error
	SyncBookmarksFromRepo(ctx context.Context, userId int) error
}

type AutoSyncManager interface {
	StartAutoSync()
	StopAutoSync()
}

type GitService interface {
	ConfigManager
	AuthManager
	RepoManager
	BookmarkSyncManager
	AutoSyncManager
}
