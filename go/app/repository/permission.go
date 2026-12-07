// app/repository/permission.go

package repository

import (
	"context"
	"errors"
	"iam-box/app/entities"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PermissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) Create(ctx context.Context, p *entities.Permission) (bool, error) {
	res := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(p)
	return res.RowsAffected > 0, res.Error
}

// Find
func (r *PermissionRepository) Find(ctx context.Context, userID, action, resourceType string, resourceID *string) (*entities.Permission, error) {
	var perm entities.Permission

	query := r.db.WithContext(ctx).
		Where("user_id = ? AND action = ? AND resource_type = ?", userID, action, resourceType)

	if resourceID != nil {
		query = query.Where("resource_id = ?", *resourceID)
	} else {
		query = query.Where("resource_id IS NULL")
	}

	err := query.First(&perm).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // Not found, no error
	}

	return &perm, err
}

func (r *PermissionRepository) List(ctx context.Context, limit, offset int) ([]entities.Permission, error) {
	var perms []entities.Permission
	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("granted_at DESC").
		Find(&perms).Error
	return perms, err
}

func (r *PermissionRepository) GetByID(ctx context.Context, id uint) (*entities.Permission, error) {
	var perm entities.Permission
	err := r.db.WithContext(ctx).First(&perm, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &perm, err
}

func (r *PermissionRepository) GetByUser(ctx context.Context, userID string, limit, offset int) ([]entities.Permission, error) {
	var perms []entities.Permission
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Order("granted_at DESC").
		Find(&perms).Error
	return perms, err
}

func (r *PermissionRepository) Check(ctx context.Context, userID, action, resourceType string, resourceID *string) (bool, error) {
	var count int64

	query := r.db.WithContext(ctx).Model(&entities.Permission{}).
		Where("user_id = ? AND action = ? AND resource_type = ?", userID, action, resourceType)

	if resourceID != nil {
		// Check for specific OR wildcard
		query = query.Where("resource_id = ? OR resource_id IS NULL", *resourceID)
	} else {
		// Check for wildcard only
		query = query.Where("resource_id IS NULL")
	}

	err := query.Count(&count).Error
	return count > 0, err
}

func (r *PermissionRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&entities.Permission{}, id).Error
}
