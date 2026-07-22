package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/hamasah-international/hamasah-exam/backend/internal/identity"
)

type Dependencies struct {
	Environment   string
	FrontendURL   string
	PostgresReady bool
	RedisReady    bool
	Auth          *AuthHandler
	QuestionBank  *QuestionBankHandler
	Exams         *ExamHandler
	Engine        *ExamEngineHandler
	Participants  *ParticipantHandler
	Teachers      *TeacherHandler
	Media         gin.HandlerFunc
	UploadDir     string
}

func NewRouter(deps Dependencies) *gin.Engine {
	if deps.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery(), requestLogger())
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{deps.FrontendURL}, AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"}, AllowCredentials: true,
		MaxAge: 12 * time.Hour,
	}))
	v1 := router.Group("/api/v1")
	if deps.UploadDir != "" {
		router.Static("/media", deps.UploadDir)
	}
	v1.GET("/health", func(c *gin.Context) {
		status := http.StatusOK
		dependencies := map[string]string{"postgres": state(deps.PostgresReady), "redis": state(deps.RedisReady)}
		if deps.Environment == "production" && !deps.PostgresReady {
			status = http.StatusServiceUnavailable
		}
		c.JSON(status, gin.H{"status": "ok", "service": "hamasah-exam-api", "environment": deps.Environment, "dependencies": dependencies})
	})
	if deps.Engine != nil {
		v1.GET("/public/exams", deps.Engine.PublicCatalog)
		v1.GET("/certificates/verify/:certificateNo", deps.Engine.PublicCertificate)
		v1.POST("/payments/midtrans/notification", deps.Engine.MidtransNotification)
	}
	if deps.Auth != nil {
		auth := v1.Group("/auth")
		auth.POST("/register", deps.Auth.Register)
		auth.POST("/verify-email", deps.Auth.VerifyEmail)
		auth.POST("/resend-verification", deps.Auth.ResendVerification)
		auth.POST("/forgot-password", deps.Auth.ForgotPassword)
		auth.POST("/reset-password", deps.Auth.ResetPassword)
		auth.POST("/login", deps.Auth.Login)
		auth.POST("/refresh", deps.Auth.Refresh)
		auth.POST("/logout", deps.Auth.Logout)
		auth.GET("/me", deps.Auth.RequireAuth(), deps.Auth.Me)
		auth.PATCH("/me", deps.Auth.RequireAuth(), deps.Auth.UpdateMe)
		auth.POST("/change-password", deps.Auth.RequireAuth(), deps.Auth.ChangePassword)
		admin := v1.Group("/admin", deps.Auth.RequireAuth(), deps.Auth.RequireRoles(identity.RoleSuperAdmin, identity.RoleAdmin, identity.RoleProctor, identity.RoleTeacher))
		admin.GET("/access-check", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"allowed": true}) })
		if deps.Participants != nil {
			admin.GET("/stats", deps.Participants.Stats)
			admin.GET("/monitoring/running-attempts", deps.Participants.RunningAttempts)
			admin.GET("/reports/exam-attempts", deps.Participants.ExamReports)
			if deps.Engine != nil {
				admin.GET("/reports/violations", deps.Engine.ViolationReports)
				admin.GET("/certificates", deps.Engine.AdminCertificates)
			}
			admin.GET("/settings", deps.Participants.Settings)
			admin.GET("/participants", deps.Participants.List)
			admin.GET("/participants/:id", deps.Participants.Get)
			admin.PATCH("/participants/:id/status", deps.Participants.UpdateStatus)
		}
		if deps.Teachers != nil {
			teacherAdmin := admin.Group("/teachers", deps.Auth.RequireRoles(identity.RoleSuperAdmin, identity.RoleAdmin))
			teacherAdmin.GET("", deps.Teachers.List)
			teacherAdmin.POST("", deps.Teachers.Create)
			teacherAdmin.PATCH("/:id/status", deps.Teachers.UpdateStatus)
		}
		if deps.QuestionBank != nil {
			bank := v1.Group("/question-bank", deps.Auth.RequireAuth(), deps.Auth.RequireRoles(identity.RoleSuperAdmin, identity.RoleAdmin, identity.RoleTeacher))
			bank.GET("/categories", deps.QuestionBank.ListCategories)
			bank.POST("/categories", deps.QuestionBank.CreateCategory)
			bank.PUT("/categories/:id", deps.QuestionBank.UpdateCategory)
			bank.GET("/questions", deps.QuestionBank.ListQuestions)
			bank.POST("/questions", deps.QuestionBank.CreateQuestion)
			bank.GET("/questions/:id", deps.QuestionBank.GetQuestion)
			bank.PUT("/questions/:id", deps.QuestionBank.UpdateQuestion)
			bank.DELETE("/questions/:id", deps.QuestionBank.ArchiveQuestion)
			bank.POST("/questions/:id/unarchive", deps.QuestionBank.UnarchiveQuestion)
			bank.POST("/questions/:id/duplicate", deps.QuestionBank.DuplicateQuestion)
			bank.GET("/audit-logs", deps.QuestionBank.ListAuditLogs)
			bank.POST("/imports/preview", deps.QuestionBank.ImportPreview)
			bank.POST("/imports/commit", deps.QuestionBank.ImportCommit)
		}
		if deps.Exams != nil {
			exams := v1.Group("/exams", deps.Auth.RequireAuth(), deps.Auth.RequireRoles(identity.RoleSuperAdmin, identity.RoleAdmin, identity.RoleTeacher))
			exams.GET("", deps.Exams.List)
			exams.POST("", deps.Exams.Create)
			exams.GET("/:id", deps.Exams.Get)
			exams.GET("/:id/preview", deps.Exams.Preview)
			exams.PUT("/:id", deps.Exams.Update)
			exams.DELETE("/:id", deps.Exams.Delete)
			exams.POST("/:id/duplicate", deps.Exams.Duplicate)
			exams.PATCH("/:id/status", deps.Exams.SetStatus)
		}
		if deps.Engine != nil {
			portal := v1.Group("/portal", deps.Auth.RequireAuth(), deps.Auth.RequireRoles(identity.RoleParticipant))
			portal.GET("/exams", deps.Engine.Catalog)
			portal.GET("/history", deps.Engine.History)
			portal.POST("/exams/:id/enroll", deps.Engine.Enroll)
			portal.GET("/payments/:orderID/status", deps.Engine.PaymentStatus)
			portal.GET("/certificates", deps.Engine.Certificates)
			portal.GET("/certificates/:id/pdf", deps.Engine.DownloadCertificatePDF)
			portal.POST("/exams/:id/start", deps.Engine.Start)
			portal.GET("/attempts/:id", deps.Engine.GetAttempt)
			portal.PATCH("/attempts/:id/answers", deps.Engine.SaveAnswers)
			portal.POST("/attempts/:id/violations", deps.Engine.LogViolation)
			portal.POST("/attempts/:id/submit", deps.Engine.Submit)
		}
		if deps.Media != nil {
			media := v1.Group("/media", deps.Auth.RequireAuth(), deps.Auth.RequireRoles(identity.RoleSuperAdmin, identity.RoleAdmin, identity.RoleTeacher))
			media.POST("/upload", deps.Media)
		}
	}
	return router
}

func state(ready bool) string {
	if ready {
		return "ready"
	}
	return "disabled"
}

func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		slog.Info("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(started).Milliseconds(),
			"client_ip", c.ClientIP(),
		)
	}
}
