package xorm

import (
	"testing"

	_ "github.com/grafana/grafana/pkg/util/sqlite"
	"github.com/stretchr/testify/require"
)

func newTxEngine(t *testing.T) *Engine {
	t.Helper()
	eng, err := NewEngine("sqlite3", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, eng.Close()) })
	eng.SetMaxOpenConns(1)
	_, err = eng.Exec("CREATE TABLE tx_item (id INTEGER PRIMARY KEY)")
	require.NoError(t, err)
	return eng
}

func countTxItems(t *testing.T, s *Session) int64 {
	t.Helper()
	var n int64
	has, err := s.SQL("SELECT COUNT(*) FROM tx_item").Get(&n)
	require.NoError(t, err)
	require.True(t, has)
	return n
}

func TestTxBeginNestedReturnsError(t *testing.T) {
	s := newTxEngine(t).NewSession()
	defer s.Close()

	require.NoError(t, s.Begin())
	_, err := s.Exec("INSERT INTO tx_item (id) VALUES (1)")
	require.NoError(t, err)

	require.ErrorIs(t, s.Begin(), ErrNestedTransaction)

	// the open transaction is untouched: still usable and still rolls back its work
	_, err = s.Exec("INSERT INTO tx_item (id) VALUES (2)")
	require.NoError(t, err)
	require.Equal(t, int64(2), countTxItems(t, s))
	require.NoError(t, s.Rollback())
	require.Equal(t, int64(0), countTxItems(t, s))
}

func TestTxBeginAfterCommitOrRollback(t *testing.T) {
	s := newTxEngine(t).NewSession()
	defer s.Close()

	require.NoError(t, s.Begin())
	_, err := s.Exec("INSERT INTO tx_item (id) VALUES (1)")
	require.NoError(t, err)
	require.NoError(t, s.Commit())

	require.NoError(t, s.Begin())
	_, err = s.Exec("INSERT INTO tx_item (id) VALUES (2)")
	require.NoError(t, err)
	require.NoError(t, s.Rollback())

	require.NoError(t, s.Begin())
	require.ErrorIs(t, s.Begin(), ErrNestedTransaction)
	require.NoError(t, s.Rollback())

	require.Equal(t, int64(1), countTxItems(t, s))
}
