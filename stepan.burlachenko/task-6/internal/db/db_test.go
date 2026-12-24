package db_test

import (
	"context"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"stepan.burlachenko/task-6/internal/db"
)

type testService struct {
	service db.DBService
	mock    sqlmock.Sqlmock
}

func newTestService(t *testing.T) testService {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()

		if err := conn.Close(); err != nil {
			t.Errorf("Closing database: %v", err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("Unmet SQL expectations: %v", err)
		}
	})

	return testService{service: db.New(conn), mock: mock}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNameQuery(t, "SELECT name FROM users", db.DBService.GetNames,
		[]string{"Anna", "Ivan", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNameQuery(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames,
		[]string{"Anna", "Ivan"})
}

func testNameQuery(t *testing.T, query string, getNames func(db.DBService) ([]string, error), want []string) {
	t.Helper()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		test := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"})

		for _, name := range want {
			rows.AddRow(name)
		}

		test.mock.ExpectQuery(query).WithoutArgs().WillReturnRows(rows).RowsWillBeClosed()

		result, err := getNames(test.service)

		require.NoError(t, err)
		require.Equal(t, want, result)
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		test := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"})
		test.mock.ExpectQuery(query).WithoutArgs().WillReturnRows(rows).RowsWillBeClosed()

		result, err := getNames(test.service)

		require.NoError(t, err)
		require.Empty(t, result)
	})

	testNameQueryErrors(t, query, getNames)
}

func testNameQueryErrors(t *testing.T, query string, getNames func(db.DBService) ([]string, error)) {
	t.Helper()

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		test := newTestService(t)
		test.mock.ExpectQuery(query).WithoutArgs().WillReturnError(context.DeadlineExceeded)

		result, err := getNames(test.service)

		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.ErrorContains(t, err, "db query:")
		require.Nil(t, result)
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		test := newTestService(t)

		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow(nil)
		test.mock.ExpectQuery(query).WithoutArgs().WillReturnRows(rows).RowsWillBeClosed()

		result, err := getNames(test.service)

		require.ErrorContains(t, err, "rows scanning:")
		require.Nil(t, result)
	})

	t.Run("rows error", func(t *testing.T) {
		t.Parallel()

		test := newTestService(t)

		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Anna").
			AddRow("Ivan").
			RowError(1, io.ErrUnexpectedEOF)
		test.mock.ExpectQuery(query).WithoutArgs().WillReturnRows(rows).RowsWillBeClosed()

		result, err := getNames(test.service)

		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.ErrorContains(t, err, "rows error:")
		require.Nil(t, result)
	})
}
