// Package testdb gives each integration test its own database on the Postgres that Tilt
// runs (docs/standards/go.md).
package testdb

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/WillerTravassos/showcase/clinic-scheduler/internal/postgres"
)

// lockKey is the advisory lock (a lock on a number instead of a row) held while a test's
// database is created: Postgres copies a template only while nobody is connected to it.
const lockKey = 4_202_612

// New returns a pool on a new, empty database with the migrations applied, dropped when
// the test ends. service names the CloudNativePG cluster "<service>-db", which Tilt
// forwards to port on this machine.
//
// The database is a copy of a migrated template, "<service>_template_<hash of the
// migrations>", made by the first test that needs it.
func New(t *testing.T, service string, port uint16, migrations fs.FS) *pgxpool.Pool {
	t.Helper()

	// The port forward already encrypts. TLS inside it breaks the forward: closing a TLS
	// connection resets it, and one reset ends the forward for every other test.
	server, err := pgx.ParseConfig("host=127.0.0.1 dbname=postgres sslmode=disable")
	require.NoError(t, err)

	server.Port = port
	server.User = "postgres"
	server.Password = superuserPassword(t, service)

	admin, err := pgx.ConnectConfig(t.Context(), server)
	require.NoError(t, err, "Postgres should run in Tilt (make tilt-up PROJECT=clinic-scheduler)")

	// Closing the connection also releases the lock.
	defer func() { require.NoError(t, admin.Close(context.WithoutCancel(t.Context()))) }()

	_, err = admin.Exec(t.Context(), "SELECT pg_advisory_lock($1)", lockKey)
	require.NoError(t, err)

	template := service + "_template_" + hash(t, migrations)
	createTemplate(t, admin, server, template, migrations)

	name := service + "_test_" + strings.ToLower(rand.Text())
	_, err = admin.Exec(t.Context(), "CREATE DATABASE "+quote(name)+" TEMPLATE "+quote(template))
	require.NoError(t, err)

	cfg, err := pgxpool.ParseConfig("")
	require.NoError(t, err)

	cfg.ConnConfig = on(server, name)
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	require.NoError(t, err)

	t.Cleanup(func() {
		pool.Close()
		// The test's own context has ended by now.
		require.NoError(t, drop(context.WithoutCancel(t.Context()), server, name))
	})

	return pool
}

// createTemplate creates the migrated template unless it exists.
func createTemplate(t *testing.T, admin *pgx.Conn, server *pgx.ConnConfig, name string, migrations fs.FS) {
	t.Helper()

	var exists bool

	err := admin.QueryRow(t.Context(), "SELECT EXISTS (SELECT FROM pg_database WHERE datname = $1)", name).Scan(&exists)
	require.NoError(t, err)

	if !exists {
		_, err = admin.Exec(t.Context(), "CREATE DATABASE "+quote(name))
		require.NoError(t, err)
	}

	// An interrupted run may have left the template without its migrations.
	require.NoError(t, postgres.Migrate(on(server, name), migrations))
}

func drop(ctx context.Context, server *pgx.ConnConfig, name string) error {
	admin, err := pgx.ConnectConfig(ctx, server)
	if err != nil {
		return fmt.Errorf("connect to drop %s: %w", name, err)
	}

	// Without FORCE, Postgres waits for the pool's sessions to end instead of cutting them,
	// which would reset the port forward too.
	_, err = admin.Exec(ctx, "DROP DATABASE "+quote(name))

	return errors.Join(err, admin.Close(ctx))
}

// superuserPassword reads the password CloudNativePG generated for the postgres user, which
// only the local overlay enables.
func superuserPassword(t *testing.T, service string) string {
	t.Helper()

	//nolint:gosec // The service name comes from the test, not from input.
	password, err := exec.CommandContext(
		t.Context(),
		"kubectl",
		"--context",
		"kind-local",
		"get",
		"secret",
		service+"-db-superuser",
		"--namespace",
		"clinic-scheduler",
		"--output",
		"go-template={{.data.password | base64decode}}",
	).Output()
	require.NoError(t, err, "the database superuser secret should exist in the local cluster")

	return string(password)
}

// hash identifies the content of the migrations.
func hash(t *testing.T, migrations fs.FS) string {
	t.Helper()

	files, err := fs.Glob(migrations, "*.sql")
	require.NoError(t, err)

	sum := sha256.New()

	for _, file := range files {
		content, readErr := fs.ReadFile(migrations, file)
		require.NoError(t, readErr)

		_, _ = fmt.Fprintf(sum, "%s %d\n%s", file, len(content), content) // a hash never fails to write
	}

	return hex.EncodeToString(sum.Sum(nil))[:12]
}

// on returns server's connection settings for the database name.
func on(server *pgx.ConnConfig, name string) *pgx.ConnConfig {
	cfg := server.Copy()
	cfg.Database = name

	return cfg
}

func quote(name string) string {
	return pgx.Identifier{name}.Sanitize()
}
