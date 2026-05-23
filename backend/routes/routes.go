package routes

import (
	"pensionapp/backend/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes wires all pension API routes.
// Controllers are imported from the controllers package once package
// references are updated from tni-app/backend â†’ pensionapp/backend.
func SetupRoutes(router *gin.Engine) {
	api := router.Group("/api")

	// All pension routes require auth + tenant context
	pension := api.Group("/pension")
	pension.Use(middleware.AuthMiddleware(), middleware.TenantMiddleware())

	// â”€â”€ Fund Management â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/funds", controllers.GetFunds)
	// pension.POST("/funds", controllers.CreateFund)
	// pension.GET("/funds/:id", controllers.GetFund)
	// pension.PUT("/funds/:id", controllers.UpdateFund)

	// â”€â”€ Asset Classes & Instruments â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/asset-classes", controllers.GetAssetClasses)
	// pension.GET("/instruments", controllers.GetInstruments)

	// â”€â”€ Contributors â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/contributors", controllers.GetContributors)
	// pension.POST("/contributions/upload", controllers.UploadContributions)

	// â”€â”€ Benefits â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/benefits", controllers.GetBenefitRequests)
	// pension.POST("/benefits", controllers.CreateBenefitRequest)

	// â”€â”€ Compliance (Part XIIâ€“XV) â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/compliance/violations", controllers.GetViolations)
	// pension.GET("/compliance/limits", controllers.GetInvestmentLimits)

	// â”€â”€ Valuation & Portfolio â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/valuation", controllers.GetValuations)
	// pension.GET("/portfolio", controllers.GetPortfolio)

	// â”€â”€ PENCOM Reporting â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.POST("/reports/xml", controllers.GeneratePencomXML)
	// pension.GET("/reports", controllers.GetReports)

	// â”€â”€ Pension Accounting â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/accounting/chart-of-accounts", controllers.GetPensionCOA)
	// pension.GET("/accounting/trial-balance", controllers.GetTrialBalance)

	// â”€â”€ PFA Board Appointments â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/appointments", controllers.GetAppointments)
	// pension.POST("/appointments", controllers.CreateAppointment)

	// â”€â”€ Trade Instructions â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/trades", controllers.GetTrades)
	// pension.POST("/trades", controllers.CreateTrade)

	// â”€â”€ Investment Authorisation â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	// pension.GET("/investment/authorizations", controllers.GetInvestmentAuthorizations)

	// â”€â”€ Member Portal (public-facing) â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	portal := api.Group("/pension/portal")
	portal.Use(middleware.AuthMiddleware())
	// portal.GET("/statement", controllers.GetMemberStatement)
	// portal.GET("/balance", controllers.GetMemberBalance)

	// â”€â”€ Employer Portal â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
	employer := api.Group("/pension/employer")
	employer.Use(middleware.AuthMiddleware(), middleware.TenantMiddleware())
	// employer.GET("/remittances", controllers.GetEmployerRemittances)
	// employer.POST("/remittances", controllers.SubmitRemittance)

	_ = pension
	_ = portal
	_ = employer
}
