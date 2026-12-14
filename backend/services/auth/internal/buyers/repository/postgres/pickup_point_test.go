package postgres

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	authContract "vibe_market/backend/contracts/auth"
)

func TestBuyerRepoPickupPoints(t *testing.T) {
	repo, mock := newBuyerRepoTest(t)
	rows := sqlmock.NewRows([]string{"user_id", "longitude", "latitude", "start_time", "end_time"}).AddRow(2, 37.6, 55.7, "09:00", "18:00")
	listQuery := "SELECT user_id, longitude, latitude, start_time::text, end_time::text FROM auth.pickup_point ORDER BY user_id"
	mock.ExpectQuery(listQuery).WillReturnRows(rows).RowsWillBeClosed()
	got, err := repo.List(context.Background())
	want := []authContract.PickupPoint{{PickupPointID: 2, Longitude: 37.6, Latitude: 55.7, StartTime: "09:00", EndTime: "18:00"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %#v, %v; want %#v, nil", got, err, want)
	}
	if got, err = repo.ListByIDs(context.Background(), nil); err != nil || !reflect.DeepEqual(got, []authContract.PickupPoint{}) {
		t.Fatalf("empty ListByIDs() = %#v, %v", got, err)
	}
	byIDs := `
		SELECT user_id, longitude, latitude, start_time::text, end_time::text
		FROM auth.pickup_point
		WHERE user_id IN ($1, $2)
		ORDER BY user_id`
	mock.ExpectQuery(byIDs).WithArgs(int64(2), int64(3)).WillReturnRows(sqlmock.NewRows([]string{"user_id", "longitude", "latitude", "start_time", "end_time"}).AddRow(2, 37.6, 55.7, "09:00", "18:00")).RowsWillBeClosed()
	if _, err = repo.ListByIDs(context.Background(), []int64{2, 3}); err != nil {
		t.Fatal(err)
	}

	nearest := `
		SELECT user_id, longitude, latitude, start_time::text, end_time::text
		FROM auth.pickup_point
		ORDER BY earth_distance(ll_to_earth(latitude, longitude), ll_to_earth($1, $2)), user_id
		LIMIT 1`
	mock.ExpectQuery(nearest).WithArgs(55.7, 37.6).WillReturnRows(sqlmock.NewRows([]string{"user_id", "longitude", "latitude", "start_time", "end_time"}).AddRow(2, 37.6, 55.7, "09:00", "18:00"))
	gotPoint, err := repo.Nearest(context.Background(), 55.7, 37.6)
	if err != nil || gotPoint == nil || gotPoint.PickupPointID != 2 {
		t.Fatalf("Nearest() = %#v, %v", gotPoint, err)
	}
	mock.ExpectQuery(nearest).WithArgs(1.0, 2.0).WillReturnError(sql.ErrNoRows)
	gotPoint, err = repo.Nearest(context.Background(), 1, 2)
	if err != nil || gotPoint != nil {
		t.Fatalf("Nearest() no rows = %#v, %v", gotPoint, err)
	}
}

func TestBuyerRepoPickupPointErrors(t *testing.T) {
	repo, mock := newBuyerRepoTest(t)
	listQuery := "SELECT user_id, longitude, latitude, start_time::text, end_time::text FROM auth.pickup_point ORDER BY user_id"
	mock.ExpectQuery(listQuery).WillReturnError(errors.New("query failed"))
	if _, err := repo.List(context.Background()); err == nil {
		t.Fatal("List() returned nil error")
	}
	nearest := `
		SELECT user_id, longitude, latitude, start_time::text, end_time::text
		FROM auth.pickup_point
		ORDER BY earth_distance(ll_to_earth(latitude, longitude), ll_to_earth($1, $2)), user_id
		LIMIT 1`
	mock.ExpectQuery(nearest).WithArgs(1.0, 2.0).WillReturnError(errors.New("nearest failed"))
	if _, err := repo.Nearest(context.Background(), 1, 2); err == nil {
		t.Fatal("Nearest() returned nil error")
	}
}
