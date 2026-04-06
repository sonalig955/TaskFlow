package main

import (
	"fmt"
	"log"
	"os"

	"taskflow/config"
	handlers "taskflow/handler"
	"taskflow/middleware"
	"taskflow/repository"
	"taskflow/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. load .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// 2. connect database
	db := config.ConnectDB()

	// 3. initialize task layers
	repo    := repository.NewTaskRepository(db)
	svc     := service.NewTaskService(repo)
	handler := handlers.NewTaskHandler(svc)

	// 4. initialize user layers
	userRepo    := repository.NewUserRepository(db)
	userSvc     := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userSvc)

	// 5. setup gin router
	r := gin.Default()

	// 6. global middleware
	r.Use(middleware.Logger())

	// 7. auth routes — no JWT needed
	auth := r.Group("/auth")
	{
		auth.POST("/register", userHandler.Register)
		auth.POST("/login",    userHandler.Login)
	}

	// 8. task routes — protected by JWT
	tasks := r.Group("/tasks")
	tasks.Use(middleware.JWTAuth())
{
    // admin only
    tasks.POST("/",      middleware.RequireAdmin(), handler.CreateTask)
    tasks.DELETE("/:id", middleware.RequireAdmin(), handler.DeleteTask)

    // admin and user — same endpoint different behavior
    tasks.GET("/",       handler.GetAll)      //  one endpoint handles both
    tasks.PUT("/:id",    handler.UpdateTask)
    tasks.GET("/:id",    handler.GetTaskByID)
}

users := r.Group("/users")
users.Use(middleware.JWTAuth())
{
    users.GET("/", middleware.RequireAdmin(), userHandler.GetAllUsers)
}

	// 9. start server
	port := os.Getenv("PORT")
	fmt.Println("Server running on http://localhost:" + port)
	r.Run(":" + port)
}