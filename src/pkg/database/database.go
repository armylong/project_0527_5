package database

import (
	"fmt"
	"log"

	"github.com/example/sales-commitment-api/src/internal/config"
	"github.com/example/sales-commitment-api/src/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	dsn := cfg.DSN()
	
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	
	if err := autoMigrate(db); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}
	
	log.Println("Database initialized successfully")
	return db, nil
}

func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.SalesCommitment{},
		&models.FulfillmentProof{},
		&models.ReminderSchedule{},
		&models.DeferralRequest{},
		&models.EscalationCase{},
		&models.RiskRollup{},
	)
}
