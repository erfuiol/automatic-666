package controllers

import (
	"ai-qa-system/models"
	"ai-qa-system/services"
	"ai-qa-system/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ConversationController struct {
	db        *utils.Database
	aiService *services.VolcanoAIClient
}

func NewConversationController(db *utils.Database, aiService *services.VolcanoAIClient) *ConversationController {
	return &ConversationController{
		db:        db,
		aiService: aiService,
	}
}

type CreateConversationRequest struct {
	Title string `json:"title" binding:"required"`
}

type SendMessageRequest struct {
	Content string `json:"content" binding:"required"`
	Model   string `json:"model" binding:"required"`
}

func (cc *ConversationController) GetConversations(c *gin.Context) {
	userID := c.GetUint("user_id")

	var conversations []models.Conversation
	if result := cc.db.DB.Where("user_id = ?", userID).Order("updated_at DESC").Find(&conversations); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取对话列表失败: " + result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取对话列表成功",
		"data":    conversations,
	})
}

func (cc *ConversationController) CreateConversation(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req CreateConversationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	conversation := models.Conversation{
		UserID: userID,
		Title:  req.Title,
	}

	if result := cc.db.DB.Create(&conversation); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建对话失败: " + result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "创建对话成功",
		"data":    conversation,
	})
}

func (cc *ConversationController) SendMessage(c *gin.Context) {
	userID := c.GetUint("user_id")
	conversationID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	var conversation models.Conversation
	if result := cc.db.DB.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "对话不存在"})
		return
	}

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	var user models.User
	cc.db.DB.First(&user, userID)

	allowedModels := map[string]int{
		"deepseek-chat":    1,
		"deepseek-coder":   2,
		"volcano-advanced": 3,
	}

	if requiredLevel, exists := allowedModels[req.Model]; !exists || user.Level < requiredLevel {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权使用此模型或模型不存在"})
		return
	}

	var messages []models.Message
	cc.db.DB.Where("conversation_id = ?", conversationID).Order("created_at ASC").Find(&messages)

	aiMessages := []services.ChatMessage{}
	for _, msg := range messages {
		aiMessages = append(aiMessages, services.ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}
	aiMessages = append(aiMessages, services.ChatMessage{
		Role:    "user",
		Content: req.Content,
	})

	userMessage := models.Message{
		ConversationID: uint(conversationID),
		Role:           "user",
		Content:        req.Content,
		ModelUsed:      req.Model,
	}
	cc.db.DB.Create(&userMessage)

	var response *services.ChatResponse
	var aiErr error

	if cc.aiService.AccessKey != "" {
		response, aiErr = cc.aiService.ChatCompletion(aiMessages, req.Model, false)
	} else {
		response, aiErr = cc.aiService.MockChatCompletion(aiMessages, req.Model)
	}

	if aiErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI服务调用失败: " + aiErr.Error()})
		return
	}

	if len(response.Choices) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI返回空响应"})
		return
	}

	aiContent := response.Choices[0].Message.Content

	aiMessage := models.Message{
		ConversationID: uint(conversationID),
		Role:           "assistant",
		Content:        aiContent,
		Tokens:         response.Usage.TotalTokens,
		ModelUsed:      req.Model,
	}
	cc.db.DB.Create(&aiMessage)

	cc.db.DB.Model(&conversation).Update("updated_at", conversation.UpdatedAt)

	c.JSON(http.StatusOK, gin.H{
		"message": "消息发送成功",
		"data": gin.H{
			"response": aiContent,
			"usage":    response.Usage,
		},
	})
}

func (cc *ConversationController) GetMessages(c *gin.Context) {
	userID := c.GetUint("user_id")
	conversationID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	var conversation models.Conversation
	if result := cc.db.DB.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "对话不存在"})
		return
	}

	var messages []models.Message
	if result := cc.db.DB.Where("conversation_id = ?", conversationID).Order("created_at ASC").Find(&messages); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取消息失败: " + result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取消息成功",
		"data":    messages,
	})
}
