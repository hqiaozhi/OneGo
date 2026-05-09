package favicon

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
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
			Timeout: 10 * time.Second,
		},
	}
}

// FetchFavicon 获取网站的favicon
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
		iconData, err := s.fetchIcon(candidate)
		if err == nil {
			g.Log().Infof(s.ctx, "favicon fetched from %s", candidate)
			return iconData, nil
		}
		g.Log().Warningf(s.ctx, "failed to fetch favicon from %s: %v", candidate, err)
	}

	// 如果都失败了，尝试使用第三方服务
	return s.tryThirdPartyFaviconService(baseUrl)
}

// fetchIcon 获取单个图标
func (s *FaviconService) fetchIcon(iconUrl string) (string, error) {
	resp, err := s.client.Get(iconUrl)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status code: %d", resp.StatusCode)
	}

	// 检查Content-Type
	contentType := resp.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") && !strings.Contains(contentType, "octet-stream") {
		return "", fmt.Errorf("not an image: %s", contentType)
	}

	// 读取数据
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// 限制大小（最大100KB）
	if len(data) > 100*1024 {
		return "", fmt.Errorf("image too large: %d bytes", len(data))
	}

	// 转换为base64
	ext := filepath.Ext(iconUrl)
	if ext == "" {
		ext = ".ico"
	}
	mimeType := s.getMimeType(ext)

	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(data)), nil
}

// tryThirdPartyFaviconService 尝试第三方favicon服务
func (s *FaviconService) tryThirdPartyFaviconService(baseUrl string) (string, error) {
	// 使用 Google 的 favicon 服务
	services := []string{
		"https://www.google.com/s2/favicons?domain=%s&sz=64",
		"https://favicone.com/%s.png",
	}

	parsedUrl, _ := url.Parse(baseUrl)
	domain := parsedUrl.Host

	for _, serviceFormat := range services {
		serviceUrl := fmt.Sprintf(serviceFormat, domain)
		iconData, err := s.fetchIcon(serviceUrl)
		if err == nil {
			return iconData, nil
		}
		g.Log().Warningf(s.ctx, "failed to fetch from service %s: %v", serviceUrl, err)
	}

	return "", fmt.Errorf("failed to fetch favicon from all sources")
}

// getMimeType 获取文件扩展名对应的MIME类型
func (s *FaviconService) getMimeType(ext string) string {
	switch ext {
	case ".ico":
		return "image/x-icon"
	case ".png":
		return "image/png"
	case ".svg":
		return "image/svg+xml"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	default:
		return "image/x-icon"
	}
}
