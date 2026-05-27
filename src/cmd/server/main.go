package main

import (
	"fmt"
	"log"

	"github.com/example/sales-commitment-api/src/internal/config"
	"github.com/example/sales-commitment-api/src/internal/handler"
	"github.com/example/sales-commitment-api/src/internal/repository"
	"github.com/example/sales-commitment-api/src/internal/router"
	"github.com/example/sales-commitment-api/src/internal/service"
	"github.com/example/sales-commitment-api/src/pkg/database"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	
	db, err := database.InitDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	
	commitmentRepo := repository.NewSalesCommitmentRepository(db)
	proofRepo := repository.NewFulfillmentProofRepository(db)
	reminderRepo := repository.NewReminderScheduleRepository(db)
	deferralRepo := repository.NewDeferralRequestRepository(db)
	escalationRepo := repository.NewEscalationCaseRepository(db)
	rollupRepo := repository.NewRiskRollupRepository(db)
	
	escalationSvc := service.NewEscalationCaseService(escalationRepo, commitmentRepo)
	rollupSvc := service.NewRiskRollupService(rollupRepo, commitmentRepo)
	reminderSvc := service.NewReminderScheduleService(reminderRepo, commitmentRepo, cfg.Reminder.AdvanceDays)
	commitmentSvc := service.NewSalesCommitmentService(
		commitmentRepo, proofRepo, reminderRepo, escalationRepo, rollupRepo,
		cfg.Reminder.AdvanceDays,
	)
	proofSvc := service.NewFulfillmentProofService(proofRepo, commitmentRepo, rollupRepo)
	deferralSvc := service.NewDeferralRequestService(deferralRepo, commitmentRepo, reminderSvc, escalationSvc)
	dueCalcSvc := service.NewDueCalculationService(
		commitmentRepo, reminderRepo, escalationRepo, rollupRepo,
		proofRepo, deferralRepo, escalationSvc, rollupSvc,
	)
	
	commitmentHandler := handler.NewSalesCommitmentHandler(commitmentSvc)
	proofHandler := handler.NewFulfillmentProofHandler(proofSvc)
	reminderHandler := handler.NewReminderScheduleHandler(reminderSvc)
	deferralHandler := handler.NewDeferralRequestHandler(deferralSvc)
	escalationHandler := handler.NewEscalationCaseHandler(escalationSvc)
	rollupHandler := handler.NewRiskRollupHandler(rollupSvc)
	dueCalcHandler := handler.NewDueCalculationHandler(dueCalcSvc)
	
	r := router.NewRouter(
		commitmentHandler,
		proofHandler,
		reminderHandler,
		deferralHandler,
		escalationHandler,
		rollupHandler,
		dueCalcHandler,
	)
	
	gin.SetMode(cfg.Server.Mode)
	engine := gin.New()
	r.Setup(engine)
	
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := engine.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
