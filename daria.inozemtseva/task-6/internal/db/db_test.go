package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/dashyridze/task-6/internal/db"
)

var errExpected = errors.New("expected error")

type rowTestDB struct {
	names       []string
	errExpected error
	scanErr     bool
	rowsErr     bool
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testTable := []rowTestDB{
		{names: []string{"Ivan", "Gena228"}},
		{errExpected: errExpected},
		{scanErr: true},
		{names: []string{"Ivan"}, rowsErr: true},
	}

	for i, row := range testTable {
		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		dbService := db.New(mockDB)

		switch {
		case row.errExpected != nil:
			mock.ExpectQuery("SELECT name FROM users").WillReturnError(row.errExpected)
		case row.scanErr:
			rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
			mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
		case row.rowsErr:
			rows := mockDBRows(row.names).RowError(0, errExpected)
			mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)
		default:
			mock.ExpectQuery("SELECT name FROM users").WillReturnRows(mockDBRows(row.names))
		}

		mock.ExpectClose()

		names, err := dbService.GetNames()
		if row.errExpected != nil || row.scanErr || row.rowsErr {
			require.Error(t, err, "row: %d", i)
			require.Nil(t, names, "row: %d", i)
		} else {
			require.NoError(t, err, "row: %d", i)
			require.Equal(t, row.names, names, "row: %d", i)
		}

		require.NoError(t, mockDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testTable := []rowTestDB{
		{names: []string{"Ivan", "Gena228"}},
		{errExpected: errExpected},
		{scanErr: true},
		{names: []string{"Ivan"}, rowsErr: true},
	}

	for i, row := range testTable {
		mockDB, mock, err := sqlmock.New()
		require.NoError(t, err)

		dbService := db.New(mockDB)

		switch {
		case row.errExpected != nil:
			mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnError(row.errExpected)
		case row.scanErr:
			rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
			mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)
		case row.rowsErr:
			rows := mockDBRows(row.names).RowError(0, errExpected)
			mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(rows)
		default:
			mock.ExpectQuery("SELECT DISTINCT name FROM users").WillReturnRows(mockDBRows(row.names))
		}

		mock.ExpectClose()

		names, err := dbService.GetUniqueNames()
		if row.errExpected != nil || row.scanErr || row.rowsErr {
			require.Error(t, err, "row: %d", i)
			require.Nil(t, names, "row: %d", i)
		} else {
			require.NoError(t, err, "row: %d", i)
			require.Equal(t, row.names, names, "row: %d", i)
		}

		require.NoError(t, mockDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	}
}

func mockDBRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}
