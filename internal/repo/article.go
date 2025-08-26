package repo

import (
	"gin-test/internal/model"
	"gorm.io/gorm"
)

type ArticleRepo interface {
	Create(article *model.Article) error
	GetByID(id uint) (*model.Article, error)
	Update(article *model.Article) error
	Delete(id uint) error
	ListByAuthor(authorID uint) ([]model.Article, error)
}

type articleRepo struct {
	db *gorm.DB
}

func NewArticleRepo(db *gorm.DB) ArticleRepo {
	return &articleRepo{db: db}
}

func (r *articleRepo) Create(article *model.Article) error {
	return r.db.Create(article).Error
}

func (r *articleRepo) GetByID(id uint) (*model.Article, error) {
	var article model.Article
	if err := r.db.Preload("Author").First(&article, id).Error; err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *articleRepo) Update(article *model.Article) error {
	return r.db.Save(article).Error
}

func (r *articleRepo) Delete(id uint) error {
	return r.db.Delete(&model.Article{}, id).Error
}

func (r *articleRepo) ListByAuthor(authorID uint) ([]model.Article, error) {
	var articles []model.Article
	if err := r.db.Where("author_id = ?", authorID).Find(&articles).Error; err != nil {
		return nil, err
	}
	return articles, nil
}
