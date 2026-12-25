package main

import (
	"gqlgen-gorm-gen/infra/db"
	"gqlgen-gorm-gen/infra/db/dbmodel"

	"gorm.io/gen"
)

func main() {
	g := gen.NewGenerator(gen.Config{
		OutPath: "infra/db/query",
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface, // generate mode
	})

	gormdb, err := db.Open(":memory:")
	if err != nil {
		panic(err)
	}

	g.UseDB(gormdb) // reuse your gorm db

	// Generate basic type-safe DAO API following conventions
	g.ApplyBasic(dbmodel.User{}, dbmodel.Post{})

	// Generate the code
	g.Execute()
}
