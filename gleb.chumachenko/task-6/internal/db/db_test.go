package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Sallle-1/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	nameColumn = "name"
	alice      = "Alice"
	bob        = "Bob"
)

type nameCase struct {
	name        string
	mockOnFunc  func(*sqlmock.ExpectedQuery)
	want        []string
	errContains string
}

func casesGetNames() []nameCase {
	return []nameCase{
		{
			name:       "names with duplicates",
			mockOnFunc: mockRows(sqlmock.NewRows([]string{nameColumn}).AddRow(alice).AddRow(bob).AddRow(alice)),
			want:       []string{alice, bob, alice},
		},
		{
			name:       "empty result",
			mockOnFunc: mockRows(sqlmock.NewRows([]string{nameColumn})),
		},
		{
			name:        "query error",
			mockOnFunc:  mockQueryError(sql.ErrConnDone),
			errContains: "db query: " + sql.ErrConnDone.Error(),
		},
		{
			name:        "scan error",
			mockOnFunc:  mockRows(sqlmock.NewRows([]string{nameColumn}).AddRow(alice).AddRow(nil)),
			errContains: "rows scanning:",
		},
		{
			name:        "row error",
			mockOnFunc:  mockRows(sqlmock.NewRows([]string{nameColumn}).AddRow(alice).AddRow(bob).RowError(1, sql.ErrTxDone)),
			errContains: "rows error: " + sql.ErrTxDone.Error(),
		},
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetNames() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			service := helperService(t, "SELECT name FROM users", testCase.mockOnFunc)
			names, err := service.GetNames()

			helperCheckNames(t, testCase, names, err)
		})
	}
}

func casesGetUniqueNames() []nameCase {
	return []nameCase{
		{
			name:       "unique names",
			mockOnFunc: mockRows(sqlmock.NewRows([]string{nameColumn}).AddRow(alice).AddRow(bob)),
			want:       []string{alice, bob},
		},
		{
			name:       "empty result",
			mockOnFunc: mockRows(sqlmock.NewRows([]string{nameColumn})),
		},
		{
			name:        "query error",
			mockOnFunc:  mockQueryError(sql.ErrConnDone),
			errContains: "db query: " + sql.ErrConnDone.Error(),
		},
		{
			name:        "scan error",
			mockOnFunc:  mockRows(sqlmock.NewRows([]string{nameColumn}).AddRow(bob).AddRow(nil)),
			errContains: "rows scanning:",
		},
		{
			name:        "row error",
			mockOnFunc:  mockRows(sqlmock.NewRows([]string{nameColumn}).AddRow(bob).AddRow(alice).RowError(1, sql.ErrTxDone)),
			errContains: "rows error: " + sql.ErrTxDone.Error(),
		},
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range casesGetUniqueNames() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			service := helperService(t, "SELECT DISTINCT name FROM users", testCase.mockOnFunc)
			names, err := service.GetUniqueNames()

			helperCheckNames(t, testCase, names, err)
		})
	}
}

func mockRows(rows *sqlmock.Rows) func(*sqlmock.ExpectedQuery) {
	return func(query *sqlmock.ExpectedQuery) {
		query.WillReturnRows(rows).RowsWillBeClosed()
	}
}

func mockQueryError(err error) func(*sqlmock.ExpectedQuery) {
	return func(query *sqlmock.ExpectedQuery) {
		query.WillReturnError(err)
	}
}

func helperService(t *testing.T, query string, mockOnFunc func(*sqlmock.ExpectedQuery)) db.DBService {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	mockOnFunc(mock.ExpectQuery(query))
	mock.ExpectClose()
	t.Cleanup(func() {
		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(conn)
}

func helperCheckNames(t *testing.T, testCase nameCase, names []string, err error) {
	t.Helper()

	if testCase.errContains != "" {
		require.ErrorContains(t, err, testCase.errContains)
	} else {
		require.NoError(t, err)
	}

	require.Equal(t, testCase.want, names)
}
