package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/zhuzhanyu-der/task-6/internal/db"
)

func openMockDB(t *testing.T, sqlText string, makeRows func() *sqlmock.Rows, queryErr error) *sql.DB {
	t.Helper()

	database, mock, err := sqlmock.New()
	require.NoError(t, err)

	expectation := mock.ExpectQuery(sqlText)

	if queryErr != nil {
		expectation.WillReturnError(queryErr)
	} else {
		expectation.WillReturnRows(makeRows()).RowsWillBeClosed()
	}

	t.Cleanup(func() {
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return database
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT name FROM users"

	cases := []struct {
		name     string
		makeRows func() *sqlmock.Rows
		queryErr error
		want     []string
		errPart  string
		errIs    error
	}{
		{
			name: "rows returned",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("alice").AddRow("bob")
			},
			want: []string{"alice", "bob"},
		},
		{
			name:     "empty result",
			makeRows: func() *sqlmock.Rows { return sqlmock.NewRows([]string{"name"}) },
			want:     nil,
		},
		{
			name:     "query error",
			queryErr: sql.ErrConnDone,
			errPart:  "db query",
			errIs:    sql.ErrConnDone,
		},
		{
			name: "scan error",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow(nil)
			},
			errPart: "rows scanning",
		},
		{
			name: "row iteration error",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("alice").
					AddRow("bob").
					RowError(1, sql.ErrConnDone)
			},
			errPart: "rows error",
			errIs:   sql.ErrConnDone,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			database := openMockDB(t, query, testCase.makeRows, testCase.queryErr)
			service := db.New(database)

			got, err := service.GetNames()

			if testCase.errPart == "" {
				require.NoError(t, err)
				require.Equal(t, testCase.want, got)

				return
			}

			require.ErrorContains(t, err, testCase.errPart)

			if testCase.errIs != nil {
				require.ErrorIs(t, err, testCase.errIs)
			}

			require.Nil(t, got)
		})
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT DISTINCT name FROM users"

	cases := []struct {
		name     string
		makeRows func() *sqlmock.Rows
		queryErr error
		want     []string
		errPart  string
		errIs    error
	}{
		{
			name: "unique rows returned",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow("alice").AddRow("carol")
			},
			want: []string{"alice", "carol"},
		},
		{
			name:     "empty result",
			makeRows: func() *sqlmock.Rows { return sqlmock.NewRows([]string{"name"}) },
			want:     nil,
		},
		{
			name:     "query error",
			queryErr: sql.ErrConnDone,
			errPart:  "db query",
			errIs:    sql.ErrConnDone,
		},
		{
			name: "scan error",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).AddRow(nil)
			},
			errPart: "rows scanning",
		},
		{
			name: "row iteration error",
			makeRows: func() *sqlmock.Rows {
				return sqlmock.NewRows([]string{"name"}).
					AddRow("alice").
					AddRow("carol").
					RowError(1, sql.ErrConnDone)
			},
			errPart: "rows error",
			errIs:   sql.ErrConnDone,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			database := openMockDB(t, query, testCase.makeRows, testCase.queryErr)
			service := db.New(database)

			got, err := service.GetUniqueNames()

			if testCase.errPart == "" {
				require.NoError(t, err)
				require.Equal(t, testCase.want, got)

				return
			}

			require.ErrorContains(t, err, testCase.errPart)

			if testCase.errIs != nil {
				require.ErrorIs(t, err, testCase.errIs)
			}

			require.Nil(t, got)
		})
	}
}
