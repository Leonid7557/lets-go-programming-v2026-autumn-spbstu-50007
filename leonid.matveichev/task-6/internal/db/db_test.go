package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Leonid7557/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

const (
	queryNames       = "SELECT name FROM users"
	queryUniqueNames = "SELECT DISTINCT name FROM users"
)

var (
	errQueryExpected = errors.New("expected query error")
	errRowsExpected  = errors.New("expected rows error")
)

type dbMethod func(db.DBService) ([]string, error)

type successCase struct {
	names       []string
	errExpected error
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	checkSuccessCases(t, queryNames, db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	checkSuccessCases(t, queryUniqueNames, db.DBService.GetUniqueNames)
}

func TestGetNamesScanError(t *testing.T) {
	t.Parallel()

	checkScanError(t, queryNames, db.DBService.GetNames)
}

func TestGetUniqueNamesScanError(t *testing.T) {
	t.Parallel()

	checkScanError(t, queryUniqueNames, db.DBService.GetUniqueNames)
}

func TestGetNamesRowsError(t *testing.T) {
	t.Parallel()

	checkRowsError(t, queryNames, db.DBService.GetNames)
}

func TestGetUniqueNamesRowsError(t *testing.T) {
	t.Parallel()

	checkRowsError(t, queryUniqueNames, db.DBService.GetUniqueNames)
}

func checkSuccessCases(t *testing.T, query string, method dbMethod) {
	t.Helper()

	cases := []successCase{
		{names: []string{"Ivan", "Gena228"}},
		{names: nil, errExpected: errQueryExpected},
	}

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer mockDB.Close()

	service := db.New(mockDB)

	for index, testCase := range cases {
		mock.ExpectQuery(query).
			WillReturnRows(buildRows(testCase.names)).
			WillReturnError(testCase.errExpected)

		names, err := method(service)

		if testCase.errExpected != nil {
			require.ErrorIs(t, err, testCase.errExpected, "case:%d", index)
			require.Nil(t, names, "case:%d", index)

			continue
		}

		require.NoError(t, err, "case:%d", index)
		require.Equal(t, testCase.names, names, "case:%d", index)
	}
}

func checkScanError(t *testing.T, query string, method dbMethod) {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer mockDB.Close()

	service := db.New(mockDB)

	mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))

	names, err := method(service)

	require.Error(t, err)
	require.Contains(t, err.Error(), "rows scanning")
	require.Nil(t, names)
}

func checkRowsError(t *testing.T, query string, method dbMethod) {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer mockDB.Close()

	service := db.New(mockDB)

	rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").RowError(0, errRowsExpected)
	mock.ExpectQuery(query).WillReturnRows(rows)

	names, err := method(service)

	require.ErrorIs(t, err, errRowsExpected)
	require.Contains(t, err.Error(), "rows error:")
	require.Nil(t, names)
}

func buildRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})

	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}
