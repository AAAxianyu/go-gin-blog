package service

import (
	"errors"
	"gin-test/internal/model"
	"gin-test/internal/repo"
)

type ArticleService struct {
	repo repo.ArticleRepo
}

func NewArticleService(r repo.ArticleRepo) *ArticleService {
	return &ArticleService{repo: r}
}

func (s *ArticleService) Create(title, content string, authorID uint) (*model.Article, error) {
	if title == "" || content == "" {
		return nil, errors.New("title, content cannot be nil")
	}

	article := &model.Article{
		Title:    title,
		Content:  content,
		AuthorID: authorID,
	}

	if err := s.repo.Create(article); err != nil {
		return nil, err
	}

	return article, nil
}

func (s *ArticleService) GetByID(id uint) (*model.Article, error) {
	return s.repo.GetByID(id)
}

func (s *ArticleService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *ArticleService) ListByAuthor(authorID uint) ([]model.Article, error) {
	return s.repo.ListByAuthor(authorID)
}

func (s *ArticleService) Update(article *model.Article) error {
	return s.repo.Update(article)
}
