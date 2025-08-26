package controller

import (
	"gin-test/internal/model"
	"gin-test/internal/service"
)

type CommentController struct {
	commentService *service.CommentService
}

func NewCommentController(s *service.CommentService) *CommentController {
	return &CommentController{commentService: s}
}

func (c *CommentController) Create(content string, articleID, userID uint) (*model.Comment, error) {
	return c.commentService.Create(content, articleID, userID)
}

func (c *CommentController) ListByArticle(articleID uint) ([]model.Comment, error) {
	return c.commentService.ListByArticle(articleID)
}

func (c *CommentController) Delete(id uint) error {
	return c.commentService.Delete(id)
}
