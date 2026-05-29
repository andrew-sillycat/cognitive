package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	mysqldriver "github.com/go-sql-driver/mysql"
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
	if _, err := adminDB.ExecContext(ctx, "CREATE DATABASE IF NOT EXISTS "+quoteIdentifier(cfg.Name)+" CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		return nil, err
	}
	if cfg.AppHost != "" {
		grantSQL := fmt.Sprintf("GRANT ALL PRIVILEGES ON %s.* TO '%s'@'%s'", quoteIdentifier(cfg.Name), escapeSQLString(cfg.AppUser), escapeSQLString(cfg.AppHost))
		if _, err := adminDB.ExecContext(ctx, grantSQL); err != nil {
			return nil, err
		}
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
	cfg, err := mysqldriver.ParseDSN(baseDSN)
	if err != nil {
		return "", err
	}
	cfg.User = user
	cfg.Passwd = password
	cfg.DBName = instance
	if cfg.Params == nil {
		cfg.Params = map[string]string{}
	}
	cfg.Params["parseTime"] = "true"
	return cfg.FormatDSN(), nil
}

func quoteIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

func escapeSQLString(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
