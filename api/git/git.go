// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package git

import (
	"context"

	"OneGo/api/git/v1"
)

type IGitV1 interface {
	GetGitConfig(ctx context.Context, req *v1.GetGitConfigReq) (res *v1.GetGitConfigRes, err error)
	UpdateGitConfig(ctx context.Context, req *v1.UpdateGitConfigReq) (res *v1.UpdateGitConfigRes, err error)
	GenerateSSHKey(ctx context.Context, req *v1.GenerateSSHKeyReq) (res *v1.GenerateSSHKeyRes, err error)
	TestGitConnection(ctx context.Context, req *v1.TestGitConnectionReq) (res *v1.TestGitConnectionRes, err error)
	GitSync(ctx context.Context, req *v1.GitSyncReq) (res *v1.GitSyncRes, err error)
	GetGitStatus(ctx context.Context, req *v1.GetGitStatusReq) (res *v1.GetGitStatusRes, err error)
	GetGitHistory(ctx context.Context, req *v1.GetGitHistoryReq) (res *v1.GetGitHistoryRes, err error)
	GitRollback(ctx context.Context, req *v1.GitRollbackReq) (res *v1.GitRollbackRes, err error)
}
