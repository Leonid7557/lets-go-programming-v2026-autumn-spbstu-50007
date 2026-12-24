package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/pouya350/task-6/internal/db"
)

const (
	selectNames  = "SELECT name FROM users"
	selectUnique = "SELECT DISTINCT name FROM users"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowsFailed  = errors.New("rows failed")
)

func newService(t *testing.T, expect func(mock sqlmock.Sqlmock)) db.DBService {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	expect(mock)

	t.Cleanup(func() {
		_ = conn.Close()

		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(conn)
}

func nameRows(values ...string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})

	for _, value := range values {
		rows.AddRow(value)
	}

	return rows
}

func TestGetNamesReturnsAllRows(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery(selectNames).WillReturnRows(nameRows("Ivan", "Maria", "Ivan"))
	})

	got, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Ivan", "Maria", "Ivan"}, got)
}

func TestGetNamesNoRows(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery(selectNames).WillReturnRows(nameRows())
	})

	got, err := service.GetNames()

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestGetNamesQueryFails(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery(selectNames).WillReturnError(errQueryFailed)
	})

	got, err := service.GetNames()

	require.ErrorIs(t, err, errQueryFailed)
	require.ErrorContains(t, err, "db query")
	require.Nil(t, got)
}

func TestGetNamesScanFails(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery(selectNames).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
	})

	got, err := service.GetNames()

	require.ErrorContains(t, err, "rows scanning")
	require.Nil(t, got)
}

func TestGetNamesRowsFail(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		rows := nameRows("Ivan", "Maria").RowError(1, errRowsFailed)
		mock.ExpectQuery(selectNames).WillReturnRows(rows)
	})

	got, err := service.GetNames()

	require.ErrorIs(t, err, errRowsFailed)
	require.ErrorContains(t, err, "rows error")
	require.Nil(t, got)
}

func TestGetUniqueNamesReturnsAllRows(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery(selectUnique).WillReturnRows(nameRows("Ivan", "Maria"))
	})

	got, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Ivan", "Maria"}, got)
}

func TestGetUniqueNamesNoRows(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery(selectUnique).WillReturnRows(nameRows())
	})

	got, err := service.GetUniqueNames()

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestGetUniqueNamesQueryFails(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery(selectUnique).WillReturnError(errQueryFailed)
	})

	got, err := service.GetUniqueNames()

	require.ErrorIs(t, err, errQueryFailed)
	require.ErrorContains(t, err, "db query")
	require.Nil(t, got)
}

func TestGetUniqueNamesScanFails(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		mock.ExpectQuery(selectUnique).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
	})

	got, err := service.GetUniqueNames()

	require.ErrorContains(t, err, "rows scanning")
	require.Nil(t, got)
}

func TestGetUniqueNamesRowsFail(t *testing.T) {
	t.Parallel()

	service := newService(t, func(mock sqlmock.Sqlmock) {
		rows := nameRows("Ivan", "Maria").RowError(1, errRowsFailed)
		mock.ExpectQuery(selectUnique).WillReturnRows(rows)
	})

	got, err := service.GetUniqueNames()

	require.ErrorIs(t, err, errRowsFailed)
	require.ErrorContains(t, err, "rows error")
	require.Nil(t, got)
}
