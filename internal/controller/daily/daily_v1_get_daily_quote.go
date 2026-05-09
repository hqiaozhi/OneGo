package daily

import (
	"context"

	"OneGo/api/daily/v1"
)

func (c *ControllerV1) GetDailyQuote(ctx context.Context, req *v1.GetDailyQuoteReq) (res *v1.GetDailyQuoteRes, err error) {
	return c.dailyLogic.GetDailyQuote(ctx)
}
