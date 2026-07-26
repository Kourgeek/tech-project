package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"catalog-service/internal/model"
	"catalog-service/internal/repository"

	"github.com/google/uuid"
)

type TagService struct {
	repo *repository.TagRepository
}

func NewTagService(repo *repository.TagRepository) *TagService {
	return &TagService{repo: repo}
}

func (s *TagService) Create(ctx context.Context, tag *model.Tag) error {
	if tag.Name == "" {
		return errors.New("tag name is required")
	}
	if tag.Slug == "" {
		tag.Slug = strings.ToLower(strings.ReplaceAll(tag.Name, " ", "-"))
	}

	exists, _ := s.repo.ExistsByName(ctx, tag.Name, nil)
	if exists {
		return errors.New("tag with this name already exists")
	}

	exists, _ = s.repo.ExistsBySlug(ctx, tag.Slug, nil)
	if exists {
		return errors.New("tag with this slug already exists")
	}

	tag.CreatedAt = time.Now()
	return s.repo.Create(ctx, tag)
}

func (s *TagService) GetByID(ctx context.Context, id uuid.UUID) (*model.Tag, error) {
	tag, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tag == nil {
		return nil, fmt.Errorf("tag not found")
	}
	return tag, nil
}

func (s *TagService) GetBySlug(ctx context.Context, slug string) (*model.Tag, error) {
	tag, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if tag == nil {
		return nil, fmt.Errorf("tag not found")
	}
	return tag, nil
}

func (s *TagService) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*model.Tag, error) {
	tag, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tag == nil {
		return nil, fmt.Errorf("tag not found")
	}

	if name, ok := updates["name"]; ok {
		if nameStr, ok := name.(string); ok && nameStr != "" {
			tag.Name = nameStr
			exists, _ := s.repo.ExistsByName(ctx, nameStr, &id)
			if exists {
				return nil, errors.New("tag name already exists")
			}
		}
	}

	if slug, ok := updates["slug"]; ok {
		if slugStr, ok := slug.(string); ok && slugStr != "" {
			tag.Slug = slugStr
			exists, _ := s.repo.ExistsBySlug(ctx, slugStr, &id)
			if exists {
				return nil, errors.New("tag slug already exists")
			}
		}
	}

	if err := s.repo.Update(ctx, tag); err != nil {
		return nil, err
	}

	updated, _ := s.repo.GetByID(ctx, id)
	return updated, nil
}

func (s *TagService) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if tag == nil {
		return fmt.Errorf("tag not found")
	}
	return s.repo.Delete(ctx, id)
}

func (s *TagService) List(ctx context.Context, page, perPage int) ([]model.Tag, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	tags, err := s.repo.List(ctx, perPage, offset)
	if err != nil {
		return nil, 0, err
	}

	var count int64
	_ = s.repo.ListTagsCount(ctx)
	return tags, count, nil
}

func (s *TagService) Search(ctx context.Context, q string, limit int) ([]model.Tag, error) {
	if limit < 1 {
		limit = 20
	}
	return s.repo.Search(ctx, q, limit)
}
