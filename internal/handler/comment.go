package handler

import (
	"gin-test/internal/controller"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CommentHandler struct {
	controller *controller.CommentController
}

func NewCommentHandler(controller *controller.CommentController) *CommentHandler {
	return &CommentHandler{controller: controller}
}

func (h *CommentHandler) Create(c *gin.Context) {
	var req struct {
		Content   string `json:"content"`
		ArticleID uint   `json:"article_id"`
		UserID    uint   `json:"user_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "invalid params"})
		return
	}

	comment, err := h.controller.Create(req.Content, req.ArticleID, req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "success", "data": comment})
}

func (h *CommentHandler) ListByArticle(c *gin.Context) {
	// 路由 /article/posts/:id/comments/list
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	comments, err := h.controller.ListByArticle(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "success", "data": comments})
}
