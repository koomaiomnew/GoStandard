package studentRepository

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	CreateStudent(ctx context.Context, data CreateStudent) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateStudent(ctx context.Context, data CreateStudent) error {
	return r.db.WithContext(ctx).Create(data).Error
}
