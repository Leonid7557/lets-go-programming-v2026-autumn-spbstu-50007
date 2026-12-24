package db_test

import (
	"database/sql"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/osirust/task-6/internal/db"
)

func newQuery(t *testing.T, query string) (db.DBService, *sqlmock.ExpectedQuery) {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(conn), mock.ExpectQuery(query)
}

func TestNameQueries(t *testing.T) {
	t.Parallel()

	queries := []struct {
		name string
		sql  string
		call func(db.DBService) ([]string, error)
		want []string
	}{
		{
			name: "GetNames",
			sql:  "SELECT name FROM users",
			call: db.DBService.GetNames,
			want: []string{"Anna", "Max", "Anna"},
		},
		{
			name: "GetUniqueNames",
			sql:  "SELECT DISTINCT name FROM users",
			call: db.DBService.GetUniqueNames,
			want: []string{"Anna", "Max"},
		},
	}

	for _, q := range queries {
		t.Run(q.name+"/success", func(t *testing.T) {
			t.Parallel()

			service, query := newQuery(t, q.sql)
			rows := sqlmock.NewRows([]string{"name"})

			for _, name := range q.want {
				rows.AddRow(name)
			}

			query.WillReturnRows(rows).RowsWillBeClosed()

			names, err := q.call(service)
			require.NoError(t, err)
			require.Equal(t, q.want, names)
		})

		t.Run(q.name+"/empty", func(t *testing.T) {
			t.Parallel()

			service, query := newQuery(t, q.sql)
			query.WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()

			names, err := q.call(service)
			require.NoError(t, err)
			require.Empty(t, names)
		})

		t.Run(q.name+"/query_error", func(t *testing.T) {
			t.Parallel()

			service, query := newQuery(t, q.sql)
			query.WillReturnError(sql.ErrConnDone)

			names, err := q.call(service)
			require.ErrorIs(t, err, sql.ErrConnDone)
			require.Nil(t, names)
		})

		t.Run(q.name+"/null_name", func(t *testing.T) {
			t.Parallel()

			service, query := newQuery(t, q.sql)
			rows := sqlmock.NewRows([]string{"name"}).AddRow("Max").AddRow(nil)
			query.WillReturnRows(rows).RowsWillBeClosed()

			names, err := q.call(service)
			require.ErrorContains(t, err, "rows scanning")
			require.Nil(t, names)
		})

		t.Run(q.name+"/read_error", func(t *testing.T) {
			t.Parallel()

			service, query := newQuery(t, q.sql)
			rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Max")
			query.WillReturnRows(rows.RowError(1, io.ErrUnexpectedEOF)).RowsWillBeClosed()

			names, err := q.call(service)
			require.ErrorIs(t, err, io.ErrUnexpectedEOF)
			require.Nil(t, names)
		})
	}
}
