package git

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v5/config"
	"github.com/gogf/gf/v2/frame/g"
)

func (git *Git) SetRepoURL(url string) error {
	git.config.RepoURL = url

	if git.IsRepoInitialized() {
		// 如果仓库已初始化，更新或创建远程仓库
		_, err := git.repo.Remote("origin")
		if err == nil {
			// 远程仓库已存在，更新它
			if err := git.repo.DeleteRemote("origin"); err != nil {
				g.Log().Warningf(git.ctx, "delete old remote failed: %v", err)
			}
		}

		if _, err := git.repo.CreateRemote(&config.RemoteConfig{
			Name: "origin",
			URLs: []string{url},
		}); err != nil {
			g.Log().Warningf(git.ctx, "create remote failed: %v", err)
		}
	}

	return git.SaveConfig()
}

func (git *Git) GetRepoURL() string {
	return git.config.RepoURL
}

func (git *Git) SetBranch(branch string) error {
	git.config.Branch = branch
	return git.SaveConfig()
}

func (git *Git) GetBranch() string {
	return git.config.Branch
}

func (git *Git) SetAuthor(name, email string) error {
	git.config.AuthorName = name
	git.config.AuthorEmail = email
	return git.SaveConfig()
}

func (git *Git) GetAuthorName() string {
	return git.config.AuthorName
}

func (git *Git) GetAuthorEmail() string {
	return git.config.AuthorEmail
}

func (git *Git) GetConfig() *GitConfig {
	return git.config
}

func (git *Git) SaveConfig() error {
	workDir := git.cliCmd.String("workspace")
	configDir := filepath.Join(workDir, ".gitconfig")

	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("create config dir failed: %w", err)
	}

	configFile := filepath.Join(configDir, "config.json")
	data, err := json.MarshalIndent(git.config, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config failed: %w", err)
	}

	if err := os.WriteFile(configFile, data, 0644); err != nil {
		return fmt.Errorf("write config failed: %w", err)
	}

	g.Log().Infof(git.ctx, "git config saved to %s", configFile)
	return nil
}

func (git *Git) loadConfig() {
	workDir := git.cliCmd.String("workspace")
	configFile := filepath.Join(workDir, ".gitconfig", "config.json")

	data, err := os.ReadFile(configFile)
	if err != nil {
		g.Log().Debugf(git.ctx, "load git config failed, use default: %v", err)
		return
	}

	var config GitConfig
	if err := json.Unmarshal(data, &config); err != nil {
		g.Log().Warningf(git.ctx, "unmarshal git config failed: %v", err)
		return
	}

	if config.RepoURL != "" {
		git.config.RepoURL = config.RepoURL
	}
	if config.PrivateKey != "" {
		git.config.PrivateKey = config.PrivateKey
	}
	if config.PublicKey != "" {
		git.config.PublicKey = config.PublicKey
	}
	if config.Branch != "" {
		git.config.Branch = config.Branch
	}
	if config.AuthorName != "" {
		git.config.AuthorName = config.AuthorName
	}
	if config.AuthorEmail != "" {
		git.config.AuthorEmail = config.AuthorEmail
	}

	g.Log().Infof(git.ctx, "git config loaded from %s", configFile)
}
