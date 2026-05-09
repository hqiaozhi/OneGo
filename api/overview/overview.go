// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package overview

import (
	"context"

	"OneGo/api/overview/v1"
)

type IOverviewV1 interface {
	GetOverview(ctx context.Context, req *v1.GetOverviewReq) (res *v1.GetOverviewRes, err error)
}
