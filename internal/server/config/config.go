package config

import (
	"flag"
	"os"
	"time"
)

type Config struct {
	GRPCAddr string

	DatabaseDSN string

	JWTSecret string

	JWTTTL time.Duration
}

func New() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.GRPCAddr, "grpc-addr", ":3200", "gRPC server address")
	flag.StringVar(&cfg.DatabaseDSN, "dsn", "", "")
	flag.StringVar(&cfg.JWTSecret, "jwt-secret", "changeme", "JWT signing secret")
	flag.DurationVar(&cfg.JWTTTL, "jwt-ttl", 24*time.Hour, "JWT token TTL")

	flag.Parse()

	if v := os.Getenv("GRPC_ADDR"); v != "" {
		cfg.GRPCAddr = v
	}
	if v := os.Getenv("DATABASE_DSN"); v != "" {
		cfg.DatabaseDSN = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWTSecret = v
	}
	if v := os.Getenv("JWT_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.JWTTTL = d
		}
	}

	return cfg
}
