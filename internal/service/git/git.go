package git

type GitConfig struct {
	RepoURL     string `json:"repo_url"`
	PrivateKey  string `json:"private_key"`
	PublicKey   string `json:"public_key"`
	Branch      string `json:"branch"`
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
	SetRepoURL(url string) error
	GetRepoURL() string
	SetBranch(branch string) error
	GetBranch() string
	SetAuthor(name, email string) error
	GetAuthorName() string
	GetAuthorEmail() string
	GetConfig() *GitConfig
	SaveConfig() error
	loadConfig()
}

type AuthManager interface {
	GenerateSSHKey() error
	GetPublicKey() string
	GetPrivateKey() string
}

type RepoManager interface {
	Clone() error
	Pull() error
	Push(message string) error
	Add(filePath string) error
	Commit(message string) error
	InitRepo() error
	IsRepoInitialized() bool
	WriteFile(filePath string, content []byte) error
	ReadFile(filePath string) ([]byte, error)
	WriteString(filePath string, content string) error
	ReadString(filePath string) (string, error)
	Mkdir(dirPath string) error
	MkdirAll(dirPath string) error
	Remove(filePath string) error
	RemoveAll(dirPath string) error
	ListDir(dirPath string) ([]string, error)
	IsDir(filePath string) bool
	IsFile(filePath string) bool
	Exists(filePath string) bool
	GetStatus() (string, error)
	GetLog(limit int) ([]CommitInfo, error)
	Reset() error
	Checkout(branch string) error
}
