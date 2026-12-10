package db

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenTwiceKeepsWhatIsThere(t *testing.T) {
	path := filepath.Join(t.TempDir(), "loft.db")

	for range 2 {
		store, err := Open(path)
		require.NoError(t, err)
		cities, err := New(store).ListCities(t.Context())
		require.NoError(t, err)
		require.Len(t, cities, 43)
		require.NoError(t, store.Close())
	}
}

func TestOpenRefusesANewerDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "loft.db")
	store, err := Open(path)
	require.NoError(t, err)
	_, err = store.Exec("PRAGMA user_version = 1000")
	require.NoError(t, err)
	require.NoError(t, store.Close())

	_, err = Open(path)
	require.ErrorContains(t, err, "newer than this loft")
}
