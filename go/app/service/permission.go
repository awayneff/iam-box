// app/service/permission.go

package service

import (
	"context"
	"iam-box/app/entities"
	errs "iam-box/app/errors"
	"iam-box/app/repository"
	"log"
	"time"
)

type PermissionSvc struct {
	ID           uint
	UserID       string
	Action       string
	ResourceType string
	ResourceID   *string
	GrantedAt    time.Time
	CreatedBy    *string
}

type PermissionService struct {
	permissionRepository repository.PermissionRepository
	decisionRepository   repository.DecisionRepository
}

func NewPermissionService(
	permissionRepository repository.PermissionRepository,
	decisionRepository repository.DecisionRepository,
) *PermissionService {
	return &PermissionService{
		permissionRepository: permissionRepository,
		decisionRepository:   decisionRepository,
	}
}
func (s *PermissionService) Grant(
	ctx context.Context,
	userID, action, resourceType string,
	resourceID *string,
) (bool, error) {
	wildcardExists, err := s.permissionRepository.Check(ctx, userID, action, resourceType, nil)
	if err != nil {
		return false, err
	}

	if wildcardExists {
		return false, nil
	}

	specificExists, err := s.permissionRepository.Check(ctx, userID, action, resourceType, resourceID)
	if err != nil {
		return false, err
	}

	if specificExists {
		return false, nil
	}

	return s.permissionRepository.Create(ctx, &entities.Permission{
		UserID:       userID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		GrantedAt:    time.Now(),
	})
}

func (s *PermissionService) List(ctx context.Context, limit, offset int) (*[]PermissionSvc, error) {
	permissions, err := s.permissionRepository.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	permissionsSvc := make([]PermissionSvc, len(permissions))
	for i, p := range permissions {
		permissionsSvc[i] = PermissionSvc{
			ID:           p.ID,
			UserID:       p.UserID,
			Action:       p.Action,
			ResourceType: p.ResourceType,
			ResourceID:   p.ResourceID,
			GrantedAt:    p.GrantedAt,
			CreatedBy:    p.CreatedBy,
		}
	}

	return &permissionsSvc, nil
}

func (s *PermissionService) GetByUser(ctx context.Context, userID string, limit, offset int) (*[]PermissionSvc, error) {
	permissions, err := s.permissionRepository.GetByUser(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}

	permissionsSvc := make([]PermissionSvc, len(permissions))
	for i, p := range permissions {
		permissionsSvc[i] = PermissionSvc{
			ID:           p.ID,
			UserID:       p.UserID,
			Action:       p.Action,
			ResourceType: p.ResourceType,
			ResourceID:   p.ResourceID,
			GrantedAt:    p.GrantedAt,
			CreatedBy:    p.CreatedBy,
		}
	}

	return &permissionsSvc, nil
}

func (s *PermissionService) Check(ctx context.Context, userID, action, resourceType string, resourceID *string) (bool, error) {
	allowed, err := s.permissionRepository.Check(ctx, userID, action, resourceType, resourceID)
	if err != nil {
		return false, err
	}

	if logErr := s.decisionRepository.Log(ctx, &entities.Decision{
		UserID:       userID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Allowed:      allowed,
		Timestamp:    time.Now(),
	}); logErr != nil {
		log.Printf("failed to write decision log: %v", logErr)
	}

	return allowed, nil
}

func (s *PermissionService) Revoke(ctx context.Context, userID, action, resourceType string, resourceID *string) error {
	perm, err := s.permissionRepository.Find(ctx, userID, action, resourceType, resourceID)
	if err != nil {
		return err
	}

	if perm == nil {
		return errs.ErrPermissionNotFound
	}

	return s.permissionRepository.Delete(ctx, perm.ID)
}
