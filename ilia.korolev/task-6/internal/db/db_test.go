package db_test

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"ilia.korolev/task-6/internal/db"
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	runNameQueryTests(t, "SELECT name FROM users", func(s db.DBService) ([]string, error) {
		return s.GetNames()
	}, []string{"Alice", "Bob", "Alice"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runNameQueryTests(t, "SELECT DISTINCT name FROM users", func(s db.DBService) ([]string, error) {
		return s.GetUniqueNames()
	}, []string{"Alice", "Bob"})
}

func runNameQueryTests(
	t *testing.T,
	query string,
	call func(db.DBService) ([]string, error),
	wantRows []string,
) {
	t.Helper()

	tests := []struct {
		name      string
		setupMock func(mock sqlmock.Sqlmock)
		want      []string
		wantErr   error
		errSubstr string
	}{
		{
			name: "success",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})

				for _, name := range wantRows {
					rows.AddRow(name)
				}

				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			want: wantRows,
		},
		{
			name: "empty result",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"})
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			want: nil,
		},
		{
			name: "query error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(query).WillReturnError(sql.ErrConnDone)
			},
			wantErr: sql.ErrConnDone,
		},
		{
			name: "scan error on nil value",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow(nil)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			errSubstr: "rows scanning",
		},
		{
			name: "rows iteration error",
			setupMock: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"name"}).
					AddRow("Alice").
					AddRow("Bob").
					RowError(1, sql.ErrTxDone)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			wantErr: sql.ErrTxDone,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			defer func() {
				mock.ExpectClose()
				require.NoError(t, conn.Close())
				require.NoError(t, mock.ExpectationsWereMet())
			}()

			tc.setupMock(mock)

			service := db.New(conn)

			got, err := call(service)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)

				return
			}

			if tc.errSubstr != "" {
				require.ErrorContains(t, err, tc.errSubstr)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
