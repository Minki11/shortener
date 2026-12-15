package integrationtests

import (
	"context"
	"database/sql"
	"log"
	"os"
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
