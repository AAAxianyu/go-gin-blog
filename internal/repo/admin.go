package repo

import (
	"gin-test/internal/model"
	"gorm.io/gorm"
)

type AdminRepo interface {
	Create(admin *model.Admin) error
	GetByUsername(username string) (*model.Admin, error)
	Update(admin *model.Admin) error
	Delete(id uint) error
}

type adminRepo struct {
	db *gorm.DB
}

func NewAdminRepo(db *gorm.DB) AdminRepo {
	return &adminRepo{db: db}
}

func (r *adminRepo) Create(admin *model.Admin) error {
	return r.db.Create(admin).Error
}

func (r *adminRepo) GetByUsername(username string) (*model.Admin, error) {
	var admin model.Admin
	err := r.db.Where("username = ?", username).First(&admin).Error
	return &admin, err
}

func (r *adminRepo) Update(admin *model.Admin) error {
	return r.db.Save(admin).Error
}

func (r *adminRepo) Delete(id uint) error {
	return r.db.Delete(&model.Admin{}, id).Error
}
