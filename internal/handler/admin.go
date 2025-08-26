package handler

import (
	"gin-test/internal/controller"
	"github.com/gin-gonic/gin"
	"net/http"
)

type AdminHandler struct {
	controller *controller.AdminController
}

func NewAdminHandler(controller *controller.AdminController) *AdminHandler {
	return &AdminHandler{controller: controller}
}

func (h *AdminHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"msg": "invalid params"})
		return
	}

	admin, err := h.controller.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"msg": "success", "data": admin})
}
