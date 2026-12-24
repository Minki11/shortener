package integrationtests

import (
	"context"
	"database/sql"
	"log"
	"os"
	"shortener/internal/models"
	"shortener/internal/repository"
	"shortener/internal/utils"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx, "postgres:16",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5*time.Second)),
	)
	if err != nil {
		log.Fatalf("Не удалось запустить контейнер: %s", err)
	}

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	testDB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	migrator, err := migrate.New("file://../migrations", connStr)
	if err != nil {
		log.Fatal(err)
	}

	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal(err)
	}

	code := m.Run()

	if err := testDB.Close(); err != nil {
		log.Printf("failed to close testDB: %v", err)
	}
	if err := pgContainer.Terminate(ctx); err != nil {
		log.Printf("failed to terminate postgres container: %v", err)
	}
	os.Exit(code)
}

func TestUserRepo_Register(t *testing.T) {
	repo := repository.NewUserRepo(testDB)

	user, err := repo.Register("test@mail.ru", "Hash_password")
	if err != nil {
		t.Fatal(err)
	}

	if user.ID <= 0 {
		t.Error("invalid userID, it must be > 0")
	}
	if user.Email != "test@mail.ru" {
		t.Errorf("test@mail.ru != %s", user.Email)
	}

	_, err = repo.Register("test@mail.ru", "Hash_password")
	if err == nil {
		t.Error("err is not nil")
	}

	founduser, err := repo.GetUserByEmail("test@mail.ru")
	if err != nil {
		t.Fatalf("search errorЖ %v", err)
	}

	if founduser.ID != user.ID {
		t.Errorf("founduser.ID %d != user.ID %d", founduser.ID, user.ID)
	}
}

func TestLinkRepo_CreateLink(t *testing.T) {
	userRepo := repository.NewUserRepo(testDB)
	linkRepo := repository.NewRepository(testDB)

	user, _ := userRepo.Register("test2@mail.ru", "hash_password")

	shortCode, _ := utils.GenerateCode(6)

	link, err := linkRepo.CreateLink(user.ID, "https://github.com/Minki11/shortener", shortCode)
	if err != nil {
		t.Fatalf("error created link %v", err)
	}
	if link.ShortCode != shortCode {
		t.Errorf("%s != %s", link.ShortCode, shortCode)
	}

	foundLink, err := linkRepo.GetByCode(shortCode)
	if err != nil {
		t.Fatalf("invalid get by id %v", err)
	}
	if foundLink.UserID != user.ID {
		t.Error("invalid user id")
	}

}

func TestRecordClick(t *testing.T) {
	linkRepo := repository.NewRepository(testDB)
	userRepo := repository.NewUserRepo(testDB)

	user, _ := userRepo.Register("qwe@gmail.com", "hash")

	link, _ := linkRepo.CreateLink(user.ID, "https://google.com", "123456")

	ev := models.ClickEvent{
		LinkID: link.ID,
		Code:   "123456",
		Date:   time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC),
		Source: "t.me",
	}

	_ = linkRepo.RecordClick(ev)
	_ = linkRepo.RecordClick(ev)

	query1 := `
		SELECT clicks FROM link_stats where link_id = $1`

	var clicks int
	if err := testDB.QueryRow(query1, link.ID).Scan(&clicks); err != nil {
		t.Fatalf("error db %v", err)
	}

	if clicks != 2 {
		t.Error("error record click")
	}

	query2 := `
		SELECT clicks FROM link_sources where link_id = $1`

	if err := testDB.QueryRow(query2, link.ID).Scan(&clicks); err != nil {
		t.Fatalf("error db %v", err)
	}

	if clicks != 2 {
		t.Error("error record click")
	}
}

func TestGetDailyStats(t *testing.T) {
	linkRepo := repository.NewRepository(testDB)
	userRepo := repository.NewUserRepo(testDB)

	user, _ := userRepo.Register("qwe123@gmail.com", "hash")

	link, _ := linkRepo.CreateLink(user.ID, "https://google.com", "dayly1")

	dayOut := time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, time.December, 15, 12, 0, 0, 0, time.UTC)
	day1 := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)

	clicks := []models.ClickEvent{
		{LinkID: link.ID, Code: link.ShortCode, Date: dayOut, Source: "direct"},
		{LinkID: link.ID, Code: link.ShortCode, Date: day2, Source: "google.com"},
		{LinkID: link.ID, Code: link.ShortCode, Date: day1, Source: "google.com"},
		{LinkID: link.ID, Code: link.ShortCode, Date: day1, Source: "t.me"},
	}

	for _, ev := range clicks {
		if err := linkRepo.RecordClick(ev); err != nil {
			t.Fatalf("RecordClick failed: %v", err)
		}
	}

	from := time.Date(2026, time.December, 5, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.December, 20, 0, 0, 0, 0, time.UTC)

	stats, err := linkRepo.GetDailyStats(link.ID, from, to)
	if err != nil {
		t.Fatalf("GetDailyStats failed: %v", err)
	}
	if len(stats) != 2 {
		t.Fatalf("2 days != %d", len(stats))
	}

	if stats[0].Date != "2026-12-10" || stats[0].Clicks != 2 {
		t.Errorf("invalid first: 2026-12-10 and 2 clicks != %s and %d", stats[0].Date, stats[0].Clicks)
	}
	if stats[1].Date != "2026-12-15" || stats[1].Clicks != 1 {
		t.Errorf("invalid second: 2026-12-15 and 1 clicks != %s and %d", stats[1].Date, stats[1].Clicks)
	}
}
