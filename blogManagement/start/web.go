package start

import (
	"blogManagement/controller"
	"blogManagement/logic"
	"blogManagement/middleware"
	"blogManagement/repository"
	"blogManagement/utils"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func InitContext(db *gorm.DB) {

	cfg := utils.LoadConfig()

	router := gin.Default()

	userRepository := repository.NewUserRepository(db)
	postRepository := repository.NewPostRepository(db)
	commentRepository := repository.NewCommentRepository(db)

	userLogic := logic.NewUserLogic(userRepository)
	postLogic := logic.NewPostLogic(postRepository)
	commentLogic := logic.NewCommentLogic(commentRepository, postRepository)

	userController := controller.NewUserController(userLogic)
	postController := controller.NewPostController(postLogic)
	commentController := controller.NewCommentController(commentLogic)

	// 路由配置
	// 公开路由
	publicRouterGroup := router.Group("/api")
	{
		publicRouterGroup.POST("/user/register", userController.Register)
		publicRouterGroup.POST("/user/login", userController.Login)
	}

	// 需要认证的路由
	protectedRouterGroup := router.Group("/api")
	protectedRouterGroup.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		protectedRouterGroup.POST("/post", postController.CreatePost)
		protectedRouterGroup.GET("/posts/:id", postController.GetPost)
		protectedRouterGroup.GET("/posts", postController.GetPosts)
		protectedRouterGroup.PUT("/post/:id", postController.UpdatePost)
		protectedRouterGroup.DELETE("/posts/:id", postController.DeletePost)
		protectedRouterGroup.POST("/comment", commentController.CreateComment)
		protectedRouterGroup.GET("/post/:id/comments/", commentController.GetPostComments)
	}

	// 启动服务器
	log.Printf("服务已启动，端口： %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
