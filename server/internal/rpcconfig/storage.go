// Package rpcconfig assembles infrastructure options for RPC processes only.
package rpcconfig

import (
	"Noviterra/server/infrastructure/email"
	"Noviterra/server/infrastructure/storage/cache"
	"Noviterra/server/infrastructure/storage/repo"
	"Noviterra/server/internal/settings"
	"Noviterra/server/pkg/security/jwtauth"
)

func MySQL() repo.RepoConfig {
	return repo.RepoConfig{
		UserName: settings.String("MYSQL_USER", "root"),
		Password: settings.String("MYSQL_PASSWORD", ""),
		Host:     settings.String("MYSQL_HOST", "127.0.0.1"),
		Port:     settings.Int("MYSQL_PORT", 3306),
		DBName:   settings.String("MYSQL_DATABASE", "noviterra"),
	}
}

func Redis() cache.RedisConfig {
	return cache.RedisConfig{
		Addr:     settings.String("REDIS_ADDR", "127.0.0.1:6379"),
		Password: settings.String("REDIS_PASSWORD", ""),
		DB:       settings.Int("REDIS_DB", 0),
	}
}

func JWT() jwtauth.AuthenticationConfig {
	return jwtauth.AuthenticationConfig{
		AccessSecret:  settings.Required("JWT_ACCESS_SECRET"),
		RefreshSecret: settings.Required("JWT_REFRESH_SECRET"),
		AccessExpire:  int64(settings.Int("JWT_ACCESS_EXPIRE", 7200)),
		RefreshExpire: int64(settings.Int("JWT_REFRESH_EXPIRE", 604800)),
	}
}

func SMTP(domain string) email.EmailConfig {
	return email.EmailConfig{
		Host:     settings.String("SMTP_HOST", "smtp.163.com"),
		Port:     settings.Int("SMTP_PORT", 465),
		User:     settings.String("SMTP_USER", ""),
		From:     settings.String("SMTP_FROM", ""),
		Password: settings.String(domain+"_SMTP_PASSWORD", ""),
	}
}
