// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// GitConfigs is the golang structure for table git_configs.
type GitConfigs struct {
	Id          int         `json:"id"          orm:"id"           description:""` //
	UserId      int         `json:"userId"      orm:"user_id"      description:""` //
	RepoUrl     string      `json:"repoUrl"     orm:"repo_url"     description:""` //
	PrivateKey  string      `json:"privateKey"  orm:"private_key"  description:""` //
	PublicKey   string      `json:"publicKey"   orm:"public_key"   description:""` //
	Branch      string      `json:"branch"      orm:"branch"       description:""` //
	Path        string      `json:"path"        orm:"path"         description:""` //
	AuthorName  string      `json:"authorName"  orm:"author_name"  description:""` //
	AuthorEmail string      `json:"authorEmail" orm:"author_email" description:""` //
	LastSyncAt  *gtime.Time `json:"lastSyncAt"  orm:"last_sync_at" description:""` //
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:""` //
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:""` //
}
