// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package daily

import (
	"context"

	"OneGo/api/daily/v1"
)

type IDailyV1 interface {
	GetDailyQuote(ctx context.Context, req *v1.GetDailyQuoteReq) (res *v1.GetDailyQuoteRes, err error)
}
