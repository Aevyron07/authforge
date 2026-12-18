package repositories

import (
	"authforge/internals/models"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RBACRepo struct {
	DB *pgxpool.Pool
}

func NewRBACRepo(db *pgxpool.Pool) *RBACRepo {
	return &RBACRepo{DB: db}
}

func (r *RBACRepo) CreateRole(ctx context.Context, role *models.Role) error {
	const query = `
		INSERT INTO roles (name, description)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`
	return r.DB.QueryRow(ctx, query, role.Name, role.Description).Scan(
		&role.ID,
		&role.CreatedAt,
		&role.UpdatedAt,
	)
}

func (r *RBACRepo) ListRoles(ctx context.Context) ([]models.Role, error) {
	const query = `
		SELECT id, name, COALESCE(description, ''), created_at, updated_at
		FROM roles
		ORDER BY name
	`
	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := make([]models.Role, 0)
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *RBACRepo) CreatePermission(ctx context.Context, permission *models.Permission) error {
	const query = `
		INSERT INTO permissions (name, description)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`
	return r.DB.QueryRow(ctx, query, permission.Name, permission.Description).Scan(
		&permission.ID,
		&permission.CreatedAt,
		&permission.UpdatedAt,
	)
}

func (r *RBACRepo) ListPermissions(ctx context.Context) ([]models.Permission, error) {
	const query = `
		SELECT id, name, COALESCE(description, ''), created_at, updated_at
		FROM permissions
		ORDER BY name
	`
	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	permissions := make([]models.Permission, 0)
	for rows.Next() {
		var permission models.Permission
		if err := rows.Scan(
			&permission.ID,
			&permission.Name,
			&permission.Description,
			&permission.CreatedAt,
			&permission.UpdatedAt,
		); err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}
	return permissions, rows.Err()
}

func (r *RBACRepo) AssignRoleToUser(ctx context.Context, userID, roleID, assignedBy int64) error {
	const query = `
		INSERT INTO user_roles (user_id, role_id, assigned_by)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, role_id) DO NOTHING
	`
	_, err := r.DB.Exec(ctx, query, userID, roleID, assignedBy)
	return err
}

func (r *RBACRepo) RemoveRoleFromUser(ctx context.Context, userID, roleID int64) error {
	const query = `DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`
	_, err := r.DB.Exec(ctx, query, userID, roleID)
	return err
}

func (r *RBACRepo) AssignPermissionToRole(ctx context.Context, roleID, permissionID int64) error {
	const query = `
		INSERT INTO role_permissions (role_id, permission_id)
		VALUES ($1, $2)
		ON CONFLICT (role_id, permission_id) DO NOTHING
	`
	_, err := r.DB.Exec(ctx, query, roleID, permissionID)
	return err
}

func (r *RBACRepo) RemovePermissionFromRole(ctx context.Context, roleID, permissionID int64) error {
	const query = `DELETE FROM role_permissions WHERE role_id = $1 AND permission_id = $2`
	_, err := r.DB.Exec(ctx, query, roleID, permissionID)
	return err
}

func (r *RBACRepo) UserHasPermission(ctx context.Context, userID int64, permissionName string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM user_roles ur
			JOIN role_permissions rp ON rp.role_id = ur.role_id
			JOIN permissions p ON p.id = rp.permission_id
			WHERE ur.user_id = $1 AND p.name = $2
		)
	`
	var hasPermission bool
	err := r.DB.QueryRow(ctx, query, userID, permissionName).Scan(&hasPermission)
	return hasPermission, err
}

func (r *RBACRepo) ListUserRoles(ctx context.Context, userID int64) ([]models.Role, error) {
	const query = `
		SELECT r.id, r.name, COALESCE(r.description, ''), r.created_at, r.updated_at
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1
		ORDER BY r.name
	`
	rows, err := r.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := make([]models.Role, 0)
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *RBACRepo) ListRolePermissions(ctx context.Context, roleID int64) ([]models.Permission, error) {
	const query = `
		SELECT p.id, p.name, COALESCE(p.description, ''), p.created_at, p.updated_at
		FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id
		WHERE rp.role_id = $1
		ORDER BY p.name
	`
	rows, err := r.DB.Query(ctx, query, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	permissions := make([]models.Permission, 0)
	for rows.Next() {
		var permission models.Permission
		if err := rows.Scan(
			&permission.ID,
			&permission.Name,
			&permission.Description,
			&permission.CreatedAt,
			&permission.UpdatedAt,
		); err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}
	return permissions, rows.Err()
}

func (r *RBACRepo) ListUserPermissions(ctx context.Context, userID int64) ([]models.Permission, error) {
	const query = `
		SELECT DISTINCT p.id, p.name, COALESCE(p.description, ''), p.created_at, p.updated_at
		FROM permissions p
		JOIN role_permissions rp ON rp.permission_id = p.id
		JOIN user_roles ur ON ur.role_id = rp.role_id
		WHERE ur.user_id = $1
		ORDER BY p.name
	`
	rows, err := r.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	permissions := make([]models.Permission, 0)
	for rows.Next() {
		var permission models.Permission
		if err := rows.Scan(
			&permission.ID,
			&permission.Name,
			&permission.Description,
			&permission.CreatedAt,
			&permission.UpdatedAt,
		); err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}
	return permissions, rows.Err()
}
