package auth

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"time"
)

type Config struct {
	PrivateKey        ed25519.PrivateKey
	Issuer            string
	Audience          string
	AccessTokenTTL    time.Duration
	RefreshTokenTTL   time.Duration
	SessionMaxTTL     time.Duration
	RefreshReuseGrace time.Duration
}

func LoadConfig() (Config, error) {
	var (
		conf Config
		err  error
	)

	keyPath := os.Getenv("JWT_PRIVATE_KEY_FILE")
	if keyPath == "" {
		return Config{}, errors.New("JWT_PRIVATE_KEY_FILE is not set")
	}
	if conf.PrivateKey, err = loadPrivateKey(keyPath); err != nil {
		return Config{}, err
	}

	conf.Issuer = envOr("JWT_ISSUER", "messenger-auth")
	conf.Audience = envOr("JWT_AUDIENCE", "messenger")

	durations := []struct {
		dst *time.Duration
		key string
		def time.Duration
	}{
		{&conf.AccessTokenTTL, "ACCESS_TOKEN_TTL", 15 * time.Minute},
		{&conf.RefreshTokenTTL, "REFRESH_TOKEN_TTL", 30 * 24 * time.Hour},
		{&conf.SessionMaxTTL, "SESSION_MAX_TTL", 90 * 24 * time.Hour},
		{&conf.RefreshReuseGrace, "REFRESH_REUSE_GRACE", 10 * time.Second},
	}
	for _, d := range durations {
		*d.dst = d.def
		if v := os.Getenv(d.key); v != "" {
			if *d.dst, err = time.ParseDuration(v); err != nil {
				return Config{}, fmt.Errorf("%s: %w", d.key, err)
			}
		}
	}

	return conf, nil
}

func loadPrivateKey(path string) (ed25519.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read jwt private key: %w", err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("jwt private key: no PEM block found")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse jwt private key: %w", err)
	}
	edKey, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("jwt private key: want ed25519, got %T", key)
	}
	return edKey, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
