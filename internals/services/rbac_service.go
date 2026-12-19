package services

import (
	"authforge/internals/errs"
	"authforge/internals/models"
	"authforge/internals/repositories"
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

type RBACService struct {
	RBACRepo *repositories.RBACRepo
}

func NewRBACService(rbacRepo *repositories.RBACRepo) *RBACService {
	return &RBACService{RBACRepo: rbacRepo}
}

func (s *RBACService) CreateRole(ctx context.Context, name, description string) (*models.Role, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errs.ErrInvalidInput
	}

	role := &models.Role{Name: name, Description: strings.TrimSpace(description)}
	if err := s.RBACRepo.CreateRole(ctx, role); err != nil {
		return nil, mapRBACDatabaseError(err)
	}
	return role, nil
}

func (s *RBACService) ListRoles(ctx context.Context) ([]models.Role, error) {
	return s.RBACRepo.ListRoles(ctx)
}

func (s *RBACService) CreatePermission(ctx context.Context, name, description string) (*models.Permission, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errs.ErrInvalidInput
	}

	permission := &models.Permission{Name: name, Description: strings.TrimSpace(description)}
	if err := s.RBACRepo.CreatePermission(ctx, permission); err != nil {
		return nil, mapRBACDatabaseError(err)
	}
	return permission, nil
}

func (s *RBACService) ListPermissions(ctx context.Context) ([]models.Permission, error) {
	return s.RBACRepo.ListPermissions(ctx)
}

func (s *RBACService) AssignRoleToUser(ctx context.Context, userID, roleID, assignedBy int64) error {
	return mapRBACDatabaseError(s.RBACRepo.AssignRoleToUser(ctx, userID, roleID, assignedBy))
}

func (s *RBACService) RemoveRoleFromUser(ctx context.Context, userID, roleID int64) error {
	return mapRBACDatabaseError(s.RBACRepo.RemoveRoleFromUser(ctx, userID, roleID))
}

func (s *RBACService) AssignPermissionToRole(ctx context.Context, roleID, permissionID int64) error {
	return mapRBACDatabaseError(s.RBACRepo.AssignPermissionToRole(ctx, roleID, permissionID))
}

func (s *RBACService) RemovePermissionFromRole(ctx context.Context, roleID, permissionID int64) error {
	return mapRBACDatabaseError(s.RBACRepo.RemovePermissionFromRole(ctx, roleID, permissionID))
}

func (s *RBACService) ListUserRoles(ctx context.Context, userID int64) ([]models.Role, error) {
	return s.RBACRepo.ListUserRoles(ctx, userID)
}

func (s *RBACService) ListRolePermissions(ctx context.Context, roleID int64) ([]models.Permission, error) {
	return s.RBACRepo.ListRolePermissions(ctx, roleID)
}

func (s *RBACService) ListUserPermissions(ctx context.Context, userID int64) ([]models.Permission, error) {
	return s.RBACRepo.ListUserPermissions(ctx, userID)
}

func mapRBACDatabaseError(err error) error {
	if err == nil {
		return nil
	}

	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505":
			return errs.ErrResourceConflict
		case "23503":
			return errs.ErrRBACResourceNotFound
		}
	}
	return err
}
