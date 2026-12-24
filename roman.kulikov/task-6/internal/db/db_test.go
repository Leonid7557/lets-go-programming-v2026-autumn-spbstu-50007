package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/MrMAROdev/task-6/internal/db"
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	checkNames(t, db.DBService.GetNames, "SELECT name FROM users", []string{"Anna", "Anna", "Roman"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	checkNames(t, db.DBService.GetUniqueNames, "SELECT DISTINCT name FROM users", []string{"Anna", "Roman"})
}

func checkNames(t *testing.T, get func(db.DBService) ([]string, error), query string, names []string) {
	t.Helper()

	cols := []string{"name"}
	rows := sqlmock.NewRows(cols)

	for _, name := range names {
		rows.AddRow(name)
	}

	tests := []struct {
		name  string
		rows  *sqlmock.Rows
		want  []string
		msg   string
		cause error
	}{
		{name: "users", rows: rows, want: names},
		{name: "empty", rows: sqlmock.NewRows(cols)},
		{name: "query error", msg: "db query", cause: sql.ErrConnDone},
		{name: "null name", rows: sqlmock.NewRows(cols).AddRow(nil), msg: "rows scanning"},
		{
			name:  "second row error",
			rows:  sqlmock.NewRows(cols).AddRow("Anna").AddRow("Roman").RowError(1, sql.ErrConnDone),
			msg:   "rows error",
			cause: sql.ErrConnDone,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() {
				defer conn.Close()

				require.NoError(t, mock.ExpectationsWereMet())
			})

			req := mock.ExpectQuery(query)
			if tc.rows == nil {
				req.WillReturnError(tc.cause)
			} else {
				req.WillReturnRows(tc.rows).RowsWillBeClosed()
			}

			got, err := get(db.New(conn))
			if tc.msg == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.msg)
			}

			if tc.cause != nil {
				require.ErrorIs(t, err, tc.cause)
			}

			require.Equal(t, tc.want, got)
		})
	}
}
