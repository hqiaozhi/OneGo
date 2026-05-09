// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// GitConfigs is the golang structure of table git_configs for DAO operations like Where/Data.
type GitConfigs struct {
	g.Meta      `orm:"table:git_configs, do:true"`
	Id          any         //
	UserId      any         //
	RepoUrl     any         //
	PrivateKey  any         //
	PublicKey   any         //
	Branch      any         //
	Path        any         //
	AuthorName  any         //
	AuthorEmail any         //
	LastSyncAt  *gtime.Time //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
}
