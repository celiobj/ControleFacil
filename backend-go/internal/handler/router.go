package handler

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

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

type RouterOptions struct {
	PublicRegistrationEnabled bool
	AdditionalCORSOrigins     []string
	Production                bool
	TrustedProxies            []string
}

func NewRouter(users repository.UserStore, tokens *security.JWTManager, propertyStores ...repository.PropertyStore) *gin.Engine {
	stores := RouteStores{}
	if len(propertyStores) > 0 {
		stores.Properties = propertyStores[0]
	}
	return NewRouterWithStores(users, tokens, stores)
}

func NewRouterWithStores(users repository.UserStore, tokens *security.JWTManager, stores RouteStores, options ...RouterOptions) *gin.Engine {
	router := gin.New()
	var settings RouterOptions
	if len(options) > 0 {
		settings = options[0]
	}
	if err := router.SetTrustedProxies(settings.TrustedProxies); err != nil {
		panic(err)
	}
	router.Use(gin.LoggerWithFormatter(func(params gin.LogFormatterParams) string {
		path, _, _ := strings.Cut(params.Path, "?")
		return fmt.Sprintf("%s | %3d | %13v | %15s | %-7s %s\n",
			params.TimeStamp.Format("2006/01/02 - 15:04:05"), params.StatusCode,
			params.Latency, params.ClientIP, params.Method, path)
	}), gin.Recovery(), securityHeaders(settings.Production), corsMiddleware(settings.AdditionalCORSOrigins), limitRequestBody())
	router.NoRoute(func(c *gin.Context) {
		writeNestError(c, http.StatusNotFound, "Cannot find route", "Not Found")
	})

	auth := NewAuthHandler(users, tokens)
	router.POST("/auth/login", auth.Login)
	publicRegistrationEnabled := settings.PublicRegistrationEnabled
	if publicRegistrationEnabled {
		router.POST("/auth/register", auth.Register)
	} else {
		router.POST("/auth/register", func(c *gin.Context) {
			writeNestError(c, http.StatusForbidden, "Cadastro público desabilitado", "Forbidden")
		})
	}

	userRoutes := authenticatedRoutes(router, "/users", users, tokens)
	userHandler := NewUsersHandler(users)
	userRoutes.GET("/assignees", userHandler.ListAssignees)

	adminUserRoutes := router.Group("/users")
	adminUserRoutes.Use(security.AuthMiddleware(tokens), requireCurrentUserRole(users, "ADMIN"))
	adminUserRoutes.GET("", userHandler.List)
	adminUserRoutes.POST("", auth.Create)
	adminUserRoutes.PATCH("/:id", userHandler.Update)
	adminUserRoutes.PATCH("/:id/password", userHandler.UpdatePassword)
	adminUserRoutes.DELETE("/:id", userHandler.Remove)

	if stores.Properties != nil {
		propertyRoutes := authenticatedRoutes(router, "/properties", users, tokens)
		propertyHandler := NewPropertiesHandler(stores.Properties)
		propertyRoutes.GET("", propertyHandler.List)
		propertyRoutes.POST("", propertyHandler.Create)
		propertyRoutes.GET("/:id", propertyHandler.Find)
		propertyRoutes.PATCH("/:id", propertyHandler.Update)
		propertyRoutes.DELETE("/:id", propertyHandler.Remove)
		propertyRoutes.POST("/import/caixa/text", propertyHandler.ImportCaixaText)
	}
	if stores.Acquisitions != nil {
		acquisitionRoutes := authenticatedRoutes(router, "/acquisitions", users, tokens)
		acquisitionHandler := NewAcquisitionsHandler(stores.Acquisitions)
		acquisitionRoutes.GET("", acquisitionHandler.List)
		acquisitionRoutes.POST("", acquisitionHandler.Create)
		acquisitionRoutes.GET("/:id", acquisitionHandler.Find)
		acquisitionRoutes.PATCH("/:id", acquisitionHandler.Update)
	}
	if stores.Partners != nil {
		partnerRoutes := authenticatedRoutes(router, "/partners", users, tokens)
		partnerHandler := NewPartnersHandler(stores.Partners)
		partnerRoutes.GET("", partnerHandler.List)
		partnerRoutes.POST("", partnerHandler.Create)
		partnerRoutes.PATCH("/:id", partnerHandler.Update)
		partnerRoutes.DELETE("/:id", partnerHandler.Remove)
	}
	if stores.Auctions != nil {
		auctionRoutes := authenticatedRoutes(router, "/auctions", users, tokens)
		auctionHandler := NewAuctionsHandler(stores.Auctions)
		auctionRoutes.GET("", auctionHandler.List)
		auctionRoutes.POST("", auctionHandler.Create)
	}
	if stores.Expenses != nil {
		expenseRoutes := authenticatedRoutes(router, "/expenses", users, tokens)
		expenseHandler := NewExpensesHandler(stores.Expenses)
		expenseRoutes.GET("", expenseHandler.List)
		expenseRoutes.POST("", expenseHandler.Create)
		expenseRoutes.PATCH("/:id/status", expenseHandler.UpdateStatus)
		expenseRoutes.DELETE("/:id", expenseHandler.Remove)
	}
	if stores.Renovations != nil {
		renovationHandler := NewRenovationsHandler(stores.Renovations)
		renovationRoutes := authenticatedRoutes(router, "/renovations", users, tokens)
		renovationRoutes.GET("", renovationHandler.List)
		renovationRoutes.POST("", renovationHandler.Create)
		compatibilityRoutes := authenticatedRoutes(router, "/operations", users, tokens)
		compatibilityRoutes.POST("/renovations", renovationHandler.Create)
	}
	if stores.Sales != nil {
		saleRoutes := authenticatedRoutes(router, "/sales", users, tokens)
		saleHandler := NewSalesHandler(stores.Sales)
		saleRoutes.GET("", saleHandler.List)
		saleRoutes.POST("", saleHandler.Create)
	}
	if stores.Financial != nil {
		financialRoutes := authenticatedRoutes(router, "/properties/:id", users, tokens)
		financialHandler := NewFinancialHandler(stores.Financial)
		financialRoutes.GET("/financial", financialHandler.ForProperty)
	}
	if stores.Scenarios != nil {
		scenarioRoutes := authenticatedRoutes(router, "/properties/:id/scenarios", users, tokens)
		scenarioHandler := NewScenariosHandler(stores.Scenarios)
		scenarioRoutes.GET("", scenarioHandler.ListForProperty)
		scenarioRoutes.POST("", scenarioHandler.Create)

		scenarioMutationRoutes := authenticatedRoutes(router, "/scenarios", users, tokens)
		scenarioMutationRoutes.PATCH("/:id", scenarioHandler.Update)
		scenarioMutationRoutes.DELETE("/:id", scenarioHandler.Remove)
	}
	if stores.Reports != nil {
		dashboardHandler := NewDashboardHandler(stores.Reports)
		dashboardRoutes := authenticatedRoutes(router, "/dashboard", users, tokens)
		dashboardRoutes.GET("", dashboardHandler.Summary)

		reportRoutes := authenticatedRoutes(router, "/reports", users, tokens)
		reportRoutes.GET("/profit", dashboardHandler.Summary)
		reportRoutes.GET("/expenses", dashboardHandler.Expenses)
		reportRoutes.GET("/profit.csv", dashboardHandler.ProfitCSV)
	}
	if stores.Documents != nil {
		documentHandler := NewDocumentsHandler(stores.Documents)
		propertyDocumentRoutes := authenticatedRoutes(router, "/properties/:id/documents", users, tokens)
		propertyDocumentRoutes.GET("", documentHandler.List)
		propertyDocumentRoutes.POST("", documentHandler.Create)

		documentRoutes := authenticatedRoutes(router, "/documents/:id", users, tokens)
		documentRoutes.GET("/download", documentHandler.Download)
		documentRoutes.PATCH("", documentHandler.Update)
		documentRoutes.DELETE("", documentHandler.Delete)
	}
	if stores.Events != nil {
		eventHandler := NewEventsHandler(stores.Events)
		eventRoutes := authenticatedRoutes(router, "/properties/:id/events", users, tokens)
		eventRoutes.GET("", eventHandler.List)
		eventRoutes.POST("", eventHandler.Create)
	}
	if stores.Checklists != nil {
		checklistHandler := NewChecklistsHandler(stores.Checklists)
		checklistRoutes := authenticatedRoutes(router, "/properties/:id/checklist", users, tokens)
		checklistRoutes.GET("", checklistHandler.Ensure)
		checklistRoutes.POST("/items", checklistHandler.AddItem)

		checklistItemRoutes := authenticatedRoutes(router, "/checklist/items", users, tokens)
		checklistItemRoutes.PATCH("/:itemId", checklistHandler.UpdateItem)
	}
	if stores.Regularization != nil {
		regularizationHandler := NewRegularizationHandler(stores.Regularization)
		regularizationRoutes := authenticatedRoutes(router, "/properties/:id/regularization", users, tokens)
		regularizationRoutes.GET("", regularizationHandler.FindForProperty)
		regularizationRoutes.POST("", regularizationHandler.CreateForProperty)
		regularizationRoutes.GET("/tasks", regularizationHandler.FindTasksForProperty)
		regularizationRoutes.POST("/tasks", regularizationHandler.AddTask)

		regularizationMutationRoutes := authenticatedRoutes(router, "/regularization", users, tokens)
		regularizationMutationRoutes.PATCH("/:regularizationId", regularizationHandler.Update)

		regularizationTaskRoutes := authenticatedRoutes(router, "/regularization/tasks", users, tokens)
		regularizationTaskRoutes.PATCH("/:taskId", regularizationHandler.UpdateTask)
	}
	if stores.Possession != nil {
		possessionHandler := NewPossessionHandler(stores.Possession)
		possessionRoutes := authenticatedRoutes(router, "/properties/:id/possession", users, tokens)
		possessionRoutes.GET("", possessionHandler.FindForProperty)
		possessionRoutes.POST("", possessionHandler.CreateForProperty)

		possessionMutationRoutes := authenticatedRoutes(router, "/possession", users, tokens)
		possessionMutationRoutes.PATCH("/:possessionId", possessionHandler.Update)
	}
	return router
}

func authenticatedRoutes(router *gin.Engine, path string, users repository.UserStore, tokens *security.JWTManager) *gin.RouterGroup {
	routes := router.Group(path)
	routes.Use(security.AuthMiddleware(tokens), requireCurrentUserRole(users, ""))
	return routes
}

func corsMiddleware(additionalOrigins []string) gin.HandlerFunc {
	allowed := map[string]bool{"https://controlefacil.bragancasystems.com.br": true}
	for _, origin := range additionalOrigins {
		allowed[origin] = true
	}
	return func(c *gin.Context) {
		c.Writer.Header().Add("Vary", "Origin")
		origin := c.GetHeader("Origin")
		if origin != "" && allowed[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET,POST,PATCH,DELETE,OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type")
		}
		if c.Request.Method == http.MethodOptions {
			if origin != "" && !allowed[origin] {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func securityHeaders(production bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "frame-ancestors 'none'")
		if production {
			c.Header("Strict-Transport-Security", "max-age=31536000")
		}

		c.Next()
	}
}

func limitRequestBody() gin.HandlerFunc {
	const maxJSONBody = 1024 * 1024
	return func(c *gin.Context) {
		if c.Request.Body == nil || c.Request.Method == http.MethodGet ||
			c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		contentType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if c.FullPath() == "/properties/:id/documents" && c.Request.Method == http.MethodPost &&
			contentType == "multipart/form-data" {
			c.Next()
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBody))
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeNestError(c, http.StatusRequestEntityTooLarge, "Request body too large", "Payload Too Large")
			} else {
				writeNestError(c, http.StatusBadRequest, "Request body could not be read", "Bad Request")
			}
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		c.Next()
	}
}
