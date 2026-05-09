package v1

import "github.com/gogf/gf/v2/frame/g"

type GetDailyQuoteReq struct {
	g.Meta `path:"daily/quote" method:"GET" tags:"Daily" summary:"获取每日一句"`
}

type GetDailyQuoteRes struct {
	Quote    string `json:"quote" dc:"每日一句内容"`
	Author   string `json:"author" dc:"作者"`
	Category string `json:"category" dc:"分类"`
}
