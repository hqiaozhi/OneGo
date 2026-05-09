package favicon

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type FaviconService struct {
	ctx    context.Context
	client *http.Client
}

func New(ctx context.Context) *FaviconService {
	return &FaviconService{
		ctx: ctx,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// FetchFavicon 获取网站的favicon URL
func (s *FaviconService) FetchFavicon(websiteUrl string) (string, error) {
	parsedUrl, err := url.Parse(websiteUrl)
	if err != nil {
		return "", fmt.Errorf("invalid url: %w", err)
	}

	baseUrl := fmt.Sprintf("%s://%s", parsedUrl.Scheme, parsedUrl.Host)

	// 尝试多种方式获取favicon
	candidates := []string{
		baseUrl + "/favicon.ico",
		baseUrl + "/favicon.png",
		baseUrl + "/favicon.svg",
		baseUrl + "/apple-touch-icon.png",
	}

	for _, candidate := range candidates {
		if s.checkIconExists(candidate) {
			g.Log().Infof(s.ctx, "favicon found at %s", candidate)
			return candidate, nil
		}
		g.Log().Debugf(s.ctx, "favicon not found at %s", candidate)
	}

	// 如果都失败了，尝试使用第三方服务
	return s.tryThirdPartyFaviconService(baseUrl)
}

// checkIconExists 检查图标是否存在
func (s *FaviconService) checkIconExists(iconUrl string) bool {
	req, err := http.NewRequestWithContext(s.ctx, "HEAD", iconUrl, nil)
	if err != nil {
		return false
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false
	}

	// 检查Content-Type
	contentType := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") && !strings.Contains(contentType, "octet-stream") {
		return false
	}

	return true
}

// tryThirdPartyFaviconService 尝试第三方favicon服务
func (s *FaviconService) tryThirdPartyFaviconService(baseUrl string) (string, error) {
	parsedUrl, _ := url.Parse(baseUrl)
	domain := parsedUrl.Host

	// 使用 Google 的 favicon 服务
	serviceUrl := fmt.Sprintf("https://www.google.com/s2/favicons?domain=%s&sz=64", domain)
	
	// 检查第三方服务是否可用
	if s.checkIconExists(serviceUrl) {
		return serviceUrl, nil
	}

	// 使用 DuckDuckGo 的 favicon 服务
	serviceUrl = fmt.Sprintf("https://icons.duckduckgo.com/ip3/%s.ico", domain)
	
	// 对于第三方服务，直接返回，不检查可用性
	return serviceUrl, nil
}
