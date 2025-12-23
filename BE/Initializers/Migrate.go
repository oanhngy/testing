package Initializers

import (
	"log"
	"wan-api-kol-event/Models"
)

func Migrate() {
	if DB == nil {
		log.Fatal("DB is nil. ConnectToDB must be called first.")
	}

	if err := DB.AutoMigrate(&Models.Kol{}); err != nil {
		// KHÔNG fatal – chỉ log warning
		log.Println("Warning: auto migrate failed:", err)
	} else {
		log.Println("Database migration completed")
	}
}
