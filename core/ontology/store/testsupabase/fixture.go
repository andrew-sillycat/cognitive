package testsupabase

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"sync"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase/connection"
)

// A test binary owns one disposable project. Each test gets its own private
// schema. Re-opening the same key within a test preserves restart semantics.
var project struct {
	sync.Mutex
	dsn   string
	stop  func() error
	names map[testing.TB]map[string]string
}

// Run is called once by TestMain. Start Docker only for tests that use SQL.
func Run(m *testing.M) int {
	code := m.Run()
	if project.stop != nil {
		if err := project.stop(); err != nil {
			fmt.Fprintln(os.Stderr, "stop Supabase:", err)
			return 1
		}
	}
	return code
}

func DSN(t testing.TB, key string) string {
	t.Helper()
	project.Lock()
	defer project.Unlock()
	if project.dsn == "" {
		dsn, stop, err := Start(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		project.dsn, project.stop, project.names = dsn, stop, make(map[testing.TB]map[string]string)
	}
	if project.names[t] == nil {
		project.names[t] = make(map[string]string)
		t.Cleanup(func() { project.Lock(); defer project.Unlock(); delete(project.names, t) })
	}
	if key != "" && project.names[t][key] != "" {
		return project.names[t][key]
	}
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(project.dsn)
	if err != nil {
		t.Fatal("invalid test service URL")
	}
	q := u.Query()
	q.Set("search_path", "cog_test_"+hex.EncodeToString(buf[:]))
	u.RawQuery = q.Encode()
	project.names[t][key] = u.String()
	return u.String()
}

func Open(t testing.TB, key string) (*sql.DB, error) {
	t.Helper()
	db, err := connection.Open(context.Background(), DSN(t, key), "cognitive")
	if err == nil {
		t.Cleanup(func() { db.Close() })
	}
	return db, err
}
