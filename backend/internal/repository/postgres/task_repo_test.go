package postgres_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/cto/ai-taskmanager/internal/domain"
	"github.com/cto/ai-taskmanager/internal/migrations"
	"github.com/cto/ai-taskmanager/internal/repository/postgres"
	"github.com/cto/ai-taskmanager/internal/testutil"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		// Skip integration tests gracefully when no DB is configured.
		os.Exit(0)
	}

	ctx := context.Background()

	// Run migrations
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		panic("sql.Open: " + err.Error())
	}
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		panic(err)
	}
	if err := goose.Up(db, "."); err != nil {
		panic("goose up: " + err.Error())
	}
	db.Close()

	// Create pool
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic("pgxpool: " + err.Error())
	}
	testPool = pool
	defer pool.Close()

	os.Exit(m.Run())
}

func cleanDB(t *testing.T) {
	t.Helper()
	_, err := testPool.Exec(context.Background(), "TRUNCATE TABLE tasks RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("cleanDB: %v", err)
	}
}

func TestTaskRepo_Create(t *testing.T) {
	cleanDB(t)
	repo := postgres.NewTaskRepo(testPool)

	task := testutil.MakeTask("Integration test task")
	if err := repo.Create(context.Background(), task); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.GetByID(context.Background(), task.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got == nil {
		t.Fatal("expected task, got nil")
	}
	if got.Title != task.Title {
		t.Errorf("title = %q, want %q", got.Title, task.Title)
	}
}

func TestTaskRepo_List_NoFilter(t *testing.T) {
	cleanDB(t)
	repo := postgres.NewTaskRepo(testPool)

	for _, title := range []string{"A", "B", "C"} {
		if err := repo.Create(context.Background(), testutil.MakeTask(title)); err != nil {
			t.Fatal(err)
		}
	}

	tasks, err := repo.List(context.Background(), domain.TaskFilter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(tasks) != 3 {
		t.Errorf("len = %d, want 3", len(tasks))
	}
}

func TestTaskRepo_List_FilterByStatus(t *testing.T) {
	cleanDB(t)
	repo := postgres.NewTaskRepo(testPool)

	done := testutil.MakeTask("done", testutil.WithStatus(domain.StatusDone))
	pending := testutil.MakeTask("pending")
	repo.Create(context.Background(), done)
	repo.Create(context.Background(), pending)

	statusDone := domain.StatusDone
	tasks, err := repo.List(context.Background(), domain.TaskFilter{Status: &statusDone})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Status != domain.StatusDone {
		t.Errorf("expected 1 done task, got %d", len(tasks))
	}
}

func TestTaskRepo_List_SearchByTitle(t *testing.T) {
	cleanDB(t)
	repo := postgres.NewTaskRepo(testPool)

	repo.Create(context.Background(), testutil.MakeTask("Buy groceries"))
	repo.Create(context.Background(), testutil.MakeTask("Call doctor"))

	tasks, err := repo.List(context.Background(), domain.TaskFilter{Search: "grocer"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Buy groceries" {
		t.Errorf("search result unexpected: %+v", tasks)
	}
}

func TestTaskRepo_Update(t *testing.T) {
	cleanDB(t)
	repo := postgres.NewTaskRepo(testPool)

	task := testutil.MakeTask("Original")
	repo.Create(context.Background(), task)

	task.Title = "Updated"
	task.Status = domain.StatusDone
	if err := repo.Update(context.Background(), task); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, _ := repo.GetByID(context.Background(), task.ID)
	if got.Title != "Updated" || got.Status != domain.StatusDone {
		t.Errorf("update not reflected: %+v", got)
	}
}

func TestTaskRepo_Delete(t *testing.T) {
	cleanDB(t)
	repo := postgres.NewTaskRepo(testPool)

	task := testutil.MakeTask("To delete")
	repo.Create(context.Background(), task)

	if err := repo.Delete(context.Background(), task.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	got, err := repo.GetByID(context.Background(), task.ID)
	if err != nil {
		t.Fatalf("GetByID after delete: %v", err)
	}
	if got != nil {
		t.Error("task should be nil after delete")
	}
}

func TestTaskRepo_GetByID_NotFound(t *testing.T) {
	cleanDB(t)
	repo := postgres.NewTaskRepo(testPool)

	got, err := repo.GetByID(context.Background(), testutil.MakeTask("x").ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != nil {
		t.Error("expected nil for missing task")
	}
}
