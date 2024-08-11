package user

import (
	"context"

	"github.com/kaantecik/grpc-lab/internal/entity"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

type (
	Repository struct {
		db *gorm.DB
	}
)

func NewRepository(db *gorm.DB) (*Repository, error) {
	//err := db.AutoMigrate(&entity.User{})
	//if err != nil {
	//	return nil, errors.Wrap(err, "while running auto migration for entity.User")
	//}

	return &Repository{
		db: db,
	}, nil
}

func (r *Repository) List(ctx context.Context, page, perPage int) ([]*entity.User, error) {
	dbWithContext := r.db.WithContext(ctx)

	users := make([]*entity.User, 0)
	err := dbWithContext.Offset((page - 1) * perPage).Limit(perPage).Find(&users).Error
	if err != nil {
		return nil, errors.Wrap(err, "while listing users")
	}

	return users, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*entity.User, error) {
	dbWithContext := r.db.WithContext(ctx)

	user := &entity.User{}
	err := dbWithContext.Where("id = ?", id).First(user).Error
	if err != nil {
		return nil, errors.Wrap(err, "while getting user by id")
	}

	return user, nil
}

func (r *Repository) Create(ctx context.Context, user *entity.User) (*entity.User, error) {
	dbWithContext := r.db.WithContext(ctx)

	err := dbWithContext.Create(user).Error
	if err != nil {
		return nil, errors.Wrap(err, "while creating user")
	}

	return user, nil
}
