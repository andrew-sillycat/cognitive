package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var instanceNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type InstanceConfig struct {
	Name        string
	AdminDSN    string
	AppUser     string
	AppPassword string
	AppHost     string
}

type InstanceReport struct {
	Name   string `json:"name"`
	AppDSN string `json:"app_dsn"`
}

func EnsureInstance(ctx context.Context, adminDB *sql.DB, cfg InstanceConfig) (*InstanceReport, error) {
	if !instanceNamePattern.MatchString(cfg.Name) {
		return nil, fmt.Errorf("invalid instance name %q", cfg.Name)
	}
	if cfg.AppUser == "" {
		return nil, fmt.Errorf("app user is required")
	}
	var exists int
	err := pgQueryRow(ctx, adminDB, "SELECT 1 FROM pg_database WHERE datname = ?", cfg.Name).Scan(&exists)
	if err == sql.ErrNoRows {
		if _, execErr := adminDB.ExecContext(ctx, "CREATE DATABASE "+quoteIdentifier(cfg.Name)+" ENCODING 'UTF8'"); execErr != nil {
			return nil, execErr
		}
	} else if err != nil {
		return nil, err
	}
	grantSQL := fmt.Sprintf("GRANT ALL PRIVILEGES ON DATABASE %s TO %s", quoteIdentifier(cfg.Name), quoteIdentifier(cfg.AppUser))
	if _, err := adminDB.ExecContext(ctx, grantSQL); err != nil {
		return nil, err
	}
	appDSN, err := BuildInstanceDSN(cfg.AdminDSN, cfg.AppUser, cfg.AppPassword, cfg.Name)
	if err != nil {
		return nil, err
	}
	return &InstanceReport{Name: cfg.Name, AppDSN: appDSN}, nil
}

func BuildInstanceDSN(baseDSN, user, password, instance string) (string, error) {
	if !instanceNamePattern.MatchString(instance) {
		return "", fmt.Errorf("invalid instance name %q", instance)
	}
	u, err := url.Parse(baseDSN)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return "", fmt.Errorf("invalid postgres DSN %q (expected postgres://...)", baseDSN)
	}
	if user != "" {
		if password != "" {
			u.User = url.UserPassword(user, password)
		} else {
			u.User = url.User(user)
		}
	}
	u.Path = "/" + instance
	return u.String(), nil
}

func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
