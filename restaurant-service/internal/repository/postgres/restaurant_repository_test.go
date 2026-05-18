package postgres_test

import (
	"context"
	"database/sql"
	"testing"

	"restaurant-service/internal/domain"
	"restaurant-service/internal/repository/postgres"

	_ "github.com/lib/pq"
)

func TestPostgres_CreateAndGetRestaurant(t *testing.T) {

	db, err := sql.Open("postgres", "postgres://root:secretpassword@localhost:5437/delivery?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to open database connection: %v", err)
	}
	defer db.Close()

	repo := postgres.NewRestaurantRepository(db)

	testRes := &domain.Restaurant{
		Name:    "Integration Test Resto",
		Address: "Test Street 404",
	}

	err = repo.CreateRestaurant(context.Background(), testRes)
	if err != nil {
		t.Fatalf("failed to create restaurant in DB: %v", err)
	}

	if testRes.ID == 0 {
		t.Fatalf("database did not return a generated ID")
	}

	got, err := repo.GetRestaurant(context.Background(), testRes.ID)
	if err != nil {
		t.Fatalf("failed to get restaurant by ID from DB: %v", err)
	}

	if got.Name != "Integration Test Resto" {
		t.Fatalf("expected name to be 'Integration Test Resto', database returned '%s'", got.Name)
	}
}
