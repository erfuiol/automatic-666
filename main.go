package main

import (
	"ai-qa-system/config"
	"ai-qa-system/controllers"
	"ai-qa-system/middleware"
	"ai-qa-system/models"
	"ai-qa-system/services"
	"ai-qa-system/utils"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("🚀 启动AI问答系统...")

	cfg := config.LoadConfig()
	log.Println("✅ 配置加载完成")

	db, err := utils.InitDatabase(cfg)
	if err != nil {
		log.Fatal("❌ 数据库连接失败: ", err)
	}

	aiClient := services.NewVolcanoAIClient(cfg.VolcanoAccessKey, cfg.VolcanoSecretKey)
	if cfg.VolcanoAccessKey == "" {
		log.Println("⚠️  未配置火山引擎密钥，将使用模拟AI服务")
	} else {
		log.Println("✅ AI服务初始化完成")
	}

	authController := controllers.NewAuthController(db)
	conversationController := controllers.NewConversationController(db, aiClient)

	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	auth := router.Group("/auth")
	{
		auth.POST("/register", authController.Register)
		auth.POST("/login", authController.Login)
	}

	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		conversations := api.Group("/conversations")
		{
			conversations.GET("", conversationController.GetConversations)
			conversations.POST("", conversationController.CreateConversation)
			conversations.GET("/:id/messages", conversationController.GetMessages)
			conversations.POST("/:id/messages", conversationController.SendMessage)
		}

		api.GET("/models", func(c *gin.Context) {
			userID := c.GetUint("user_id")
			var user models.User
			db.DB.First(&user, userID)

			var models []models.AIModel
			db.DB.Where("required_level <= ? AND is_active = true", user.Level).Find(&models)

			c.JSON(200, gin.H{
				"message": "获取模型列表成功",
				"data":    models,
			})
		})

		api.GET("/user", func(c *gin.Context) {
			userID := c.GetUint("user_id")
			var user models.User
			db.DB.First(&user, userID)

			c.JSON(200, gin.H{
				"message": "获取用户信息成功",
				"data": gin.H{
					"id":       user.ID,
					"username": user.Username,
					"email":    user.Email,
					"level":    user.Level,
				},
			})
		})
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "AI问答系统运行正常",
		})
	})

	log.Printf("✅ 服务器启动成功，监听端口 %s", cfg.ServerPort)
	log.Printf("📚 健康检查: http://localhost:%s/health", cfg.ServerPort)
	log.Println("🎯 开始享受你的AI问答系统吧！")

	router.Run(":" + cfg.ServerPort)
}
