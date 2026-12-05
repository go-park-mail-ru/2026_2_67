package postgres

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"vibe_market/backend/services/onlineconf/internal/domain"
)

// sqlmock's converter must accept pgx arrays, which are not standard driver values.
type arrayConverter struct{}

func (arrayConverter) ConvertValue(v any) (driver.Value, error) {
	if a, ok := v.(pgtype.FlatArray[int64]); ok {
		return a, nil
	}
	return driver.DefaultParameterConverter.ConvertValue(v)
}

var flagColumns = []string{"id", "key", "scope", "enabled", "rollout_percent", "whitelist", "blacklist", "description", "created_by", "updated_by", "created_at", "updated_at"}

func flagRow(now time.Time) []driver.Value {
	return []driver.Value{int64(7), "checkout", "frontend", true, int64(35), pgtype.FlatArray[int64]{1, 2}, pgtype.FlatArray[int64](nil), "description", int64(11), int64(12), now, now}
}

func TestFeatureFlagRepoCRUD(t *testing.T) {
	now := time.Now()
	want := domain.FeatureFlag{ID: 7, Key: "checkout", Scope: "frontend", Enabled: true, RolloutPercent: 35, Whitelist: []int64{1, 2}, Blacklist: []int64{}, Description: "description", CreatedBy: 11, UpdatedBy: 12, CreatedAt: now, UpdatedAt: now}
	cases := []struct {
		name, query string
		args        []driver.Value
		call        func(*FeatureFlagRepoPostgres) (domain.FeatureFlag, error)
	}{
		{"get", `SELECT .* FROM onlineconf\.oc_feature_flag WHERE id = \$1;`, []driver.Value{int64(7)}, func(r *FeatureFlagRepoPostgres) (domain.FeatureFlag, error) { return r.GetByID(7) }},
		{"create", `INSERT INTO onlineconf\.oc_feature_flag .* VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7, \$8, \$8\) RETURNING .*`, []driver.Value{"checkout", "frontend", true, 35, pgtype.FlatArray[int64]{1, 2}, pgtype.FlatArray[int64]{}, "description", int64(11)}, func(r *FeatureFlagRepoPostgres) (domain.FeatureFlag, error) {
			f := want
			f.Blacklist = nil
			return r.Create(f)
		}},
		{"update", `UPDATE onlineconf\.oc_feature_flag SET enabled = \$2, .* WHERE id = \$1 RETURNING .*`, []driver.Value{int64(7), true, 35, pgtype.FlatArray[int64]{1, 2}, pgtype.FlatArray[int64]{}, "description", int64(12)}, func(r *FeatureFlagRepoPostgres) (domain.FeatureFlag, error) {
			f := want
			f.Blacklist = nil
			return r.Update(f)
		}},
		{"delete", `DELETE FROM onlineconf\.oc_feature_flag WHERE id = \$1 RETURNING .*`, []driver.Value{int64(7)}, func(r *FeatureFlagRepoPostgres) (domain.FeatureFlag, error) { return r.Delete(7) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.ValueConverterOption(arrayConverter{}))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			mock.ExpectQuery(tc.query).WithArgs(tc.args...).WillReturnRows(mock.NewRows(flagColumns).AddRow(flagRow(now)...))
			got, err := tc.call(NewFeatureFlagRepo(db))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestFeatureFlagRepoErrorsAndList(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.ValueConverterOption(arrayConverter{}))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := NewFeatureFlagRepo(db)
	now := time.Now()
	list := `SELECT .* FROM onlineconf\.oc_feature_flag WHERE .* ORDER BY scope ASC, key ASC;`
	mock.ExpectQuery(list).WithArgs("frontend", "check").WillReturnRows(mock.NewRows(flagColumns).AddRow(flagRow(now)...))
	flags, err := r.List("frontend", "check")
	if err != nil || len(flags) != 1 || !reflect.DeepEqual(flags[0].Whitelist, []int64{1, 2}) || flags[0].Blacklist == nil {
		t.Fatalf("List() = %+v, %v", flags, err)
	}
	boom := errors.New("database failure")
	mock.ExpectQuery(list).WithArgs("", "").WillReturnError(boom)
	if _, err := r.List("", ""); !errors.Is(err, boom) {
		t.Fatalf("List() error = %v", err)
	}
	mock.ExpectQuery(`SELECT .* FROM onlineconf\.oc_feature_flag WHERE id = \$1;`).WithArgs(int64(7)).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetByID(7); !errors.Is(err, domain.ErrFeatureFlagNotFound) {
		t.Fatalf("GetByID() error = %v", err)
	}
	mock.ExpectQuery(`INSERT INTO onlineconf\.oc_feature_flag .*`).WillReturnError(&pgconn.PgError{Code: pgUniqueViolationCode})
	if _, err := r.Create(domain.FeatureFlag{}); !errors.Is(err, domain.ErrFeatureFlagAlreadyExists) {
		t.Fatalf("Create() error = %v", err)
	}
	mock.ExpectQuery(`UPDATE onlineconf\.oc_feature_flag .*`).WillReturnError(sql.ErrNoRows)
	if _, err := r.Update(domain.FeatureFlag{}); !errors.Is(err, domain.ErrFeatureFlagNotFound) {
		t.Fatalf("Update() error = %v", err)
	}
	mock.ExpectQuery(`DELETE FROM onlineconf\.oc_feature_flag .*`).WillReturnError(sql.ErrNoRows)
	if _, err := r.Delete(7); !errors.Is(err, domain.ErrFeatureFlagNotFound) {
		t.Fatalf("Delete() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
