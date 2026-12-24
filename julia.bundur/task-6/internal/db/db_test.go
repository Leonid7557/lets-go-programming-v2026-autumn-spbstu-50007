package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"github.com/uliabundur90-code/task-6/internal/db"
)

var errTest = errors.New("test error")

func check(t *testing.T, query string, get func(db.DBService) ([]string, error)) {
	t.Helper()

	conn, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer conn.Close()

	service := db.New(conn)

	// успех
	mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Ivan"))

	names, err := get(service)
	require.NoError(t, err)
	require.Equal(t, []string{"Ivan"}, names)

	// ошибка запроса
	mock.ExpectQuery(query).WillReturnError(errTest)

	_, err = get(service)
	require.ErrorIs(t, err, errTest)

	// ошибка чтения строки: NULL нельзя записать в string
	mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))

	_, err = get(service)
	require.Error(t, err)

	// ошибка при переборе строк
	mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, errTest))

	_, err = get(service)
	require.ErrorIs(t, err, errTest)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNames(t *testing.T) {
	t.Parallel()
	check(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()
	check(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}
