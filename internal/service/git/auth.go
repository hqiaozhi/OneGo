package git

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/ssh"
)

func (git *Git) GenerateSSHKey(ctx context.Context, userId int, authorName, authorEmail string) (string, string, error) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("generate ed25519 key failed: %w", err)
	}

	privateKeyPEM, err := ssh.MarshalPrivateKey(privateKey, "")
	if err != nil {
		return "", "", fmt.Errorf("marshal private key failed: %w", err)
	}

	publicKey, err := ssh.NewPublicKey(privateKey.Public())
	if err != nil {
		return "", "", fmt.Errorf("create public key failed: %w", err)
	}

	// 生成公钥并添加注释（类似 ssh-keygen -C "email" 的效果）
	publicKeyBytes := ssh.MarshalAuthorizedKey(publicKey)
	// 去掉末尾的换行符，添加邮箱注释，再添加换行符
	publicKeyStr := string(publicKeyBytes)
	if len(publicKeyStr) > 0 && publicKeyStr[len(publicKeyStr)-1] == '\n' {
		publicKeyStr = publicKeyStr[:len(publicKeyStr)-1]
	}
	// 添加邮箱作为注释
	if authorEmail != "" {
		publicKeyStr = publicKeyStr + " " + authorEmail
	} else if authorName != "" {
		publicKeyStr = publicKeyStr + " " + authorName
	}
	publicKeyStr = publicKeyStr + "\n"

	privateKeyStr := string(pem.EncodeToMemory(privateKeyPEM))

	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return "", "", err
	}
	config.PrivateKey = privateKeyStr
	config.PublicKey = publicKeyStr
	if authorName != "" {
		config.AuthorName = authorName
	}
	if authorEmail != "" {
		config.AuthorEmail = authorEmail
	}

	g.Log().Infof(ctx, "ssh key pair generated successfully for user %d", userId)
	err = git.SaveConfig(ctx, userId, config)
	if err != nil {
		return "", "", err
	}
	return publicKeyStr, privateKeyStr, nil
}

func (git *Git) GetPublicKey(ctx context.Context, userId int) (string, error) {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return "", err
	}
	return config.PublicKey, nil
}

func (git *Git) GetPrivateKey(ctx context.Context, userId int) (string, error) {
	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return "", err
	}
	return config.PrivateKey, nil
}
