package postgres

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"vibe_market/backend/services/onlineconf/internal/domain"
)

func TestHistoryRepoCreateAndList(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := NewHistoryRepo(db)
	now := time.Now()
	entry := domain.HistoryEntry{ID: 1, EntityType: "config", EntityID: 7, EntityKey: "checkout", Scope: "frontend", Action: "update", OldValue: []byte(`{"v":1}`), NewValue: []byte(`{"v":2}`), ChangedBy: 42, CreatedAt: now}
	insert := `INSERT INTO onlineconf\.oc_history .* VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7, \$8\);`
	mock.ExpectExec(insert).WithArgs("config", int64(7), "checkout", "frontend", "update", []byte(`{"v":1}`), []byte(`{"v":2}`), int64(42)).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := r.Create(entry); err != nil {
		t.Fatal(err)
	}
	entry.OldValue = nil
	entry.NewValue = []byte{}
	mock.ExpectExec(insert).WithArgs("config", int64(7), "checkout", "frontend", "update", nil, nil, int64(42)).WillReturnResult(sqlmock.NewResult(1, 1))
	if err := r.Create(entry); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("database failure")
	mock.ExpectExec(insert).WillReturnError(boom)
	if err := r.Create(entry); !errors.Is(err, boom) {
		t.Fatalf("Create() error = %v", err)
	}
	columns := []string{"id", "entity_type", "entity_id", "entity_key", "scope", "action", "old_value", "new_value", "changed_by", "created_at"}
	query := `SELECT .* FROM onlineconf\.oc_history WHERE .* ORDER BY created_at DESC, id DESC LIMIT \$3;`
	entry.OldValue = []byte(`{"v":1}`)
	entry.NewValue = []byte(`{"v":2}`)
	mock.ExpectQuery(query).WithArgs("config", int64(7), 10).WillReturnRows(sqlmock.NewRows(columns).AddRow(1, "config", 7, "checkout", "frontend", "update", []byte(entry.OldValue), []byte(entry.NewValue), 42, now).AddRow(2, "config", 7, "checkout", "frontend", "create", nil, nil, 42, now))
	got, err := r.List("config", 7, 10)
	if err != nil || len(got) != 2 || !reflect.DeepEqual(got[0], entry) || got[1].OldValue != nil || got[1].NewValue != nil {
		t.Fatalf("List() = %+v, %v", got, err)
	}
	mock.ExpectQuery(query).WithArgs("", int64(0), 10).WillReturnError(boom)
	if _, err := r.List("", 0, 10); !errors.Is(err, boom) {
		t.Fatalf("List() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
