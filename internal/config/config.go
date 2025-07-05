package config

import (
	"fmt"
	"github.com/caarlos0/env/v6"
	"runtime"
	"time"
)

type Config struct {
	App           AppConfig
	Database      DatabaseConfig
	JWT           JWTConfig
	SMTP          SMTPConfig
	PasswordReset PasswordResetConfig
}

type AppConfig struct {
	Port        string `env:"PORT" envDefault:"8080"`
	WorkerCount int    `env:"WORKER_COUNT" envDefault:"0"`
}

type DatabaseConfig struct {
	Host     string `env:"DB_HOST,required"`
	Port     int    `env:"DB_PORT" envDefault:"5432"`
	User     string `env:"DB_USER,required"`
	Password string `env:"DB_PASSWORD,required"`
	Name     string `env:"DB_NAME,required"`
	URL      string `env:"DATABASE_URL"`
	MaxConns int    `env:"DB_MAX_CONNS" envDefault:"20"`
}

type JWTConfig struct {
	Secret        string        `env:"JWT_SECRET,required"`
	Expiry        time.Duration `env:"JWT_EXPIRY" envDefault:"15m"`
	RefreshExpiry time.Duration `env:"REFRESH_EXPIRY" envDefault:"168h"`
}

type SMTPConfig struct {
	Host        string `env:"SMTP_HOST" envDefault:""`
	Port        int    `env:"SMTP_PORT" envDefault:"587"`
	User        string `env:"SMTP_USER" envDefault:""`
	Pass        string `env:"SMTP_PASS" envDefault:""`
	From        string `env:"SMTP_FROM" envDefault:"test@example.com"`
	PoolSize    int    `env:"EMAIL_POOL_SIZE" envDefault:"20"`
	QueueSize   int    `env:"EMAIL_QUEUE_SIZE" envDefault:"1000"`
	WorkerCount int    `env:"EMAIL_WORKER_COUNT" envDefault:"50"`
}

type PasswordResetConfig struct {
	TTL         time.Duration `env:"PASSWORD_RESET_TTL" envDefault:"2h"`
	FrontendURL string        `env:"FRONTEND_URL" envDefault:"http://localhost:3000"`
}

func Load() (*Config, error) {
	cfg := &Config{}

	if err := env.Parse(&cfg.App); err != nil {
		return nil, err
	}
	if err := env.Parse(&cfg.Database); err != nil {
		return nil, err
	}
	if err := env.Parse(&cfg.JWT); err != nil {
		return nil, err
	}
	if err := env.Parse(&cfg.SMTP); err != nil {
		return nil, err
	}
	if err := env.Parse(&cfg.PasswordReset); err != nil {
		return nil, err
	}
	if cfg.Database.URL == "" {
		cfg.Database.URL = fmt.Sprintf(
			"postgres://%s:%s@%s:%d/%s?sslmode=disable",
			cfg.Database.User, cfg.Database.Password,
			cfg.Database.Host, cfg.Database.Port, cfg.Database.Name,
		)
	}

	if cfg.App.WorkerCount <= 0 {
		cfg.App.WorkerCount = runtime.NumCPU() * 2
	}

	return cfg, nil
}
