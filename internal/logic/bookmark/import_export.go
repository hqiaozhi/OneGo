package bookmark

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// =============================================================================
// HTML 导入导出
// =============================================================================

// HTML bookmark format constants
const (
	htmlBookmarkStart = `<DT><A HREF="`
	htmlAttrSeparator = `"`
)

// ImportFromHTML 解析 Netscape 书签格式 HTML（包括 Google Chrome 格式）
func (b *Bookmark) ImportFromHTML(data string) ([]*BookmarkInfo, error) {
	var bookmarks []*BookmarkInfo
	var errs []error

	// 使用正则表达式提取书签（支持大小写不敏感）
	anchorRegex := regexp.MustCompile(`(?i)<A[^>]*HREF=["']([^"']+)["'][^>]*>([^<]+)</A>`)
	descriptionRegex := regexp.MustCompile(`(?i)<DD>([^<]*)`)
	// Google Chrome 书签格式使用 <H3> 来表示文件夹/分类
	h3Regex := regexp.MustCompile(`(?i)<H3[^>]*>([^<]+)</H3>`)
	// 用于匹配 DL 开始/结束标签来跟踪嵌套层级
	dlOpenRegex := regexp.MustCompile(`(?i)<DL[^>]*>`)
	dlCloseRegex := regexp.MustCompile(`(?i)</DL>`)

	// 使用栈来跟踪当前分类路径
	type categoryStackItem struct {
		name  string
		depth int
	}
	var categoryStack []categoryStackItem
	currentDepth := 0

	// 先尝试按行解析
	lines := strings.Split(data, "\n")
	
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}

		// 检查 DL 开始/结束标签来跟踪嵌套层级
		if dlOpenRegex.MatchString(line) {
			currentDepth++
			continue
		}
		if dlCloseRegex.MatchString(line) {
			// 弹出栈，回到上一级分类
			for len(categoryStack) > 0 && categoryStack[len(categoryStack)-1].depth >= currentDepth {
				categoryStack = categoryStack[:len(categoryStack)-1]
			}
			currentDepth--
			continue
		}

		// 检查是否有 H3 分类标签
		h3Matches := h3Regex.FindStringSubmatch(line)
		if len(h3Matches) == 2 {
			categoryName := strings.TrimSpace(html.UnescapeString(h3Matches[1]))
			// 检查一下下一行是否有 DL 开始标签，如果是则层级+1
			nextDepth := currentDepth
			if i+1 < len(lines) {
				if dlOpenRegex.MatchString(strings.TrimSpace(lines[i+1])) {
					nextDepth = currentDepth + 1
				}
			}
			// 将当前分类入栈
			categoryStack = append(categoryStack, categoryStackItem{
				name:  categoryName,
				depth: nextDepth,
			})
			continue
		}

		// 查找书签链接
		anchorMatches := anchorRegex.FindStringSubmatch(line)
		if len(anchorMatches) == 3 {
			url := html.UnescapeString(strings.TrimSpace(anchorMatches[1]))
			title := html.UnescapeString(strings.TrimSpace(anchorMatches[2]))

			// 清理 URL（移除可能的反引号和多余空格）
			url = strings.Trim(url, "`'\" \t\n\r")

			// 尝试获取描述
			var description string
			if i+1 < len(lines) {
				nextLine := strings.TrimSpace(lines[i+1])
				descMatches := descriptionRegex.FindStringSubmatch(nextLine)
				if len(descMatches) == 2 {
					description = html.UnescapeString(strings.TrimSpace(descMatches[1]))
				}
			}

			// 从 URL 提取域名作为默认标签
			tags := extractTagsFromURL(url)

			// 获取当前分类（栈顶的分类）
			var categoryName string
			if len(categoryStack) > 0 {
				categoryName = categoryStack[len(categoryStack)-1].name
			}

			bookmark := &BookmarkInfo{
				Name:         title,
				Url:          url,
				Description:  description,
				Tags:         tags,
				CategoryName: categoryName,
			}

			bookmarks = append(bookmarks, bookmark)
		}
	}

	// 如果按行解析没有找到，尝试在整个文档中查找
	if len(bookmarks) == 0 {
		// 在整个内容中查找所有匹配的锚点标签
		allMatches := anchorRegex.FindAllStringSubmatch(data, -1)
		for _, match := range allMatches {
			if len(match) == 3 {
				url := html.UnescapeString(strings.TrimSpace(match[1]))
				title := html.UnescapeString(strings.TrimSpace(match[2]))

				// 清理 URL
				url = strings.Trim(url, "`'\" \t\n\r")

				// 从 URL 提取域名作为默认标签
				tags := extractTagsFromURL(url)

				bookmark := &BookmarkInfo{
					Name:         title,
					Url:          url,
					Description:  "",
					Tags:         tags,
					CategoryName: "",
				}

				bookmarks = append(bookmarks, bookmark)
			}
		}
	}

	if len(errs) > 0 {
		return bookmarks, fmt.Errorf("partial success: %d bookmarks, %d errors", len(bookmarks), len(errs))
	}

	return bookmarks, nil
}

// ExportToHTML 导出为 Netscape 书签格式 HTML
func (b *Bookmark) ExportToHTML(bookmarks []*entityBookmark) (string, error) {
	var builder strings.Builder

	builder.WriteString(`<!DOCTYPE NETSCAPE-Bookmark-file-1>
<META HTTP-EQUIV="Content-Type" CONTENT="text/html; charset=UTF-8">
<TITLE>Bookmarks</TITLE>
<H1>Bookmarks</H1>
<DL><p>
`)

	for _, bm := range bookmarks {
		// 转义特殊字符
		url := html.EscapeString(bm.Url)
		name := html.EscapeString(bm.Name)
		description := html.EscapeString(bm.Description)

		// 生成书签条目，包含分类信息作为注释
		builder.WriteString(fmt.Sprintf(`<!-- Category: %s -->`, html.EscapeString(bm.CategoryName)))
		builder.WriteString(fmt.Sprintf(`<DT><A HREF="%s">%s</A>`, url, name))
		if description != "" {
			builder.WriteString(fmt.Sprintf(`<DD>%s`, description))
		}
		builder.WriteString("\n")
	}

	builder.WriteString("</DL><p>\n")
	return builder.String(), nil
}

// =============================================================================
// JSON 导入导出
// =============================================================================

// JSONBookmark JSON 格式的书签
type JSONBookmark struct {
	Name         string `json:"name"`
	URL          string `json:"url"`
	Description  string `json:"description,omitempty"`
	Tags         string `json:"tags,omitempty"`
	Icon         string `json:"icon,omitempty"`
	CategoryName string `json:"categoryName,omitempty"`
}

// JSONBookmarkWrapper JSON 包装格式
type JSONBookmarkWrapper struct {
	Version   string          `json:"version"`
	Exported  string          `json:"exported"`
	Bookmarks []*JSONBookmark `json:"bookmarks"`
}

// ImportFromJSON 从 JSON 导入书签
func (b *Bookmark) ImportFromJSON(data string) ([]*BookmarkInfo, error) {
	var bookmarks []*BookmarkInfo

	// 尝试解析为数组
	var jsonBookmarks []*JSONBookmark
	if err := json.Unmarshal([]byte(data), &jsonBookmarks); err == nil {
		for _, jb := range jsonBookmarks {
			bookmark := &BookmarkInfo{
				Name:         jb.Name,
				Url:          jb.URL,
				Description:  jb.Description,
				Tags:         jb.Tags,
				Icon:         jb.Icon,
				CategoryName: jb.CategoryName,
			}
			bookmarks = append(bookmarks, bookmark)
		}
		return bookmarks, nil
	}

	// 尝试解析为包装格式
	var wrapper JSONBookmarkWrapper
	if err := json.Unmarshal([]byte(data), &wrapper); err == nil {
		for _, jb := range wrapper.Bookmarks {
			bookmark := &BookmarkInfo{
				Name:         jb.Name,
				Url:          jb.URL,
				Description:  jb.Description,
				Tags:         jb.Tags,
				Icon:         jb.Icon,
				CategoryName: jb.CategoryName,
			}
			bookmarks = append(bookmarks, bookmark)
		}
		return bookmarks, nil
	}

	// 两种格式都失败
	return nil, fmt.Errorf("failed to parse JSON bookmarks")
}

// ExportToJSON 导出为 JSON
func (b *Bookmark) ExportToJSON(bookmarks []*entityBookmark) (string, error) {
	jsonBookmarks := make([]*JSONBookmark, 0, len(bookmarks))

	for _, bm := range bookmarks {
		jb := &JSONBookmark{
			Name:         bm.Name,
			URL:          bm.Url,
			Description:  bm.Description,
			Tags:         bm.Tags,
			Icon:         bm.Icon,
			CategoryName: bm.CategoryName,
		}
		jsonBookmarks = append(jsonBookmarks, jb)
	}

	wrapper := JSONBookmarkWrapper{
		Version:   "1.0",
		Exported:  "OneGo",
		Bookmarks: jsonBookmarks,
	}

	data, err := json.MarshalIndent(wrapper, "", "  ")
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// =============================================================================
// YAML 导入导出
// =============================================================================

// YAMLBookmark YAML 格式的书签
type YAMLBookmark struct {
	Name         string `yaml:"name"`
	URL          string `yaml:"url"`
	Description  string `yaml:"description,omitempty"`
	Tags         string `yaml:"tags,omitempty"`
	Icon         string `yaml:"icon,omitempty"`
	CategoryName string `yaml:"categoryName,omitempty"`
}

// YAMLBookmarkWrapper YAML 包装格式
type YAMLBookmarkWrapper struct {
	Version   string          `yaml:"version"`
	Exported  string          `yaml:"exported"`
	Bookmarks []*YAMLBookmark `yaml:"bookmarks"`
}

// ImportFromYAML 从 YAML 导入书签
func (b *Bookmark) ImportFromYAML(data string) ([]*BookmarkInfo, error) {
	var bookmarks []*BookmarkInfo

	// 尝试解析为数组
	var yamlBookmarks []*YAMLBookmark
	if err := yaml.Unmarshal([]byte(data), &yamlBookmarks); err == nil {
		for _, yb := range yamlBookmarks {
			bookmark := &BookmarkInfo{
				Name:         yb.Name,
				Url:          yb.URL,
				Description:  yb.Description,
				Tags:         yb.Tags,
				Icon:         yb.Icon,
				CategoryName: yb.CategoryName,
			}
			bookmarks = append(bookmarks, bookmark)
		}
		return bookmarks, nil
	}

	// 尝试解析为包装格式
	var wrapper YAMLBookmarkWrapper
	if err := yaml.Unmarshal([]byte(data), &wrapper); err == nil {
		for _, yb := range wrapper.Bookmarks {
			bookmark := &BookmarkInfo{
				Name:         yb.Name,
				Url:          yb.URL,
				Description:  yb.Description,
				Tags:         yb.Tags,
				Icon:         yb.Icon,
				CategoryName: yb.CategoryName,
			}
			bookmarks = append(bookmarks, bookmark)
		}
		return bookmarks, nil
	}

	// 两种格式都失败
	return nil, fmt.Errorf("failed to parse YAML bookmarks")
}

// ExportToYAML 导出为 YAML
func (b *Bookmark) ExportToYAML(bookmarks []*entityBookmark) (string, error) {
	yamlBookmarks := make([]*YAMLBookmark, 0, len(bookmarks))

	for _, bm := range bookmarks {
		yb := &YAMLBookmark{
			Name:         bm.Name,
			URL:          bm.Url,
			Description:  bm.Description,
			Tags:         bm.Tags,
			Icon:         bm.Icon,
			CategoryName: bm.CategoryName,
		}
		yamlBookmarks = append(yamlBookmarks, yb)
	}

	wrapper := YAMLBookmarkWrapper{
		Version:   "1.0",
		Exported:  "OneGo",
		Bookmarks: yamlBookmarks,
	}

	data, err := yaml.Marshal(wrapper)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// =============================================================================
// 工具函数
// =============================================================================

// extractTagsFromURL 从 URL 提取域名作为标签
func extractTagsFromURL(url string) string {
	// 简单的域名提取
	if idx := strings.Index(url, "://"); idx != -1 {
		url = url[idx+3:]
	}
	if idx := strings.Index(url, "/"); idx != -1 {
		url = url[:idx]
	}
	if idx := strings.Index(url, "?"); idx != -1 {
		url = url[:idx]
	}
	if idx := strings.Index(url, ":"); idx != -1 {
		url = url[:idx]
	}
	return url
}

// entityBookmark 用于避免循环导入的临时类型
type entityBookmark struct {
	Name         string
	Url          string
	Description  string
	Icon         string
	Tags         string
	CategoryName string
}
