package db_test

import (
	"database/sql"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Voresot/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

type nameQuery struct {
	label     string
	statement string
	read      func(db.DBService) ([]string, error)
	want      []string
}

func TestUserNameQueries(t *testing.T) {
	t.Parallel()

	queries := []nameQuery{
		{
			label:     "full_user_list",
			statement: "SELECT name FROM users",
			read:      db.DBService.GetNames,
			want:      []string{"Nora", "Ilya", "Nora"},
		},
		{
			label:     "distinct_user_list",
			statement: "SELECT DISTINCT name FROM users",
			read:      db.DBService.GetUniqueNames,
			want:      []string{"Rita", "Denis"},
		},
	}

	for _, query := range queries {
		t.Run(query.label, func(t *testing.T) {
			t.Parallel()

			checkNameRows(t, query)
			checkNameReadErrors(t, query)
		})
	}
}

func checkNameRows(t *testing.T, query nameQuery) {
	t.Helper()

	t.Run("rows_in_query_order", func(t *testing.T) {
		t.Parallel()

		service, expectation := openNameFixture(t, query.statement)
		rows := sqlmock.NewRows([]string{"name"})

		for _, name := range query.want {
			rows.AddRow(name)
		}

		expectation.WillReturnRows(rows).RowsWillBeClosed()

		names, err := query.read(service)
		require.NoError(t, err)
		require.Equal(t, query.want, names)
	})

	t.Run("table_has_no_rows", func(t *testing.T) {
		t.Parallel()

		service, expectation := openNameFixture(t, query.statement)
		expectation.WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()

		names, err := query.read(service)
		require.NoError(t, err)
		require.Empty(t, names)
	})
}

func checkNameReadErrors(t *testing.T, query nameQuery) {
	t.Helper()

	t.Run("query_refused", func(t *testing.T) {
		t.Parallel()

		service, expectation := openNameFixture(t, query.statement)
		expectation.WillReturnError(sql.ErrConnDone)

		names, err := query.read(service)
		require.ErrorIs(t, err, sql.ErrConnDone)
		require.Nil(t, names)
	})

	t.Run("name_column_is_null", func(t *testing.T) {
		t.Parallel()

		service, expectation := openNameFixture(t, query.statement)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Olga").AddRow(nil)
		expectation.WillReturnRows(rows).RowsWillBeClosed()

		names, err := query.read(service)
		require.ErrorContains(t, err, "rows scanning:")
		require.Nil(t, names)
	})

	t.Run("read_stops_mid_result", func(t *testing.T) {
		t.Parallel()

		service, expectation := openNameFixture(t, query.statement)
		rows := sqlmock.NewRows([]string{"name"}).
			AddRow("Lev").
			AddRow("Marta").
			RowError(1, io.ErrUnexpectedEOF)
		expectation.WillReturnRows(rows).RowsWillBeClosed()

		names, err := query.read(service)
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.Nil(t, names)
	})
}

func openNameFixture(t *testing.T, statement string) (db.DBService, *sqlmock.ExpectedQuery) {
	t.Helper()

	conn, database, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		database.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, database.ExpectationsWereMet())
	})

	return db.New(conn), database.ExpectQuery(statement).WithoutArgs()
}
