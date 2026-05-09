package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type GitConfig struct {
	RepoURL     string `json:"repoUrl" dc:"Git仓库地址"`
	PublicKey   string `json:"publicKey" dc:"SSH公钥"`
	Branch      string `json:"branch" dc:"分支名称"`
	Path        string `json:"path" dc:"仓库路径"`
	AuthorName  string `json:"authorName" dc:"作者名称"`
	AuthorEmail string `json:"authorEmail" dc:"作者邮箱"`
}

type CommitInfo struct {
	Hash    string `json:"hash" dc:"提交哈希"`
	Message string `json:"message" dc:"提交信息"`
	Author  string `json:"author" dc:"作者"`
	Time    string `json:"time" dc:"提交时间"`
}

type GetGitConfigReq struct {
	g.Meta `path:"git/config" method:"GET" tags:"Git" summary:"获取Git配置"`
}

type GetGitConfigRes struct {
	Config *GitConfig `json:"config" dc:"Git配置"`
}

type UpdateGitConfigReq struct {
	g.Meta      `path:"git/config" method:"PUT" tags:"Git" summary:"更新Git配置"`
	RepoURL     string `json:"repoUrl" dc:"Git仓库地址"`
	Branch      string `json:"branch" dc:"分支名称"`
	Path        string `json:"path" dc:"仓库路径"`
	AuthorName  string `json:"authorName" dc:"作者名称"`
	AuthorEmail string `json:"authorEmail" dc:"作者邮箱"`
}

type UpdateGitConfigRes struct{}

type GenerateSSHKeyReq struct {
	g.Meta      `path:"git/ssh-key" method:"POST" tags:"Git" summary:"生成SSH密钥"`
	AuthorName  string `json:"authorName" dc:"作者名称"`
	AuthorEmail string `json:"authorEmail" dc:"作者邮箱"`
}

type GenerateSSHKeyRes struct {
	PublicKey string `json:"publicKey" dc:"公钥"`
}

type TestGitConnectionReq struct {
	g.Meta  `path:"git/test-connection" method:"POST" tags:"Git" summary:"测试Git连接"`
	RepoURL string `json:"repoUrl" dc:"Git仓库地址"`
}

type TestGitConnectionRes struct {
	Success bool   `json:"success" dc:"是否成功"`
	Message string `json:"message" dc:"结果信息"`
}

type GitSyncReq struct {
	g.Meta  `path:"git/sync" method:"POST" tags:"Git" summary:"手动同步"`
	Message string `json:"message" dc:"提交信息"`
}

type GitSyncRes struct {
	Success bool   `json:"success" dc:"是否成功"`
	Message string `json:"message" dc:"结果信息"`
}

type GetGitStatusReq struct {
	g.Meta `path:"git/status" method:"GET" tags:"Git" summary:"获取同步状态"`
}

type GetGitStatusRes struct {
	Synced   bool   `json:"synced" dc:"是否已同步"`
	Status   string `json:"status" dc:"状态信息"`
	LastSync string `json:"lastSync" dc:"最后同步时间"`
}

type GetGitHistoryReq struct {
	g.Meta `path:"git/history" method:"GET" tags:"Git" summary:"获取提交历史"`
	Limit  int `json:"limit" dc:"限制数量"`
}

type GetGitHistoryRes struct {
	List []*CommitInfo `json:"list" dc:"提交历史列表"`
}

type GitRollbackReq struct {
	g.Meta `path:"git/rollback" method:"POST" tags:"Git" summary:"回滚版本"`
	Hash   string `json:"hash" v:"required" dc:"提交哈希"`
}

type GitRollbackRes struct {
	Success bool   `json:"success" dc:"是否成功"`
	Message string `json:"message" dc:"结果信息"`
}
