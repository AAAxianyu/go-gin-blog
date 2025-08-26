package service

import (
	"errors"
	"gin-test/internal/model"
	"gin-test/internal/repo"
	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	repo repo.AdminRepo
}

func NewAdminService(r repo.AdminRepo) *AdminService {
	return &AdminService{repo: r}
}

// 创建管理员
func (s *AdminService) Create(username, password, role string) (*model.Admin, error) {
	if username == "" || password == "" || role == "" {
		return nil, errors.New("username, password, role cannot be empty")
	}

	admin := &model.Admin{
		Username: username,
		Role:     role,
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	admin.Password = string(hashed)

	if err := s.repo.Create(admin); err != nil {
		return nil, err
	}

	return admin, nil
}

// 管理员登录
func (s *AdminService) Login(username, password string) (*model.Admin, error) {
	admin, err := s.repo.GetByUsername(username)
	if err != nil {
		return nil, errors.New("admin not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(password)); err != nil {
		return nil, errors.New("incorrect password")
	}

	return admin, nil
}

// 更新管理员
func (s *AdminService) Update(admin *model.Admin) error {
	return s.repo.Update(admin)
}

// 删除管理员
func (s *AdminService) Delete(id uint) error {
	return s.repo.Delete(id)
}
