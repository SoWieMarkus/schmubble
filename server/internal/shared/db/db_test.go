package db

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/config"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

type mockTable struct {
	ID   int    `db:"id,primarykey"`
	Name string `db:"name"`
}

func (m mockTable) TableName() string {
	return "mock_table"
}

func (m mockTable) Indexes() []Index {
	return []Index{
		{
			Name:        "idx_mock_table_name",
			ColumnNames: []string{"name"},
			Unique:      true,
		},
	}
}

func TestHelper_getDatabaseUrl(t *testing.T) {
	conf := config.DatabaseConfig{
		User:         "testuser",
		Password:     "testpass",
		HostName:     "localhost",
		Port:         5432,
		DatabaseName: "testdb",
	}
	expected := "postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable"
	actual := getDatabaseURL(&conf)
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestDB_CreateTable(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	table := db.AddTable(mockTable{})
	if err := db.CreateTable(table); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !db.TableExists(mockTable{}) {
		t.Fatal("expected table to exist")
	}

	mockEntry := &mockTable{ID: 1, Name: "testname"}

	// Check that index was created
	if err := db.Insert(mockEntry); err != nil {
		t.Fatalf("expected no error inserting with unique index, got %v", err)
	}
	// Inserting duplicate (based on unique index) should fail
	if err := db.Insert(&mockTable{ID: 2, Name: "testname"}); err == nil {
		t.Fatal("expected error inserting duplicate index, got nil")
	}

	// Create table again.
	// The gorp.CreateIndex() throws an error if the index already exists.
	// We want to ignore this specific case.
	if err := db.CreateTable(table); err != nil {
		t.Fatalf("expected no error creating existing table, got %v", err)
	}
}

func TestDB_AddTable(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	table := db.AddTable(mockTable{})
	if table == nil {
		t.Fatal("expected table to be added")
	}
}
