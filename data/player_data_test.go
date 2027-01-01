package data

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConnectValidInMemoryReturnsDB tests that
// Connect with a shared in-memory SQLite DSN
// returns a usable database handle and a nil error.
func TestConnectValidInMemoryReturnsDB(t *testing.T) {
	db, err := Connect("file::memory:?cache=shared")
	require.NoError(t, err)
	require.NotNil(t, db)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Ping())
	require.NoError(t, sqlDB.Close())
}

// TestConnectInvalidPathReturnsError tests that
// Connect with an unreachable SQLite file path
// returns a nil handle and a non-nil error instead of terminating.
func TestConnectInvalidPathReturnsError(t *testing.T) {
	missingPath := filepath.Join(t.TempDir(), "missing", "players.db")
	db, err := Connect(missingPath)
	assert.Nil(t, db)
	assert.Error(t, err)
}
