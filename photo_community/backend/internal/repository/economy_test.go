package repository

import (
	"context"
	"errors"
	"testing"

	"photo-community-backend/internal/domain/economy"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestProcessLedgerEventDeductsAndWritesLedger(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	event := testEconomyEvent()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS").WithArgs(event.EventID).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("SELECT points_balance FROM user_account").WithArgs(event.UserID).WillReturnRows(sqlmock.NewRows([]string{"points_balance"}).AddRow(int64(10000)))
	mock.ExpectExec("UPDATE user_account SET points_balance").WithArgs(int64(9500), event.UserID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO points_ledger").WithArgs(
		event.UserID, event.ResourceID, event.ActionType, event.PointsDelta,
		int64(9500), event.EventID, event.TraceID,
	).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if err := NewEconomyRepository(db).ProcessLedgerEvent(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProcessLedgerEventAppliesShareReward(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	event := economy.EconomyEvent{
		EventID: "share:2:9:20260615", UserID: 2, ResourceID: 9,
		ActionType: economy.ActionShareReward, PointsDelta: 200,
		Timestamp: 1781532000, TraceID: "trace-share",
	}

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS").WithArgs(event.EventID).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("SELECT points_balance FROM user_account").WithArgs(event.UserID).WillReturnRows(sqlmock.NewRows([]string{"points_balance"}).AddRow(int64(10000)))
	mock.ExpectExec("UPDATE user_account SET points_balance").WithArgs(int64(10200), event.UserID).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO points_ledger").WithArgs(
		event.UserID, event.ResourceID, event.ActionType, event.PointsDelta,
		int64(10200), event.EventID, event.TraceID,
	).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if err := NewEconomyRepository(db).ProcessLedgerEvent(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProcessLedgerEventIsIdempotent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	event := testEconomyEvent()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS").WithArgs(event.EventID).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectCommit()

	if err := NewEconomyRepository(db).ProcessLedgerEvent(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProcessLedgerEventShareRewardIsIdempotent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	event := economy.EconomyEvent{
		EventID: "share:2:9:20260616", UserID: 2, ResourceID: 9,
		ActionType: economy.ActionShareReward, PointsDelta: 200,
		Timestamp: 1781620000, TraceID: "trace-share",
	}

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS").WithArgs(event.EventID).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectCommit()

	if err := NewEconomyRepository(db).ProcessLedgerEvent(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProcessLedgerEventRejectsInsufficientBalance(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	event := testEconomyEvent()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT EXISTS").WithArgs(event.EventID).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectQuery("SELECT points_balance FROM user_account").WithArgs(event.UserID).WillReturnRows(sqlmock.NewRows([]string{"points_balance"}).AddRow(int64(100)))
	mock.ExpectRollback()

	err = NewEconomyRepository(db).ProcessLedgerEvent(context.Background(), event)
	if !errors.Is(err, economy.ErrInsufficientBalance) {
		t.Fatalf("expected insufficient balance, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func testEconomyEvent() economy.EconomyEvent {
	return economy.EconomyEvent{
		EventID: "view:2:9:20260615", UserID: 2, ResourceID: 9,
		ActionType: economy.ActionViewDeduct, PointsDelta: -500,
		Timestamp: 1781532000, TraceID: "trace-1",
	}
}
