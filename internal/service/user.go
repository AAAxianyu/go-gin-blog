package service

import (
	"errors"
	"gin-test/internal/model"
	"gin-test/internal/repo"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo repo.UserRepo
}

func NewUserService(r repo.UserRepo) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) Register(username, password, email string) (*model.User, error) {
	if username == "" || password == "" || email == "" {
		return nil, errors.New("user, register, email cannot be nil")
	}

	if _, err := s.repo.GetByUsername(username); err == nil {
		return nil, errors.New("username already exists")
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := &model.User{
		UserName: username,
		Password: string(hashed),
		Email:    email,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(username, password string) (*model.User, error) {
	user, err := s.repo.GetByUsername(username)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("wrong password")
	}
	return user, nil
}

func (s *UserService) Update(user *model.User) error {
	return s.repo.Update(user)
}
