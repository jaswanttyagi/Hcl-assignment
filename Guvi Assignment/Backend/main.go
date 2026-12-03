package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"guvi-backend/database" // Replace with the actual path to your database package
	"guvi-backend/handlers"
	"github.com/gin-contrib/cors"
)

func main() {
	if err := godotenv.Load(); err != nil {
		if err := godotenv.Load("Backend/.env"); err != nil {
			log.Printf(".env file not loaded: %v (using environment variables)", err)
		}
	}

	// Connect to MongoDB using the driver's v2 API and fail with a useful error.
	mongoClient, err := database.ConnectMongoDB()
	if err != nil {
		log.Fatalf("MongoDB connection failed: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongoClient.Disconnect(ctx); err != nil {
			log.Printf("MongoDB disconnect failed: %v", err)
		}
	}()

	// redis connection
	if err  := database.ConnectRedis(); err != nil {
		log.Fatalf("Redis connection failed: %v", err)
	}
	log.Println("Connected to Redis successfully")
	go handlers.StartRedisSubscriber()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port if not specified in .env
	}

	router := gin.Default()
	// Allow requests from React frontend running on frontend url
	router.Use(cors.New(cors.Config{
    AllowOrigins: []string{
        "http://localhost:3000",
        "https://hcl-assignment-frontend-5d9w.vercel.app",
        "https://hcl-assignment-frontend-ejxv.vercel.app",
    },
    AllowMethods: []string{
        "GET", "POST", "PUT", "DELETE", "OPTIONS",
    },
    AllowHeaders: []string{
        "Origin",
        "Content-Type",
        "Authorization",
    },
}))
	pollRoutes := router.Group("/api/polls")

	//poll routes
	pollRoutes.GET("", handlers.GetAllPolls)
	pollRoutes.GET("/:id", handlers.GetPollByID)
	router.GET("/ws", handlers.PollWebSocket)

	// Signup and login routes
	authRoutes := router.Group("/api/auth")
	authRoutes.POST("/signup", handlers.Signup)
	authRoutes.POST("/login", handlers.Login)

	// Only logged in users can create polls
	pollRoutes.POST("", handlers.AuthMiddleware(), handlers.CreatePoll)	
	pollRoutes.POST("/:id/vote", handlers.VotePoll)

	//Delete -: but not required 
	pollRoutes.DELETE("/:id", handlers.AuthMiddleware(), handlers.DeletePoll)

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "GUVI Polling API is running",
		})
	})
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
