package repo

import (
	"gin-test/internal/model"
	"gorm.io/gorm"
)

type UserRepo interface {
	Create(user *model.User) error
	GetByID(id uint) (*model.User, error)
	GetByUsername(username string) (*model.User, error)
	Update(user *model.User) error
	Delete(id uint) error
}

type userRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) UserRepo {
	return &userRepo{db: db}
}

func (ur *userRepo) Create(user *model.User) error {
	return ur.db.Create(user).Error
}

func (ur *userRepo) GetByID(id uint) (*model.User, error) {
	var user model.User
	if err := ur.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (ur *userRepo) GetByUsername(username string) (*model.User, error) {
	var user model.User
	if err := ur.db.Where("user_name = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (ur *userRepo) Update(user *model.User) error {
	return ur.db.Save(user).Error
}

func (ur *userRepo) Delete(id uint) error {
	return ur.db.Delete(&model.User{}, id).Error
}
