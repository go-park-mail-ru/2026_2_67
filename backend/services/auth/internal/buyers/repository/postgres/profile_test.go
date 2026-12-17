package postgres

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	authContract "vibe_market/backend/contracts/auth"
)

func TestBuyerRepoSelectProfiles(t *testing.T) {
	repo, mock := newBuyerRepoTest(t)
	query := `SELECT user_id, name, surname, patronymic, avatar_url
		FROM auth.buyer
		WHERE user_id IN ($1, $2)
		ORDER BY user_id`
	surname, avatar := "Doe", "/avatar.jpg"
	mock.ExpectQuery(query).WithArgs(int64(2), int64(5)).WillReturnRows(sqlmock.NewRows([]string{"user_id", "name", "surname", "patronymic", "avatar_url"}).AddRow(2, "Alice", surname, nil, avatar).AddRow(5, "Bob", nil, nil, nil))
	got, err := repo.SelectProfiles(context.Background(), []int64{2, 5})
	want := []authContract.BuyerProfile{{BuyerID: 2, Name: "Alice", Surname: &surname, AvatarURL: &avatar}, {BuyerID: 5, Name: "Bob"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("SelectProfiles() = %#v, %v; want %#v, nil", got, err, want)
	}

	if got, err = repo.SelectProfiles(context.Background(), nil); err != nil || !reflect.DeepEqual(got, []authContract.BuyerProfile{}) {
		t.Fatalf("empty SelectProfiles() = %#v, %v", got, err)
	}
}

func TestBuyerRepoSelectProfilesErrors(t *testing.T) {
	query := `SELECT user_id, name, surname, patronymic, avatar_url
		FROM auth.buyer
		WHERE user_id IN ($1)
		ORDER BY user_id`
	for _, test := range []struct {
		name string
		rows *sqlmock.Rows
		err  error
	}{
		{name: "query", err: errors.New("query failed")},
		{name: "scan", rows: sqlmock.NewRows([]string{"user_id", "name", "surname", "patronymic", "avatar_url"}).AddRow("bad", "Alice", nil, nil, nil)},
		{name: "iteration", rows: sqlmock.NewRows([]string{"user_id", "name", "surname", "patronymic", "avatar_url"}).AddRow(2, "Alice", nil, nil, nil).RowError(0, errors.New("iteration failed"))},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo, mock := newBuyerRepoTest(t)
			expectation := mock.ExpectQuery(query).WithArgs(int64(2))
			if test.err != nil {
				expectation.WillReturnError(test.err)
			} else {
				expectation.WillReturnRows(test.rows).RowsWillBeClosed()
			}
			if _, err := repo.SelectProfiles(context.Background(), []int64{2}); err == nil {
				t.Fatal("SelectProfiles() returned nil error")
			}
		})
	}
}
