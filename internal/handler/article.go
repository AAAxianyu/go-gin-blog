package handler

import (
	"gin-test/internal/controller"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

type ArticleHandler struct {
	controller *controller.ArticleController
}

func NewArticleHandler(controller *controller.ArticleController) *ArticleHandler {
	return &ArticleHandler{controller: controller}
}

func (h *ArticleHandler) Create(c *gin.Context) {
	var req struct {
		Title    string `json:"title"`
		Content  string `json:"content"`
		AuthorID uint   `json:"author_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "invalid params"})
		return
	}

	article, err := h.controller.Create(req.Title, req.Content, req.AuthorID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "success", "data": article})
}

func (h *ArticleHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	article, err := h.controller.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "success", "data": article})
}
