package controller

import (
	"gin-test/internal/model"
	"gin-test/internal/service"
)

type UserController struct {
	userService service.UserService
}

func NewUserController(s *service.UserService) *UserController {
	return &UserController{userService: *s}
}

func (c *UserController) Register(username, password, email string) (*model.User, error) {
	return c.userService.Register(username, password, email)
}

func (c *UserController) Login(username, password string) (*model.User, error) {
	return c.userService.Login(username, password)
}

func (c *UserController) Update(user *model.User) error {
	return c.userService.Update(user)
}
