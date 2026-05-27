package router

import (
	"github.com/example/sales-commitment-api/src/internal/handler"
	"github.com/example/sales-commitment-api/src/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Router struct {
	commitmentHandler *handler.SalesCommitmentHandler
	proofHandler      *handler.FulfillmentProofHandler
	reminderHandler   *handler.ReminderScheduleHandler
	deferralHandler   *handler.DeferralRequestHandler
	escalationHandler *handler.EscalationCaseHandler
	rollupHandler     *handler.RiskRollupHandler
	dueCalcHandler    *handler.DueCalculationHandler
}

func NewRouter(
	commitmentHandler *handler.SalesCommitmentHandler,
	proofHandler *handler.FulfillmentProofHandler,
	reminderHandler *handler.ReminderScheduleHandler,
	deferralHandler *handler.DeferralRequestHandler,
	escalationHandler *handler.EscalationCaseHandler,
	rollupHandler *handler.RiskRollupHandler,
	dueCalcHandler *handler.DueCalculationHandler,
) *Router {
	return &Router{
		commitmentHandler: commitmentHandler,
		proofHandler:      proofHandler,
		reminderHandler:   reminderHandler,
		deferralHandler:   deferralHandler,
		escalationHandler: escalationHandler,
		rollupHandler:     rollupHandler,
		dueCalcHandler:    dueCalcHandler,
	}
}

func (r *Router) Setup(engine *gin.Engine) {
	engine.Use(middleware.Logger())
	engine.Use(middleware.CORS())
	engine.Use(gin.Recovery())
	
	api := engine.Group("/api/v1")
	{
		commitments := api.Group("/commitments")
		{
			commitments.POST("", r.commitmentHandler.CreateCommitment)
			commitments.GET("", r.commitmentHandler.ListCommitments)
			commitments.GET("/overdue", r.commitmentHandler.GetOverdueCommitments)
			commitments.GET("/high-impact-overdue", r.commitmentHandler.GetHighImpactOverdue)
			commitments.GET("/:id", r.commitmentHandler.GetCommitment)
			commitments.GET("/no/:commitmentNo", r.commitmentHandler.GetCommitmentByNo)
			commitments.PUT("/:id", r.commitmentHandler.UpdateCommitment)
			commitments.DELETE("/:id", r.commitmentHandler.DeleteCommitment)
			commitments.POST("/no/:commitmentNo/close", r.commitmentHandler.CloseCommitment)
		}
		
		proofs := api.Group("/proofs")
		{
			proofs.POST("", r.proofHandler.CreateProof)
			proofs.GET("", r.proofHandler.ListProofs)
			proofs.GET("/:id", r.proofHandler.GetProof)
			proofs.GET("/no/:proofNo", r.proofHandler.GetProofByNo)
			proofs.PUT("/:id", r.proofHandler.UpdateProof)
			proofs.DELETE("/:id", r.proofHandler.DeleteProof)
			proofs.GET("/commitment/:commitmentNo", r.proofHandler.GetProofsByCommitmentNo)
		}
		
		reminders := api.Group("/reminders")
		{
			reminders.POST("", r.reminderHandler.CreateReminder)
			reminders.GET("", r.reminderHandler.ListReminders)
			reminders.GET("/:id", r.reminderHandler.GetReminder)
			reminders.GET("/no/:scheduleNo", r.reminderHandler.GetReminderByNo)
			reminders.PUT("/:id", r.reminderHandler.UpdateReminder)
			reminders.DELETE("/:id", r.reminderHandler.DeleteReminder)
			reminders.GET("/commitment/:commitmentNo", r.reminderHandler.GetRemindersByCommitmentNo)
			reminders.POST("/send-pending", r.reminderHandler.SendPendingReminders)
		}
		
		deferrals := api.Group("/deferrals")
		{
			deferrals.POST("", r.deferralHandler.CreateDeferral)
			deferrals.GET("", r.deferralHandler.ListDeferrals)
			deferrals.GET("/:id", r.deferralHandler.GetDeferral)
			deferrals.GET("/no/:requestNo", r.deferralHandler.GetDeferralByNo)
			deferrals.PUT("/:id", r.deferralHandler.UpdateDeferral)
			deferrals.DELETE("/:id", r.deferralHandler.DeleteDeferral)
			deferrals.GET("/commitment/:commitmentNo", r.deferralHandler.GetDeferralsByCommitmentNo)
			deferrals.POST("/no/:requestNo/approve", r.deferralHandler.ApproveDeferral)
			deferrals.POST("/no/:requestNo/reject", r.deferralHandler.RejectDeferral)
		}
		
		escalations := api.Group("/escalations")
		{
			escalations.POST("", r.escalationHandler.CreateEscalation)
			escalations.GET("", r.escalationHandler.ListEscalations)
			escalations.GET("/:id", r.escalationHandler.GetEscalation)
			escalations.GET("/no/:caseNo", r.escalationHandler.GetEscalationByNo)
			escalations.PUT("/:id", r.escalationHandler.UpdateEscalation)
			escalations.DELETE("/:id", r.escalationHandler.DeleteEscalation)
			escalations.GET("/commitment/:commitmentNo", r.escalationHandler.GetEscalationsByCommitmentNo)
			escalations.POST("/no/:caseNo/close", r.escalationHandler.CloseEscalation)
		}
		
		rollups := api.Group("/rollups")
		{
			rollups.POST("", r.rollupHandler.CreateRollup)
			rollups.GET("", r.rollupHandler.ListRollups)
			rollups.GET("/:id", r.rollupHandler.GetRollup)
			rollups.GET("/no/:rollupNo", r.rollupHandler.GetRollupByNo)
			rollups.PUT("/:id", r.rollupHandler.UpdateRollup)
			rollups.DELETE("/:id", r.rollupHandler.DeleteRollup)
			rollups.GET("/customer/:customerAlias", r.rollupHandler.GetRollupByCustomerAlias)
			rollups.POST("/recalculate", r.rollupHandler.RecalculateAllRollups)
		}
		
		dueCalc := api.Group("/due-calculation")
		{
			dueCalc.POST("/check-overdue", r.dueCalcHandler.CheckOverdueCommitments)
			dueCalc.POST("/process-reminders", r.dueCalcHandler.ProcessReminders)
			dueCalc.POST("/seed", r.dueCalcHandler.SeedData)
		}
	}
	
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
