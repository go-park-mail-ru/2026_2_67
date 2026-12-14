package postgres

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
	"vibe_market/backend/services/onlineconf/internal/domain"
)

var configColumns = []string{"id", "key", "scope", "value_type", "value", "description", "created_by", "updated_by", "created_at", "updated_at"}

func configRow(now time.Time, value []byte) []driver.Value {
	return []driver.Value{int64(7), "checkout", "frontend", domain.ValueTypeJSON, value, "description", int64(11), int64(12), now, now}
}

func TestConfigRepoCRUDAndMapping(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cases := []struct {
		name  string
		call  func(*ConfigRepoPostgres) (domain.Config, error)
		setup func(sqlmock.Sqlmock)
		want  domain.Config
	}{
		{"get", func(r *ConfigRepoPostgres) (domain.Config, error) { return r.GetByID(7) }, func(m sqlmock.Sqlmock) {
			m.ExpectQuery(regexp.QuoteMeta("SELECT id, key, scope, value_type, value, description, created_by, updated_by, created_at, updated_at\n\t\tFROM onlineconf.oc_config\n\t\tWHERE id = $1;")).WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows(configColumns).AddRow(configRow(now, []byte(`{"enabled":true}`))...))
		}, configFrom(now, []byte(`{"enabled":true}`))},
		{"create", func(r *ConfigRepoPostgres) (domain.Config, error) {
			return r.Create(domain.Config{Key: "checkout", Scope: "frontend", ValueType: domain.ValueTypeJSON, Value: []byte(`{"enabled":true}`), Description: "description", CreatedBy: 11})
		}, func(m sqlmock.Sqlmock) {
			m.ExpectQuery(regexp.QuoteMeta("INSERT INTO onlineconf.oc_config (key, scope, value_type, value, description, created_by, updated_by)\n\t\tVALUES ($1, $2, $3, $4, $5, $6, $6)\n\t\tRETURNING id, key, scope, value_type, value, description, created_by, updated_by, created_at, updated_at;")).WithArgs("checkout", "frontend", domain.ValueTypeJSON, []byte(`{"enabled":true}`), "description", int64(11)).WillReturnRows(sqlmock.NewRows(configColumns).AddRow(configRow(now, []byte(`{"enabled":true}`))...))
		}, configFrom(now, []byte(`{"enabled":true}`))},
		{"update", func(r *ConfigRepoPostgres) (domain.Config, error) {
			return r.Update(domain.Config{ID: 7, ValueType: domain.ValueTypeJSON, Value: []byte(`{"enabled":false}`), Description: "updated", UpdatedBy: 12})
		}, func(m sqlmock.Sqlmock) {
			m.ExpectQuery(regexp.QuoteMeta("UPDATE onlineconf.oc_config\n\t\tSET value_type = $2,\n\t\t    value = $3,\n\t\t    description = $4,\n\t\t    updated_by = $5,\n\t\t    updated_at = NOW()\n\t\tWHERE id = $1\n\t\tRETURNING id, key, scope, value_type, value, description, created_by, updated_by, created_at, updated_at;")).WithArgs(int64(7), domain.ValueTypeJSON, []byte(`{"enabled":false}`), "updated", int64(12)).WillReturnRows(sqlmock.NewRows(configColumns).AddRow(configRow(now, []byte(`{"enabled":false}`))...))
		}, configFrom(now, []byte(`{"enabled":false}`))},
		{"delete", func(r *ConfigRepoPostgres) (domain.Config, error) { return r.Delete(7) }, func(m sqlmock.Sqlmock) {
			m.ExpectQuery(regexp.QuoteMeta("DELETE FROM onlineconf.oc_config\n\t\tWHERE id = $1\n\t\tRETURNING id, key, scope, value_type, value, description, created_by, updated_by, created_at, updated_at;")).WithArgs(int64(7)).WillReturnRows(sqlmock.NewRows(configColumns).AddRow(configRow(now, []byte(`{"enabled":true}`))...))
		}, configFrom(now, []byte(`{"enabled":true}`))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			tc.setup(mock)
			got, err := tc.call(NewConfigRepo(db))
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != tc.want.ID || string(got.Value) != string(tc.want.Value) || got.Key != tc.want.Key {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func configFrom(now time.Time, value []byte) domain.Config {
	return domain.Config{ID: 7, Key: "checkout", Scope: "frontend", ValueType: domain.ValueTypeJSON, Value: value, Description: "description", CreatedBy: 11, UpdatedBy: 12, CreatedAt: now, UpdatedAt: now}
}

func TestConfigRepoListMappingAndErrors(t *testing.T) {
	now := time.Now()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewConfigRepo(db)
	listSQL := regexp.QuoteMeta("SELECT id, key, scope, value_type, value, description, created_by, updated_by, created_at, updated_at\n\t\tFROM onlineconf.oc_config\n\t\tWHERE ($1 = '' OR scope = $1)\n\t\t  AND ($2 = '' OR key ILIKE '%' || $2 || '%' OR description ILIKE '%' || $2 || '%')\n\t\tORDER BY scope ASC, key ASC;")
	mock.ExpectQuery(listSQL).WithArgs("frontend", "check").WillReturnRows(sqlmock.NewRows(configColumns).AddRow(configRow(now, []byte(`{"x":1}`))...))
	got, err := repo.List("frontend", "check")
	if err != nil || len(got) != 1 || string(got[0].Value) != `{"x":1}` {
		t.Fatalf("List() = %+v, %v", got, err)
	}
	mock.ExpectQuery(listSQL).WithArgs("", "").WillReturnError(errors.New("query failed"))
	if _, err := repo.List("", ""); err == nil {
		t.Fatal("List() error = nil")
	}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, key, scope, value_type, value, description, created_by, updated_by, created_at, updated_at\n\t\tFROM onlineconf.oc_config\n\t\tWHERE id = $1;")).WithArgs(int64(7)).WillReturnError(sql.ErrNoRows)
	if _, err := repo.GetByID(7); !errors.Is(err, domain.ErrConfigNotFound) {
		t.Fatalf("GetByID() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestConfigRepoErrorMappings(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewConfigRepo(db)
	createSQL := regexp.QuoteMeta("INSERT INTO onlineconf.oc_config (key, scope, value_type, value, description, created_by, updated_by)\n\t\tVALUES ($1, $2, $3, $4, $5, $6, $6)\n\t\tRETURNING id, key, scope, value_type, value, description, created_by, updated_by, created_at, updated_at;")
	mock.ExpectQuery(createSQL).WillReturnError(&pgconn.PgError{Code: pgUniqueViolationCode})
	if _, err := repo.Create(domain.Config{}); !errors.Is(err, domain.ErrConfigAlreadyExists) {
		t.Fatalf("Create() error = %v", err)
	}
	updateSQL := regexp.QuoteMeta("UPDATE onlineconf.oc_config\n\t\tSET value_type = $2,\n\t\t    value = $3,\n\t\t    description = $4,\n\t\t    updated_by = $5,\n\t\t    updated_at = NOW()\n\t\tWHERE id = $1\n\t\tRETURNING id, key, scope, value_type, value, description, created_by, updated_by, created_at, updated_at;")
	mock.ExpectQuery(updateSQL).WillReturnError(sql.ErrNoRows)
	if _, err := repo.Update(domain.Config{}); !errors.Is(err, domain.ErrConfigNotFound) {
		t.Fatalf("Update() error = %v", err)
	}
	deleteSQL := regexp.QuoteMeta("DELETE FROM onlineconf.oc_config\n\t\tWHERE id = $1\n\t\tRETURNING id, key, scope, value_type, value, description, created_by, updated_by, created_at, updated_at;")
	mock.ExpectQuery(deleteSQL).WillReturnError(sql.ErrNoRows)
	if _, err := repo.Delete(7); !errors.Is(err, domain.ErrConfigNotFound) {
		t.Fatalf("Delete() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
