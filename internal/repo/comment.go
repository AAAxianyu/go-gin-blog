package repo

import (
	"gin-test/internal/model"
	"gorm.io/gorm"
)

type CommentRepo interface {
	Create(comment *model.Comment) error
	ListByArticle(articleID uint) ([]model.Comment, error)
	Delete(commentID uint) error
}

type commentRepo struct {
	db *gorm.DB
}

func NewCommentRepo(db *gorm.DB) CommentRepo {
	return &commentRepo{db: db}
}

func (c *commentRepo) Create(comment *model.Comment) error {
	return c.db.Create(comment).Error
}

func (c *commentRepo) ListByArticle(articleID uint) ([]model.Comment, error) {
	var comments []model.Comment
	err := c.db.Where("article_id = ?", articleID).Find(&comments).Error
	return comments, err
}

func (c *commentRepo) Delete(commentID uint) error {
	// 指定主键删除
	return c.db.Delete(&model.Comment{}, "id = ?", commentID).Error
}
