package handler

import (
	"context"
	"database/sql"
	"os"
	"testing"

	appdb "typespec-oai-codegen/db"
	"typespec-oai-codegen/generated"
	"typespec-oai-codegen/generated/db"

	_ "github.com/mattn/go-sqlite3"
)

func TestUserServiceCreate(t *testing.T) {
	sqlite3, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlite3.Close()
	sqlite3.SetMaxOpenConns(1)

	schema, err := os.ReadFile("../db/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sqlite3.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	h := NewHandler(*db.New(sqlite3), appdb.NewTransactionerImpl(sqlite3))

	res, err := h.UserServiceCreate(ctx, generated.UserServiceCreateRequestObject{
		Body: &generated.UserServiceCreateJSONRequestBody{Name: "user1", Email: "user1@example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	created := generated.User(res.(generated.UserServiceCreate200JSONResponse))
	if created.Id == "" {
		t.Error("id must be generated")
	}

	list, err := h.UserServiceList(ctx, generated.UserServiceListRequestObject{})
	if err != nil {
		t.Fatal(err)
	}
	users := list.(generated.UserServiceList200JSONResponse)
	if len(users) != 1 || users[0] != created {
		t.Errorf("got %v, want [%v]", users, created)
	}
}
