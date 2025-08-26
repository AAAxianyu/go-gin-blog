package controller

import (
	"gin-test/internal/model"
	"gin-test/internal/service"
)

type ArticleController struct {
	articleService *service.ArticleService
}

func NewArticleController(s *service.ArticleService) *ArticleController {
	return &ArticleController{articleService: s}
}

func (c *ArticleController) Create(title, content string, authorID uint) (*model.Article, error) {
	return c.articleService.Create(title, content, authorID)
}

func (c *ArticleController) GetByID(id uint) (*model.Article, error) {
	return c.articleService.GetByID(id)
}

func (c *ArticleController) ListByAuthor(authorID uint) ([]model.Article, error) {
	return c.articleService.ListByAuthor(authorID)
}

func (c *ArticleController) Update(article *model.Article) error {
	return c.articleService.Update(article)
}

func (c *ArticleController) Delete(id uint) error {
	return c.articleService.Delete(id)
}
