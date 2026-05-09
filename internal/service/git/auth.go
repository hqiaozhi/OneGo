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

func (git *Git) GenerateSSHKey(ctx context.Context, userId int) error {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("generate ed25519 key failed: %w", err)
	}

	privateKeyPEM, err := ssh.MarshalPrivateKey(privateKey, "")
	if err != nil {
		return fmt.Errorf("marshal private key failed: %w", err)
	}

	publicKey, err := ssh.NewPublicKey(privateKey.Public())
	if err != nil {
		return fmt.Errorf("create public key failed: %w", err)
	}

	config, err := git.GetConfig(ctx, userId)
	if err != nil {
		return err
	}
	config.PrivateKey = string(pem.EncodeToMemory(privateKeyPEM))
	config.PublicKey = string(ssh.MarshalAuthorizedKey(publicKey))

	g.Log().Infof(ctx, "ssh key pair generated successfully for user %d", userId)
	return git.SaveConfig(ctx, userId, config)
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
