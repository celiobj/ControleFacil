package handler

import (
	"net/http"

	"controle-facil/backend-go/internal/documents"
	"controle-facil/backend-go/internal/repository"
	"controle-facil/backend-go/internal/security"

	"github.com/gin-gonic/gin"
)

type RouteStores struct {
	Properties     repository.PropertyStore
	Acquisitions   repository.AcquisitionStore
	Partners       repository.PartnerStore
	Auctions       repository.AuctionStore
	Expenses       repository.ExpenseStore
	Renovations    repository.RenovationStore
	Sales          repository.SaleStore
	Financial      repository.FinancialStore
	Scenarios      repository.ScenarioStore
	Reports        repository.ReportStore
	Documents      *documents.Service
	Events         repository.EventStore
	Checklists     repository.ChecklistStore
	Regularization repository.RegularizationStore
	Possession     repository.PossessionStore
}

func NewRouter(users repository.UserStore, tokens *security.JWTManager, propertyStores ...repository.PropertyStore) *gin.Engine {
	stores := RouteStores{}
	if len(propertyStores) > 0 {
		stores.Properties = propertyStores[0]
	}
	return NewRouterWithStores(users, tokens, stores)
}

func NewRouterWithStores(users repository.UserStore, tokens *security.JWTManager, stores RouteStores) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), corsMiddleware())
	router.NoRoute(func(c *gin.Context) {
		writeNestError(c, http.StatusNotFound, "Cannot find route", "Not Found")
	})

	auth := NewAuthHandler(users, tokens)
	router.POST("/auth/login", auth.Login)
	router.POST("/auth/register", auth.Register)

	userRoutes := router.Group("/users")
	userRoutes.Use(security.AuthMiddleware(tokens))
	userHandler := NewUsersHandler(users)
	userRoutes.GET("", userHandler.List)
	userRoutes.PATCH("/:id", userHandler.Update)
	userRoutes.PATCH("/:id/password", userHandler.UpdatePassword)
	userRoutes.DELETE("/:id", userHandler.Remove)

	if stores.Properties != nil {
		propertyRoutes := router.Group("/properties")
		propertyRoutes.Use(security.AuthMiddleware(tokens))
		propertyHandler := NewPropertiesHandler(stores.Properties)
		propertyRoutes.GET("", propertyHandler.List)
		propertyRoutes.POST("", propertyHandler.Create)
		propertyRoutes.GET("/:id", propertyHandler.Find)
		propertyRoutes.PATCH("/:id", propertyHandler.Update)
		propertyRoutes.DELETE("/:id", propertyHandler.Remove)
		propertyRoutes.POST("/import/caixa/text", propertyHandler.ImportCaixaText)
	}
	if stores.Acquisitions != nil {
		acquisitionRoutes := router.Group("/acquisitions")
		acquisitionRoutes.Use(security.AuthMiddleware(tokens))
		acquisitionHandler := NewAcquisitionsHandler(stores.Acquisitions)
		acquisitionRoutes.GET("", acquisitionHandler.List)
		acquisitionRoutes.POST("", acquisitionHandler.Create)
		acquisitionRoutes.GET("/:id", acquisitionHandler.Find)
		acquisitionRoutes.PATCH("/:id", acquisitionHandler.Update)
	}
	if stores.Partners != nil {
		partnerRoutes := router.Group("/partners")
		partnerRoutes.Use(security.AuthMiddleware(tokens))
		partnerHandler := NewPartnersHandler(stores.Partners)
		partnerRoutes.GET("", partnerHandler.List)
		partnerRoutes.POST("", partnerHandler.Create)
		partnerRoutes.PATCH("/:id", partnerHandler.Update)
		partnerRoutes.DELETE("/:id", partnerHandler.Remove)
	}
	if stores.Auctions != nil {
		auctionRoutes := router.Group("/auctions")
		auctionRoutes.Use(security.AuthMiddleware(tokens))
		auctionHandler := NewAuctionsHandler(stores.Auctions)
		auctionRoutes.GET("", auctionHandler.List)
		auctionRoutes.POST("", auctionHandler.Create)
	}
	if stores.Expenses != nil {
		expenseRoutes := router.Group("/expenses")
		expenseRoutes.Use(security.AuthMiddleware(tokens))
		expenseHandler := NewExpensesHandler(stores.Expenses)
		expenseRoutes.GET("", expenseHandler.List)
		expenseRoutes.POST("", expenseHandler.Create)
		expenseRoutes.PATCH("/:id/status", expenseHandler.UpdateStatus)
		expenseRoutes.DELETE("/:id", expenseHandler.Remove)
	}
	if stores.Renovations != nil {
		renovationHandler := NewRenovationsHandler(stores.Renovations)
		renovationRoutes := router.Group("/renovations")
		renovationRoutes.Use(security.AuthMiddleware(tokens))
		renovationRoutes.GET("", renovationHandler.List)
		renovationRoutes.POST("", renovationHandler.Create)
		compatibilityRoutes := router.Group("/operations")
		compatibilityRoutes.Use(security.AuthMiddleware(tokens))
		compatibilityRoutes.POST("/renovations", renovationHandler.Create)
	}
	if stores.Sales != nil {
		saleRoutes := router.Group("/sales")
		saleRoutes.Use(security.AuthMiddleware(tokens))
		saleHandler := NewSalesHandler(stores.Sales)
		saleRoutes.GET("", saleHandler.List)
		saleRoutes.POST("", saleHandler.Create)
	}
	if stores.Financial != nil {
		financialRoutes := router.Group("/properties/:id")
		financialRoutes.Use(security.AuthMiddleware(tokens))
		financialHandler := NewFinancialHandler(stores.Financial)
		financialRoutes.GET("/financial", financialHandler.ForProperty)
	}
	if stores.Scenarios != nil {
		scenarioRoutes := router.Group("/properties/:id/scenarios")
		scenarioRoutes.Use(security.AuthMiddleware(tokens))
		scenarioHandler := NewScenariosHandler(stores.Scenarios)
		scenarioRoutes.GET("", scenarioHandler.ListForProperty)
		scenarioRoutes.POST("", scenarioHandler.Create)

		scenarioMutationRoutes := router.Group("/scenarios")
		scenarioMutationRoutes.Use(security.AuthMiddleware(tokens))
		scenarioMutationRoutes.PATCH("/:id", scenarioHandler.Update)
		scenarioMutationRoutes.DELETE("/:id", scenarioHandler.Remove)
	}
	if stores.Reports != nil {
		dashboardHandler := NewDashboardHandler(stores.Reports)
		dashboardRoutes := router.Group("/dashboard")
		dashboardRoutes.Use(security.AuthMiddleware(tokens))
		dashboardRoutes.GET("", dashboardHandler.Summary)

		reportRoutes := router.Group("/reports")
		reportRoutes.Use(security.AuthMiddleware(tokens))
		reportRoutes.GET("/profit", dashboardHandler.Summary)
		reportRoutes.GET("/expenses", dashboardHandler.Expenses)
		reportRoutes.GET("/profit.csv", dashboardHandler.ProfitCSV)
	}
	if stores.Documents != nil {
		documentHandler := NewDocumentsHandler(stores.Documents)
		propertyDocumentRoutes := router.Group("/properties/:id/documents")
		propertyDocumentRoutes.Use(security.AuthMiddleware(tokens))
		propertyDocumentRoutes.GET("", documentHandler.List)
		propertyDocumentRoutes.POST("", documentHandler.Create)

		documentRoutes := router.Group("/documents/:id")
		documentRoutes.Use(security.AuthMiddleware(tokens))
		documentRoutes.GET("/download", documentHandler.Download)
		documentRoutes.PATCH("", documentHandler.Update)
		documentRoutes.DELETE("", documentHandler.Delete)
	}
	if stores.Events != nil {
		eventHandler := NewEventsHandler(stores.Events)
		eventRoutes := router.Group("/properties/:id/events")
		eventRoutes.Use(security.AuthMiddleware(tokens))
		eventRoutes.GET("", eventHandler.List)
		eventRoutes.POST("", eventHandler.Create)
	}
	if stores.Checklists != nil {
		checklistHandler := NewChecklistsHandler(stores.Checklists)
		checklistRoutes := router.Group("/properties/:id/checklist")
		checklistRoutes.Use(security.AuthMiddleware(tokens))
		checklistRoutes.GET("", checklistHandler.Ensure)
		checklistRoutes.POST("/items", checklistHandler.AddItem)

		checklistItemRoutes := router.Group("/checklist/items")
		checklistItemRoutes.Use(security.AuthMiddleware(tokens))
		checklistItemRoutes.PATCH("/:itemId", checklistHandler.UpdateItem)
	}
	if stores.Regularization != nil {
		regularizationHandler := NewRegularizationHandler(stores.Regularization)
		regularizationRoutes := router.Group("/properties/:id/regularization")
		regularizationRoutes.Use(security.AuthMiddleware(tokens))
		regularizationRoutes.GET("", regularizationHandler.FindForProperty)
		regularizationRoutes.POST("", regularizationHandler.CreateForProperty)
		regularizationRoutes.GET("/tasks", regularizationHandler.FindTasksForProperty)
		regularizationRoutes.POST("/tasks", regularizationHandler.AddTask)

		regularizationMutationRoutes := router.Group("/regularization")
		regularizationMutationRoutes.Use(security.AuthMiddleware(tokens))
		regularizationMutationRoutes.PATCH("/:regularizationId", regularizationHandler.Update)

		regularizationTaskRoutes := router.Group("/regularization/tasks")
		regularizationTaskRoutes.Use(security.AuthMiddleware(tokens))
		regularizationTaskRoutes.PATCH("/:taskId", regularizationHandler.UpdateTask)
	}
	if stores.Possession != nil {
		possessionHandler := NewPossessionHandler(stores.Possession)
		possessionRoutes := router.Group("/properties/:id/possession")
		possessionRoutes.Use(security.AuthMiddleware(tokens))
		possessionRoutes.GET("", possessionHandler.FindForProperty)
		possessionRoutes.POST("", possessionHandler.CreateForProperty)

		possessionMutationRoutes := router.Group("/possession")
		possessionMutationRoutes.Use(security.AuthMiddleware(tokens))
		possessionMutationRoutes.PATCH("/:possessionId", possessionHandler.Update)
	}
	return router
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PATCH,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
