package git

import (
	"context"
	"fmt"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"

	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

func (git *Git) GetConfig(ctx context.Context, userId int) (*GitConfig, error) {
	record, err := dao.GitConfigs.Ctx(ctx).Where(dao.GitConfigs.Columns().UserId, userId).One()
	if err != nil {
		g.Log().Errorf(ctx, "get git config failed: %v", err)
		return nil, err
	}

	if record == nil {
		// 如果没有找到记录，返回默认配置
		g.Log().Infof(ctx, "no git config found for user %d, returning default", userId)
		return &GitConfig{
			RepoURL:     "",
			PrivateKey:  "",
			PublicKey:   "",
			Branch:      "main",
			Path:        "/",
			AuthorName:  "OneGo",
			AuthorEmail: "onego@example.com",
		}, nil
	}

	var config entity.GitConfigs
	if err = record.Struct(&config); err != nil {
		g.Log().Errorf(ctx, "parse git config failed: %v", err)
		return nil, err
	}

	g.Log().Infof(ctx, "got git config for user %d: repoUrl=%s, hasPrivateKey=%v, hasPublicKey=%v",
		userId, config.RepoUrl, config.PrivateKey != "", config.PublicKey != "")

	return &GitConfig{
		RepoURL:     config.RepoUrl,
		PrivateKey:  config.PrivateKey,
		PublicKey:   config.PublicKey,
		Branch:      config.Branch,
		Path:        config.Path,
		AuthorName:  config.AuthorName,
		AuthorEmail: config.AuthorEmail,
	}, nil
}

func (git *Git) SaveConfig(ctx context.Context, userId int, config *GitConfig) error {
	existing, err := dao.GitConfigs.Ctx(ctx).Where(dao.GitConfigs.Columns().UserId, userId).One()
	if err != nil {
		return fmt.Errorf("check existing config failed: %w", err)
	}

	if existing == nil {
		_, err = dao.GitConfigs.Ctx(ctx).Data(map[string]interface{}{
			dao.GitConfigs.Columns().UserId:      userId,
			dao.GitConfigs.Columns().RepoUrl:     config.RepoURL,
			dao.GitConfigs.Columns().PrivateKey:  config.PrivateKey,
			dao.GitConfigs.Columns().PublicKey:   config.PublicKey,
			dao.GitConfigs.Columns().Branch:      config.Branch,
			dao.GitConfigs.Columns().Path:        config.Path,
			dao.GitConfigs.Columns().AuthorName:  config.AuthorName,
			dao.GitConfigs.Columns().AuthorEmail: config.AuthorEmail,
			dao.GitConfigs.Columns().CreatedAt:   gtime.Now(),
			dao.GitConfigs.Columns().UpdatedAt:   gtime.Now(),
		}).Insert()
		if err != nil {
			return fmt.Errorf("insert git config failed: %w", err)
		}
	} else {
		_, err = dao.GitConfigs.Ctx(ctx).
			Where(dao.GitConfigs.Columns().UserId, userId).
			Data(map[string]interface{}{
				dao.GitConfigs.Columns().RepoUrl:     config.RepoURL,
				dao.GitConfigs.Columns().PrivateKey:  config.PrivateKey,
				dao.GitConfigs.Columns().PublicKey:   config.PublicKey,
				dao.GitConfigs.Columns().Branch:      config.Branch,
				dao.GitConfigs.Columns().Path:        config.Path,
				dao.GitConfigs.Columns().AuthorName:  config.AuthorName,
				dao.GitConfigs.Columns().AuthorEmail: config.AuthorEmail,
				dao.GitConfigs.Columns().UpdatedAt:   gtime.Now(),
			}).Update()
		if err != nil {
			return fmt.Errorf("update git config failed: %w", err)
		}
	}

	g.Log().Infof(ctx, "git config saved for user %d", userId)
	return nil
}

func (git *Git) SetRepoURL(ctx context.Context, userId int, url string) error {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}
	config.RepoURL = url

	if git.IsRepoInitialized(ctx, userId) {
		session := git.getSession(userId)
		if session != nil && session.repo != nil {
			_, err := session.repo.Remote("origin")
			if err == nil {
				if err := session.repo.DeleteRemote("origin"); err != nil {
					g.Log().Warningf(ctx, "delete old remote failed: %v", err)
				}
			}

			_, err = session.repo.CreateRemote(&gitconfig.RemoteConfig{
				Name: "origin",
				URLs: []string{url},
			})
			if err != nil {
				g.Log().Warningf(ctx, "create remote failed: %v", err)
			}
		}
	}

	return git.SaveConfig(ctx, userId, config)
}

func (git *Git) GetRepoURL(ctx context.Context, userId int) (string, error) {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return "", err
	}
	return config.RepoURL, nil
}

func (git *Git) SetBranch(ctx context.Context, userId int, branch string) error {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}
	config.Branch = branch
	return git.SaveConfig(ctx, userId, config)
}

func (git *Git) GetBranch(ctx context.Context, userId int) (string, error) {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return "", err
	}
	return config.Branch, nil
}

func (git *Git) SetAuthor(ctx context.Context, userId int, name, email string) error {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}
	config.AuthorName = name
	config.AuthorEmail = email
	return git.SaveConfig(ctx, userId, config)
}

func (git *Git) GetAuthorName(ctx context.Context, userId int) (string, error) {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return "", err
	}
	return config.AuthorName, nil
}

func (git *Git) GetAuthorEmail(ctx context.Context, userId int) (string, error) {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return "", err
	}
	return config.AuthorEmail, nil
}
