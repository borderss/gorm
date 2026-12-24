// Command deadcode uses GORM the way a small program does.
// TestLinkerDropsUnusedMethods builds it and looks at what the linker kept.
package main

import (
	"gorm.io/gorm"
	"gorm.io/gorm/utils/tests"
)

type user struct {
	ID   uint
	Name string
}

func main() {
	db, err := gorm.Open(tests.DummyDialector{}, &gorm.Config{DryRun: true})
	if err != nil {
		panic(err)
	}

	var users []user
	db.Where("name = ?", "gorm").Find(&users)
	db.Create(&user{Name: "gorm"})
}
