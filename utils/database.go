package utils

import (
	"ai-qa-system/config"
	"ai-qa-system/models"
	"fmt"
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type Database struct {
	DB *gorm.DB
}

func InitDatabase(cfg *config.Config) (*Database, error) {
	// 使用纯Go的SQLite数据库
	log.Println("📁 使用SQLite数据库...")
	db, err := gorm.Open(sqlite.Open("ai_qa_system.db"), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("无法连接SQLite数据库: %v", err)
	}

	// 自动创建或更新表结构
	err = db.AutoMigrate(&models.User{}, &models.Conversation{}, &models.Message{})
	if err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %v", err)
	}

	log.Println("✅ 数据库连接成功并完成迁移")

	// 初始化简单的模型配置
	initSimpleModels(db)

	return &Database{DB: db}, nil
}

func initSimpleModels(db *gorm.DB) {
	log.Println("ℹ️  使用内置AI模型配置")
	// 这里可以添加一些初始化逻辑，如果需要的话
}
func initAIModels(db *gorm.DB) {
	// 定义要初始化的模型列表
	aiModels := []models.AIModel{
		{
			Name:          "deepseek-chat",
			Description:   "DeepSeek通用聊天模型",
			RequiredLevel: 1,
			MaxTokens:     4096,
			IsActive:      true,
		},
		{
			Name:          "deepseek-coder",
			Description:   "DeepSeek代码助手",
			RequiredLevel: 2,
			MaxTokens:     4096,
			IsActive:      true,
		},
		{
			Name:          "volcano-advanced",
			Description:   "火山引擎高级模型",
			RequiredLevel: 3,
			MaxTokens:     8192,
			IsActive:      true,
		},
	}

	// 遍历并创建不存在的模型
	for _, model := range aiModels {
		var existingModel models.AIModel
		result := db.Where("name = ?", model.Name).First(&existingModel)
		if result.Error != nil {
			// 如果找不到记录，则创建
			if result := db.Create(&model); result.Error != nil {
				log.Printf("创建AI模型 %s 失败: %v", model.Name, result.Error)
			} else {
				log.Printf("✅ 创建AI模型: %s", model.Name)
			}
		}
	}

	log.Println("✅ AI模型数据初始化完成")
}
