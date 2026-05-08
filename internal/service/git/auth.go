package git

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/ssh"
)

func (git *Git) GenerateSSHKey() error {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("generate ed25519 key failed: %w", err)
	}

	privateKeyPEM, err := ssh.MarshalPrivateKey(privateKey, "")
	if err != nil {
		return fmt.Errorf("marshal private key failed: %w", err)
	}
	git.config.PrivateKey = string(pem.EncodeToMemory(privateKeyPEM))

	publicKey, err := ssh.NewPublicKey(privateKey.Public())
	if err != nil {
		return fmt.Errorf("create public key failed: %w", err)
	}
	git.config.PublicKey = string(ssh.MarshalAuthorizedKey(publicKey))

	g.Log().Infof(git.ctx, "ssh key pair generated successfully")
	return git.SaveConfig()
}

func (git *Git) GetPublicKey() string {
	return git.config.PublicKey
}

func (git *Git) GetPrivateKey() string {
	return git.config.PrivateKey
}
