package db

import (
	"AuthService/models"
	"database/sql"
	"fmt"
	"strings"
)

type UserRoleRepository interface {
	GetUserRoles(userID int64) ([]*models.Role, error)
	AssignRoleToUser(userID int64, roleID int64) error
	RemoveRoleFromUser(userID int64, roleID int64) error
	GetUserPermissions(userID int64) ([]*models.Permission, error)
	HasPermission(userID int64, permissionName string) (bool, error)
	HasRole(userID int64, roleName string) (bool, error)
	HasAllRoles(userID int64, roleNames []string) (bool, error)
	HasAnyRole(userID int64, roleNames []string) (bool, error)
}

type UserRoleRepositoryImpl struct {
	db *sql.DB
}

func NewUserRoleRepository(_db *sql.DB) UserRoleRepository {
	return &UserRoleRepositoryImpl{db: _db}
}

// ✅ Fetch all roles assigned to a user
func (u *UserRoleRepositoryImpl) GetUserRoles(userID int64) ([]*models.Role, error) {
	query := `
		SELECT r.id, r.name
		FROM user_roles ur
		JOIN roles r ON ur.role_id = r.id
		WHERE ur.user_id = $1
	`
	rows, err := u.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user roles: %w", err)
	}
	defer rows.Close()

	var roles []*models.Role
	for rows.Next() {
		role := &models.Role{}
		if err := rows.Scan(&role.Id, &role.Name); err != nil {
			return nil, fmt.Errorf("failed to scan role: %w", err)
		}
		roles = append(roles, role)
	}
	return roles, nil
}

// ✅ Assign a role to a user
func (u *UserRoleRepositoryImpl) AssignRoleToUser(userID int64, roleID int64) error {
	query := `
		INSERT INTO user_roles (user_id, role_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`
	_, err := u.db.Exec(query, userID, roleID)
	if err != nil {
		return fmt.Errorf("failed to assign role to user: %w", err)
	}
	return nil
}

// ✅ Remove a role from a user
func (u *UserRoleRepositoryImpl) RemoveRoleFromUser(userID int64, roleID int64) error {
	query := `
		DELETE FROM user_roles
		WHERE user_id = $1 AND role_id = $2
	`
	result, err := u.db.Exec(query, userID, roleID)
	if err != nil {
		return fmt.Errorf("failed to remove role: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err == nil && rowsAffected == 0 {
		return fmt.Errorf("no role found to remove")
	}
	return nil
}

// ✅ Get all permissions assigned to a user's roles
func (u *UserRoleRepositoryImpl) GetUserPermissions(userID int64) ([]*models.Permission, error) {
	query := `
		SELECT DISTINCT p.id, p.name
		FROM user_roles ur
		JOIN role_permissions rp ON ur.role_id = rp.role_id
		JOIN permissions p ON rp.permission_id = p.id
		WHERE ur.user_id = $1
	`
	rows, err := u.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user permissions: %w", err)
	}
	defer rows.Close()

	var permissions []*models.Permission
	for rows.Next() {
		p := &models.Permission{}
		if err := rows.Scan(&p.Id, &p.Name); err != nil {
			return nil, fmt.Errorf("failed to scan permission: %w", err)
		}
		permissions = append(permissions, p)
	}
	return permissions, nil
}

// ✅ Check if user has a specific permission
func (u *UserRoleRepositoryImpl) HasPermission(userID int64, permissionName string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM user_roles ur
			JOIN role_permissions rp ON ur.role_id = rp.role_id
			JOIN permissions p ON rp.permission_id = p.id
			WHERE ur.user_id = $1 AND p.name = $2
		)
	`
	var exists bool
	err := u.db.QueryRow(query, userID, permissionName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check permission: %w", err)
	}
	return exists, nil
}

// ✅ Check if user has a specific role
func (u *UserRoleRepositoryImpl) HasRole(userID int64, roleName string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM user_roles ur
			JOIN roles r ON ur.role_id = r.id
			WHERE ur.user_id = $1 AND r.name = $2
		)
	`
	var exists bool
	err := u.db.QueryRow(query, userID, roleName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check role: %w", err)
	}
	return exists, nil
}

// ✅ Check if user has *all* given roles
func (u *UserRoleRepositoryImpl) HasAllRoles(userID int64, roleNames []string) (bool, error) {
	if len(roleNames) == 0 {
		return false, nil
	}

	placeholders := make([]string, len(roleNames))
	args := make([]interface{}, 0, len(roleNames)+1)
	args = append(args, userID)

	for i := range roleNames {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, roleNames[i])
	}

	query := fmt.Sprintf(`
		SELECT COUNT(DISTINCT r.name)
		FROM user_roles ur
		JOIN roles r ON ur.role_id = r.id
		WHERE ur.user_id = $1 AND r.name IN (%s)
	`, strings.Join(placeholders, ", "))

	var count int
	err := u.db.QueryRow(query, args...).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check all roles: %w", err)
	}
	return count == len(roleNames), nil
}

// ✅ Check if user has *any* of given roles
func (u *UserRoleRepositoryImpl) HasAnyRole(userID int64, roleNames []string) (bool, error) {
	if len(roleNames) == 0 {
		return false, nil
	}

	placeholders := make([]string, len(roleNames))
	args := make([]interface{}, 0, len(roleNames)+1)
	args = append(args, userID)

	for i := range roleNames {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, roleNames[i])
	}

	query := fmt.Sprintf(`
		SELECT EXISTS (
			SELECT 1
			FROM user_roles ur
			JOIN roles r ON ur.role_id = r.id
			WHERE ur.user_id = $1 AND r.name IN (%s)
		)
	`, strings.Join(placeholders, ", "))

	var exists bool
	err := u.db.QueryRow(query, args...).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check any role: %w", err)
	}
	return exists, nil
}
