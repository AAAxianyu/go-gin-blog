package service

import (
	"errors"
	"gin-test/internal/model"
	"gin-test/internal/repo"
)

type CommentService struct {
	repo repo.CommentRepo
}

func NewCommentService(r repo.CommentRepo) *CommentService {
	return &CommentService{repo: r}
}

// 创建评论
func (s *CommentService) Create(content string, articleID, userID uint) (*model.Comment, error) {
	if content == "" {
		return nil, errors.New("content cannot be empty")
	}

	comment := &model.Comment{
		Content:   content,
		ArticleID: articleID,
		UserID:    userID,
	}

	if err := s.repo.Create(comment); err != nil {
		return nil, err
	}

	return comment, nil
}

// 根据文章ID获取评论列表
func (s *CommentService) ListByArticle(articleID uint) ([]model.Comment, error) {
	return s.repo.ListByArticle(articleID)
}

// 删除评论
func (s *CommentService) Delete(commentID uint) error {
	return s.repo.Delete(commentID)
}
