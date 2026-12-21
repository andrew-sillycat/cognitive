// Package testsupabase runs an isolated copy of the Supabase database
// service. It accepts no application credentials, data paths or remote DSN.
package testsupabase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Image matches the locally deployed Supabase database distribution.
const Image = "supabase/postgres:17.6.1.136"

// Start returns a short-lived DSN for a fresh container. The caller must
// close the pool before calling stop. Never include the DSN in a receipt.
func Start(ctx context.Context) (dsn string, stop func() error, err error) {
	var secret [24]byte
	if _, err = rand.Read(secret[:]); err != nil {
		return "", nil, err
	}
	password := hex.EncodeToString(secret[:])
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "run", "--pull=never", "--rm", "-d", "--tmpfs", "/var/lib/postgresql/data:rw",
		"-p", "127.0.0.1::5432", "-e", "POSTGRES_PASSWORD", "-e", "PGPASSWORD", "-e", "POSTGRES_HOST=/var/run/postgresql",
		"-e", "POSTGRES_DB=postgres", "-e", "PGPORT=5432", Image, "postgres", "-c", "config_file=/etc/postgresql/postgresql.conf", "-c", "cognitive.fixture=isolated")
	cmd.Env = append(os.Environ(), "POSTGRES_PASSWORD="+password, "PGPASSWORD="+password)
	raw, err := cmd.Output()
	if err != nil {
		return "", nil, fmt.Errorf("start %s (requires Docker and locally cached image): %w", Image, err)
	}
	id := strings.TrimSpace(string(raw))
	if len(id) != 64 {
		return "", nil, errors.New("invalid Supabase container ID")
	}
	cleanup := func() error {
		c, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		return exec.CommandContext(c, "docker", "stop", "-t", "2", id).Run()
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, cleanup())
		}
	}()
	raw, err = exec.CommandContext(ctx, "docker", "port", id, "5432/tcp").Output()
	if err != nil {
		return "", nil, err
	}
	addr := strings.TrimSpace(string(raw))
	if host, _, e := net.SplitHostPort(addr); e != nil || host != "127.0.0.1" {
		return "", nil, errors.New("expected private loopback port")
	}
	// The image runs an initialization server on the Unix socket. Require
	// the final TCP server, the Supabase role and both service schemas.
	const check = `SELECT EXISTS(SELECT FROM pg_roles WHERE rolname='supabase_admin') AND to_regnamespace('auth') IS NOT NULL AND to_regnamespace('storage') IS NOT NULL`
	for {
		result, e := exec.CommandContext(ctx, "docker", "exec", id, "psql", "-X", "-h", "127.0.0.1", "-U", "postgres", "-d", "postgres", "-Atc", check).Output()
		if e == nil && strings.TrimSpace(string(result)) == "t" {
			break
		}
		select {
		case <-ctx.Done():
			return "", nil, fmt.Errorf("Supabase database readiness: %w", ctx.Err())
		case <-time.After(400 * time.Millisecond):
		}
	}
	u := url.URL{Scheme: "postgres", Host: addr, User: url.UserPassword("postgres", password), Path: "/postgres", RawQuery: "sslmode=disable"}
	return u.String(), cleanup, nil
}
