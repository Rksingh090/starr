package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"github.com/sttar/backend/config"
	"github.com/sttar/backend/internal/auth"
	"github.com/sttar/backend/internal/certificate"
	"github.com/sttar/backend/internal/coupon"
	"github.com/sttar/backend/internal/notification"
	"github.com/sttar/backend/internal/payment"
	"github.com/sttar/backend/internal/recording"
	"github.com/sttar/backend/internal/storage"
	"github.com/sttar/backend/internal/training"
	"github.com/sttar/backend/internal/user"
	"github.com/sttar/backend/pkg/db"
	"github.com/sttar/backend/pkg/logging"
)

func main() {
	// 1. Load Configurations
	cfg := config.Load()
	cfg.Validate()

	// 2. Initialize Logging
	logging.Init(cfg.Env)
	slog.Info("STTAR API Backend starting up...")

	// 3. Initialize Database
	database, err := db.Init(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)
	if err != nil {
		slog.Error("Database connection critical error", "error", err)
		log.Fatalf("Could not initialize DB: %v", err)
	}
	defer database.Close()

	// 4. Run Schema Migrations
	err = db.RunMigrations("db/migrations")
	if err != nil {
		slog.Error("Database migration critical error", "error", err)
		log.Fatalf("Could not complete DB migrations: %v", err)
	}

	// 5. Seed Default Users & Roles
	seedInitialData(database)

	// 6. Setup Router
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(LoggerMiddleware())
	r.Use(CORSMiddleware(cfg.FrontendURL))

	// Instantiate services & handlers
	notificationCfg := notification.Config{
		SMSProvider:       cfg.SMSProvider,
		TwilioAccountSID:  cfg.TwilioAccountSID,
		TwilioAuthToken:   cfg.TwilioAuthToken,
		TwilioPhoneNumber: cfg.TwilioPhoneNumber,
		EmailProvider:     cfg.EmailProvider,
		SMTPHost:          cfg.SMTPHost,
		SMTPPort:          cfg.SMTPPort,
		SMTPUser:          cfg.SMTPUser,
		SMTPPassword:      cfg.SMTPPassword,
		SMTPFrom:          cfg.SMTPFrom,
		SendGridAPIKey:    cfg.SendGridAPIKey,
	}
	notificationService := notification.NewService(database, notificationCfg)
	notificationHandler := notification.NewHandler(notificationService)

	authService := auth.NewService(database, cfg.JWTSecret, cfg.JWTRefreshSecret, cfg.JWTExpiryMinutes, cfg.JWTRefreshExpiryDays, cfg.SMSProvider, notificationService)
	authHandler := auth.NewHandler(authService)

	userService := user.NewService(database)
	userHandler := user.NewHandler(userService)

	trainingService := training.NewService(database, notificationService)
	trainingHandler := training.NewHandler(trainingService)

	paymentService := payment.NewService(database, cfg.RazorpayKeyID, cfg.RazorpayKeySecret, notificationService)
	paymentHandler := payment.NewHandler(paymentService)

	storageClient := storage.NewClient(cfg.StorageServerInternalURL, cfg.StorageServerPublicURL, cfg.StorageJWTSecret)

	certificateService := certificate.NewService(database, storageClient, notificationService)
	certificateHandler := certificate.NewHandler(certificateService)

	recordingService := recording.NewService(database, storageClient)
	recordingHandler := recording.NewHandler(recordingService)

	couponService := coupon.NewService(database, notificationService)
	couponHandler := coupon.NewHandler(couponService)

	// API Routing Group
	api := r.Group("/api/v1")
	{
		// Health Check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "STTAR Backend API"})
		})

		// Public Auth Endpoints
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/otp/send", authHandler.SendOTP)
			authGroup.POST("/otp/verify", authHandler.VerifyOTP)
			authGroup.POST("/refresh", authHandler.Refresh)
		}

		// Protected User Endpoints
		userGroup := api.Group("/users")
		userGroup.Use(auth.RequireAuth(cfg.JWTSecret))
		{
			userGroup.GET("/me", userHandler.GetProfile)
			userGroup.PUT("/me", userHandler.UpdateProfile)
		}

		// Protected Training Endpoints
		trainingGroup := api.Group("")
		trainingGroup.Use(auth.RequireAuth(cfg.JWTSecret))
		{
			trainingGroup.GET("/trainings", trainingHandler.ListTrainings)
			trainingGroup.GET("/trainings/:id", trainingHandler.GetTraining)
			trainingGroup.POST("/trainings/:id/enroll", trainingHandler.Enroll)
			trainingGroup.GET("/enrollments/me", trainingHandler.GetMyEnrollments)

			// Admin/Trainer only training actions
			adminTrainerGroup := trainingGroup.Group("")
			adminTrainerGroup.Use(auth.RequireRole("admin", "trainer"))
			{
				adminTrainerGroup.POST("/trainings", trainingHandler.CreateTraining)
				adminTrainerGroup.POST("/trainings/:id/sessions", trainingHandler.CreateSession)
				adminTrainerGroup.POST("/sessions/:id/attendance", trainingHandler.MarkAttendance)
			}
		}

		// Protected Payment Endpoints
		paymentGroup := api.Group("/payments")
		paymentGroup.Use(auth.RequireAuth(cfg.JWTSecret))
		{
			paymentGroup.POST("/create-order", paymentHandler.CreateOrder)
			paymentGroup.POST("/verify", paymentHandler.VerifyPayment)
		}

		// Public Certificate Verification
		api.GET("/certificates/verify/:code", certificateHandler.VerifyCertificate)

		// Protected Certificate & Feedback & Quiz Endpoints
		certGroup := api.Group("")
		certGroup.Use(auth.RequireAuth(cfg.JWTSecret))
		{
			certGroup.POST("/feedback/submit", certificateHandler.SubmitFeedbackResponse)
			certGroup.GET("/trainings/:id/feedback", certificateHandler.GetFeedbackForm)

			certGroup.GET("/trainings/:id/assessment", certificateHandler.GetAssessment)
			certGroup.POST("/assessments/submit", certificateHandler.SubmitAssessment)

			certGroup.GET("/certificates", certificateHandler.GetMyCertificates)
			certGroup.GET("/certificates/:id", certificateHandler.GetCertificateByID)

			certGroup.POST("/enrollments/:id/check-certificate", certificateHandler.ManualTriggerCertificateCheck)

			// Admin/Trainer only feedback/assessment builders
			adminTrainerCertGroup := certGroup.Group("")
			adminTrainerCertGroup.Use(auth.RequireRole("admin", "trainer"))
			{
				adminTrainerCertGroup.POST("/feedback", certificateHandler.CreateFeedbackForm)
				adminTrainerCertGroup.POST("/assessments", certificateHandler.CreateAssessment)
			}
		}

		// Protected Recording & Resource Endpoints
		recGroup := api.Group("")
		recGroup.Use(auth.RequireAuth(cfg.JWTSecret))
		{
			recGroup.GET("/trainings/:id/recordings", recordingHandler.ListRecordings)
			recGroup.GET("/recordings/:id/stream", recordingHandler.GetStreamURL)
			recGroup.POST("/recordings/:id/log", recordingHandler.LogPlayback)
			recGroup.GET("/recordings/:id/playback", recordingHandler.GetPlaybackLog)

			recGroup.GET("/trainings/:id/resources", recordingHandler.ListResources)
			recGroup.GET("/resources/:id/download", recordingHandler.GetResourceDownloadURL)

			// Admin/Trainer only uploads
			adminTrainerRecGroup := recGroup.Group("")
			adminTrainerRecGroup.Use(auth.RequireRole("admin", "trainer"))
			{
				adminTrainerRecGroup.POST("/recordings", recordingHandler.CreateRecording)
				adminTrainerRecGroup.POST("/resources", recordingHandler.CreateResource)
			}
		}

		// Protected Coupon Endpoints
		couponGroup := api.Group("")
		couponGroup.Use(auth.RequireAuth(cfg.JWTSecret))
		{
			couponGroup.POST("/coupons/validate", couponHandler.ValidateCoupon)
			couponGroup.POST("/enrollments/:id/coupon", couponHandler.ApplyCoupon)

			// Admin only coupon CRUD actions
			adminCouponGroup := couponGroup.Group("")
			adminCouponGroup.Use(auth.RequireRole("admin"))
			{
				adminCouponGroup.POST("/coupons", couponHandler.CreateCoupon)
				adminCouponGroup.GET("/coupons", couponHandler.ListCoupons)
				adminCouponGroup.GET("/coupons/:id", couponHandler.GetCoupon)
				adminCouponGroup.PUT("/coupons/:id", couponHandler.UpdateCoupon)
				adminCouponGroup.DELETE("/coupons/:id", couponHandler.DeleteCoupon)
			}
		}

		// Protected Notification Endpoints
		notificationGroup := api.Group("/notifications")
		notificationGroup.Use(auth.RequireAuth(cfg.JWTSecret))
		{
			notificationGroup.GET("/me", notificationHandler.GetMyNotifications)
			notificationGroup.PATCH("/me/read", notificationHandler.MarkAsRead)
		}
	}

	// 7. Start HTTP Server
	slog.Info("HTTP Server is listening", "port", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		slog.Error("HTTP Server execution failed", "error", err)
		log.Fatalf("Failed to run HTTP server: %v", err)
	}
}

// LoggerMiddleware outputs request telemetry using slog.
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		slog.Info("Request telemetry",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"ip", c.ClientIP(),
		)
	}
}

// CORSMiddleware manages Cross-Origin Resource Sharing.
func CORSMiddleware(frontendURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", frontendURL)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// Seed admin, trainer, participant users & roles if missing.
func seedInitialData(database *sqlx.DB) {
	slog.Info("Checking for database initial seed data...")

	var rolesCount int
	_ = database.Get(&rolesCount, "SELECT count(*) FROM roles")
	if rolesCount == 0 {
		_, _ = database.Exec("INSERT INTO roles (name) VALUES ('admin'), ('trainer'), ('participant')")
	}

	var adminCount int
	err := database.Get(&adminCount, "SELECT count(*) FROM users u JOIN user_roles ur ON ur.user_id = u.id JOIN roles r ON r.id = ur.role_id WHERE r.name = 'admin'")
	if err == nil && adminCount == 0 {
		slog.Info("Seeding default Administrator account...")
		
		adminID := uuid.New()
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		
		tx, err := database.BeginTxx(context.Background(), nil)
		if err == nil {
			_, err = tx.Exec("INSERT INTO users (id, name, email, password_hash, is_active) VALUES ($1, $2, $3, $4, TRUE)",
				adminID, "STTAR Admin", "admin@sttar.in", string(hashedPassword))
			
			if err == nil {
				var adminRoleID uuid.UUID
				_ = tx.Get(&adminRoleID, "SELECT id FROM roles WHERE name = 'admin'")
				_, _ = tx.Exec("INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)", adminID, adminRoleID)
			}
			
			_ = tx.Commit()
			slog.Info("Seeded Admin: admin@sttar.in | Password: password123")
		}
	}

	var trainerCount int
	err = database.Get(&trainerCount, "SELECT count(*) FROM users u JOIN user_roles ur ON ur.user_id = u.id JOIN roles r ON r.id = ur.role_id WHERE r.name = 'trainer'")
	if err == nil && trainerCount == 0 {
		slog.Info("Seeding default Trainer account...")

		trainerID := uuid.New()
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

		tx, err := database.BeginTxx(context.Background(), nil)
		if err == nil {
			_, err = tx.Exec("INSERT INTO users (id, name, email, password_hash, is_active) VALUES ($1, $2, $3, $4, TRUE)",
				trainerID, "STTAR Trainer", "trainer@sttar.in", string(hashedPassword))

			if err == nil {
				var trainerRoleID uuid.UUID
				_ = tx.Get(&trainerRoleID, "SELECT id FROM roles WHERE name = 'trainer'")
				_, _ = tx.Exec("INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)", trainerID, trainerRoleID)
			}

			_ = tx.Commit()
			slog.Info("Seeded Trainer: trainer@sttar.in | Password: password123")
		}
	}
}
