package daily

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	v1 "OneGo/api/daily/v1"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
)

const (
	cacheKey       = "daily_quote"
	cacheDuration  = 5 * time.Minute
	userAgent      = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/147.0.0.0 Safari/537.36"
)

var (
	cache = gcache.New()
	rng = rand.New(rand.NewSource(time.Now().UnixNano()))
)

// API来源配置
type quoteSource struct {
	name string
	url  string
	fetch func(ctx context.Context, url string) (*v1.GetDailyQuoteRes, error)
}

// 一言API响应结构
type hitokotoResponse struct {
	Hitokoto string `json:"hitokoto"`
	From     string `json:"from"`
	FromWho  string `json:"from_who"`
}

// 金山词霸API响应结构
type icibaResponse struct {
	Content string `json:"content"`
	Note    string `json:"note"`
}

// 所有可用的API源
var sources = []quoteSource{
	{
		name: "hitokoto_default",
		url:  "https://v1.hitokoto.cn?format=json",
		fetch: fetchFromHitokoto,
	},
	{
		name: "hitokoto_inspiring",
		url:  "https://v1.hitokoto.cn?c=d&format=json",
		fetch: fetchFromHitokoto,
	},
	{
		name: "hitokoto_literature",
		url:  "https://v1.hitokoto.cn?c=b&format=json",
		fetch: fetchFromHitokoto,
	},
	{
		name: "iciba_daily",
		url:  "http://open.iciba.com/dsapi/",
		fetch: fetchFromIciba,
	},
}

// GetDailyQuote 获取每日一句，优先从缓存获取，缓存过期后重新请求
func (d *Daily) GetDailyQuote(ctx context.Context) (*v1.GetDailyQuoteRes, error) {
	// 尝试从缓存获取
	if cachedVar, err := cache.Get(ctx, cacheKey); err == nil && cachedVar != nil {
		var quote v1.GetDailyQuoteRes
		if err := cachedVar.Scan(&quote); err == nil {
			g.Log().Debug(ctx, "Using cached daily quote from gfcache")
			return &quote, nil
		}
	}

	// 缓存无效，重新获取
	quote, err := fetchRandomQuote(ctx)
	if err != nil {
		// 如果API调用失败，尝试获取任意缓存
		if cachedVar, err := cache.Get(ctx, cacheKey); err == nil && cachedVar != nil {
			var oldQuote v1.GetDailyQuoteRes
			if err := cachedVar.Scan(&oldQuote); err == nil {
				g.Log().Warning(ctx, "Failed to fetch new quote, using old cached one:", err)
				return &oldQuote, nil
			}
		}
		return nil, err
	}

	// 更新缓存，设置5分钟过期
	if err := cache.Set(ctx, cacheKey, quote, cacheDuration); err != nil {
		g.Log().Warning(ctx, "Failed to cache daily quote:", err)
	}

	return quote, nil
}

// fetchRandomQuote 随机从一个API源获取内容
func fetchRandomQuote(ctx context.Context) (*v1.GetDailyQuoteRes, error) {
	// 打乱顺序
	shuffled := make([]quoteSource, len(sources))
	copy(shuffled, sources)
	for i := range shuffled {
		j := rng.Intn(i + 1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}

	// 逐个尝试
	var lastErr error
	for _, src := range shuffled {
		g.Log().Debugf(ctx, "Trying quote source: %s", src.name)
		quote, err := src.fetch(ctx, src.url)
		if err == nil {
			g.Log().Debugf(ctx, "Successfully fetched from %s", src.name)
			return quote, nil
		}
		g.Log().Warningf(ctx, "Failed to fetch from %s: %v", src.name, err)
		lastErr = err
	}

	return nil, fmt.Errorf("all quote sources failed, last error: %v", lastErr)
}

// fetchFromHitokoto 从一言API获取
func fetchFromHitokoto(ctx context.Context, url string) (*v1.GetDailyQuoteRes, error) {
	body, err := doHTTPRequest(ctx, url)
	if err != nil {
		return nil, err
	}

	var resp hitokotoResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse hitokoto response: %w", err)
	}

	author := resp.From
	if resp.FromWho != "" {
		author = fmt.Sprintf("%s - %s", resp.FromWho, resp.From)
	}

	return &v1.GetDailyQuoteRes{
		Quote:    resp.Hitokoto,
		Author:   author,
		Category: "一言",
	}, nil
}

// fetchFromIciba 从金山词霸API获取
func fetchFromIciba(ctx context.Context, url string) (*v1.GetDailyQuoteRes, error) {
	body, err := doHTTPRequest(ctx, url)
	if err != nil {
		return nil, err
	}

	var resp icibaResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse iciba response: %w", err)
	}

	// 优先使用中文note，如果没有则使用英文content
	quote := resp.Note
	author := resp.Content
	if quote == "" {
		quote = resp.Content
		author = "词霸每日一句"
	}

	return &v1.GetDailyQuoteRes{
		Quote:    quote,
		Author:   author,
		Category: "每日一句",
	}, nil
}

// doHTTPRequest 执行HTTP请求
func doHTTPRequest(ctx context.Context, url string) ([]byte, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return nil // 允许重定向
		},
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置浏览器请求头
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch %s: %w", url, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}
