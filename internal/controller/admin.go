package controller

import (
	"gin-test/internal/model"
	"gin-test/internal/service"
)

type AdminController struct {
	adminService *service.AdminService
}

func NewAdminController(s *service.AdminService) *AdminController {
	return &AdminController{adminService: s}
}

func (c *AdminController) Create(username, password, role string) (*model.Admin, error) {
	return c.adminService.Create(username, password, role)
}

func (c *AdminController) Login(username, password string) (*model.Admin, error) {
	return c.adminService.Login(username, password)
}

func (c *AdminController) Update(admin *model.Admin) error {
	return c.adminService.Update(admin)
}

func (c *AdminController) Delete(id uint) error {
	return c.adminService.Delete(id)
}
