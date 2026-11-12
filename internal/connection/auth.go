package connection

import (
	"golang.org/x/crypto/ssh"
	"os"
	"server-installer/internal/config"
)

func Auth(a config.Auth) (ssh.AuthMethod, error) {
	if a.KeyPath == "" {
		return ssh.Password(a.Password), nil
	}
	data, err := os.ReadFile(a.KeyPath)
	if err != nil {
		return nil, err
	}
	var signer ssh.Signer
	if a.Passphrase != "" {
		signer, err = ssh.ParsePrivateKeyWithPassphrase(data, []byte(a.Passphrase))
	} else {
		signer, err = ssh.ParsePrivateKey(data)
	}
	if err != nil {
		return nil, err
	}
	return ssh.PublicKeys(signer), nil
}
