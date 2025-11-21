package admin

import (
	"my-monolith/internal/platform/auth"
	"my-monolith/pkg/httperr"
	"my-monolith/pkg/jsonutil"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AdminHandler handles admin-related HTTP requests
type AdminHandler struct {
	service *AdminService
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(service *AdminService) *AdminHandler {
	return &AdminHandler{
		service: service,
	}
}

// ============================================================================
// Dashboard
// ============================================================================

// GetDashboard returns admin dashboard statistics
// @Summary      Admin Dashboard
// @Description  Get admin dashboard with statistics and metrics
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  jsonutil.SuccessResponse{data=DashboardResponse}
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/dashboard [get]
func (h *AdminHandler) GetDashboard(c *gin.Context) {
	dashboard, err := h.service.GetDashboard()
	if err != nil {
		httperr.InternalServerError(c, "Failed to load dashboard")
		return
	}

	jsonutil.Success(c, dashboard)
}

// ============================================================================
// User Management
// ============================================================================

// ListUsers returns a paginated list of users
// @Summary      List All Users
// @Description  Get a paginated list of all users in the system (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page       query  int  false  "Page number"      default(1)
// @Param        page_size  query  int  false  "Items per page"   default(20)
// @Success      200  {object}  jsonutil.PaginatedResponse{data=[]UserListResponse}
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/users [get]
func (h *AdminHandler) ListUsers(c *gin.Context) {
	params := jsonutil.GetPaginationParams(c)

	users, total, err := h.service.ListUsers(params.Page, params.PageSize)
	if err != nil {
		httperr.InternalServerError(c, "Failed to list users")
		return
	}

	jsonutil.Paginated(c, users, params.Page, params.PageSize, total)
}

// GetUser returns detailed user information
// @Summary      Get User by ID
// @Description  Get detailed information about a specific user (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "User ID (UUID)"
// @Success      200  {object}  jsonutil.SuccessResponse{data=UserDetailResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/users/{id} [get]
func (h *AdminHandler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid user ID")
		return
	}

	user, err := h.service.GetUser(id)
	if err != nil {
		if err == ErrUserNotFound {
			httperr.NotFound(c, "User not found")
			return
		}
		httperr.InternalServerError(c, "Failed to get user")
		return
	}

	jsonutil.Success(c, user)
}

// UpdateUser updates user information
// @Summary      Update User
// @Description  Update user information (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path  string             true  "User ID (UUID)"
// @Param        request  body  UpdateUserRequest  true  "User update data"
// @Success      200  {object}  jsonutil.SuccessResponse{data=UserDetailResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/users/{id} [put]
func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid user ID")
		return
	}

	var req UpdateUserRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	user, err := h.service.UpdateUser(id, &req)
	if err != nil {
		if err == ErrUserNotFound {
			httperr.NotFound(c, "User not found")
			return
		}
		httperr.InternalServerError(c, "Failed to update user")
		return
	}

	jsonutil.Updated(c, user)
}

// DeleteUser deletes a user
// @Summary      Delete User
// @Description  Delete a user account (admin only, cannot delete self)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "User ID (UUID)"
// @Success      200  {object}  jsonutil.MessageResponse
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/users/{id} [delete]
func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid user ID")
		return
	}

	currentUser := auth.MustGetUser(c)

	err = h.service.DeleteUser(id, currentUser.ID)
	if err != nil {
		if err == ErrUserNotFound {
			httperr.NotFound(c, "User not found")
			return
		}
		if err == ErrCannotDeleteSelf {
			httperr.Forbidden(c, err.Error())
			return
		}
		httperr.InternalServerError(c, "Failed to delete user")
		return
	}

	jsonutil.Deleted(c)
}

// SearchUsers searches for users by query
// @Summary      Search Users
// @Description  Search for users by email or name (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        q  query  string  true  "Search query"
// @Success      200  {object}  jsonutil.ListResponse{data=[]UserListResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/users/search [get]
func (h *AdminHandler) SearchUsers(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		httperr.BadRequest(c, "Search query is required")
		return
	}

	users, err := h.service.SearchUsers(query)
	if err != nil {
		httperr.InternalServerError(c, "Failed to search users")
		return
	}

	jsonutil.List(c, users, len(users))
}

// GetUserRoles returns roles assigned to a user
// @Summary      Get User Roles
// @Description  Get all roles assigned to a specific user (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "User ID (UUID)"
// @Success      200  {object}  jsonutil.SuccessResponse{data=[]RoleResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/users/{id}/roles [get]
func (h *AdminHandler) GetUserRoles(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid user ID")
		return
	}

	roles, err := h.service.GetUserRoles(userID)
	if err != nil {
		if err == ErrUserNotFound {
			httperr.NotFound(c, "User not found")
			return
		}
		httperr.InternalServerError(c, "Failed to get user roles")
		return
	}

	jsonutil.Success(c, roles)
}

// AssignUserRoles assigns roles to a user
// @Summary      Assign Roles to User
// @Description  Assign one or more roles to a user (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path  string              true  "User ID (UUID)"
// @Param        request  body  AssignRolesRequest  true  "Role assignment data"
// @Success      200  {object}  jsonutil.MessageResponse
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/users/{id}/roles [post]
func (h *AdminHandler) AssignUserRoles(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid user ID")
		return
	}

	var req AssignRolesRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	err = h.service.AssignUserRoles(userID, req.RoleIDs)
	if err != nil {
		if err == ErrUserNotFound {
			httperr.NotFound(c, "User not found")
			return
		}
		httperr.InternalServerError(c, "Failed to assign roles")
		return
	}

	jsonutil.Message(c, "Roles assigned successfully")
}

// RemoveUserRole removes a role from a user
// @Summary      Remove Role from User
// @Description  Remove a specific role from a user (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id      path  string  true  "User ID (UUID)"
// @Param        roleId  path  string  true  "Role ID (UUID)"
// @Success      200  {object}  jsonutil.MessageResponse
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/users/{id}/roles/{roleId} [delete]
func (h *AdminHandler) RemoveUserRole(c *gin.Context) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid user ID")
		return
	}

	roleID, err := uuid.Parse(c.Param("roleId"))
	if err != nil {
		httperr.BadRequest(c, "Invalid role ID")
		return
	}

	err = h.service.RemoveUserRole(userID, roleID)
	if err != nil {
		if err == ErrUserNotFound {
			httperr.NotFound(c, "User not found")
			return
		}
		httperr.InternalServerError(c, "Failed to remove role")
		return
	}

	jsonutil.Message(c, "Role removed successfully")
}

// ============================================================================
// Role Management
// ============================================================================

// ListRoles returns all roles
// @Summary      List All Roles
// @Description  Get a list of all roles in the system (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  jsonutil.ListResponse{data=[]RoleResponse}
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/roles [get]
func (h *AdminHandler) ListRoles(c *gin.Context) {
	roles, err := h.service.ListRoles()
	if err != nil {
		httperr.InternalServerError(c, "Failed to list roles")
		return
	}

	jsonutil.List(c, roles, len(roles))
}

// GetRole returns detailed role information
// @Summary      Get Role by ID
// @Description  Get detailed information about a specific role (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "Role ID (UUID)"
// @Success      200  {object}  jsonutil.SuccessResponse{data=RoleResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/roles/{id} [get]
func (h *AdminHandler) GetRole(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid role ID")
		return
	}

	role, err := h.service.GetRole(id)
	if err != nil {
		if err == ErrRoleNotFound {
			httperr.NotFound(c, "Role not found")
			return
		}
		httperr.InternalServerError(c, "Failed to get role")
		return
	}

	jsonutil.Success(c, role)
}

// CreateRole creates a new role
// @Summary      Create New Role
// @Description  Create a new role in the system (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body  CreateRoleRequest  true  "Role creation data"
// @Success      201  {object}  jsonutil.SuccessResponse{data=RoleResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      409  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/roles [post]
func (h *AdminHandler) CreateRole(c *gin.Context) {
	var req CreateRoleRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	role, err := h.service.CreateRole(&req)
	if err != nil {
		if err == ErrDuplicateRole {
			httperr.Conflict(c, err.Error())
			return
		}
		httperr.InternalServerError(c, "Failed to create role")
		return
	}

	jsonutil.Created(c, role)
}

// UpdateRole updates a role
// @Summary      Update Role
// @Description  Update an existing role (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path  string             true  "Role ID (UUID)"
// @Param        request  body  UpdateRoleRequest  true  "Role update data"
// @Success      200  {object}  jsonutil.SuccessResponse{data=RoleResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      409  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/roles/{id} [put]
func (h *AdminHandler) UpdateRole(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid role ID")
		return
	}

	var req UpdateRoleRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	role, err := h.service.UpdateRole(id, &req)
	if err != nil {
		if err == ErrRoleNotFound {
			httperr.NotFound(c, "Role not found")
			return
		}
		if err == ErrDuplicateRole {
			httperr.Conflict(c, err.Error())
			return
		}
		httperr.InternalServerError(c, "Failed to update role")
		return
	}

	jsonutil.Updated(c, role)
}

// DeleteRole deletes a role
// @Summary      Delete Role
// @Description  Delete a role from the system (admin only, cannot delete if in use)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "Role ID (UUID)"
// @Success      200  {object}  jsonutil.MessageResponse
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      409  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/roles/{id} [delete]
func (h *AdminHandler) DeleteRole(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid role ID")
		return
	}

	err = h.service.DeleteRole(id)
	if err != nil {
		if err == ErrRoleNotFound {
			httperr.NotFound(c, "Role not found")
			return
		}
		if err == ErrRoleInUse {
			httperr.Conflict(c, err.Error())
			return
		}
		httperr.InternalServerError(c, "Failed to delete role")
		return
	}

	jsonutil.Deleted(c)
}

// GetRolePermissions returns permissions assigned to a role
// @Summary      Get Role Permissions
// @Description  Get all permissions assigned to a specific role (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "Role ID (UUID)"
// @Success      200  {object}  jsonutil.SuccessResponse{data=[]PermissionResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/roles/{id}/permissions [get]
func (h *AdminHandler) GetRolePermissions(c *gin.Context) {
	roleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid role ID")
		return
	}

	permissions, err := h.service.GetRolePermissions(roleID)
	if err != nil {
		if err == ErrRoleNotFound {
			httperr.NotFound(c, "Role not found")
			return
		}
		httperr.InternalServerError(c, "Failed to get role permissions")
		return
	}

	jsonutil.Success(c, permissions)
}

// AssignRolePermissions assigns permissions to a role
// @Summary      Assign Permissions to Role
// @Description  Assign one or more permissions to a role (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path  string                    true  "Role ID (UUID)"
// @Param        request  body  AssignPermissionsRequest  true  "Permission assignment data"
// @Success      200  {object}  jsonutil.MessageResponse
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/roles/{id}/permissions [post]
func (h *AdminHandler) AssignRolePermissions(c *gin.Context) {
	roleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid role ID")
		return
	}

	var req AssignPermissionsRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	err = h.service.AssignRolePermissions(roleID, req.PermissionIDs)
	if err != nil {
		if err == ErrRoleNotFound {
			httperr.NotFound(c, "Role not found")
			return
		}
		httperr.InternalServerError(c, "Failed to assign permissions")
		return
	}

	jsonutil.Message(c, "Permissions assigned successfully")
}

// RemoveRolePermission removes a permission from a role
// @Summary      Remove Permission from Role
// @Description  Remove a specific permission from a role (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id      path  string  true  "Role ID (UUID)"
// @Param        permId  path  string  true  "Permission ID (UUID)"
// @Success      200  {object}  jsonutil.MessageResponse
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/roles/{id}/permissions/{permId} [delete]
func (h *AdminHandler) RemoveRolePermission(c *gin.Context) {
	roleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid role ID")
		return
	}

	permID, err := uuid.Parse(c.Param("permId"))
	if err != nil {
		httperr.BadRequest(c, "Invalid permission ID")
		return
	}

	err = h.service.RemoveRolePermission(roleID, permID)
	if err != nil {
		if err == ErrRoleNotFound {
			httperr.NotFound(c, "Role not found")
			return
		}
		httperr.InternalServerError(c, "Failed to remove permission")
		return
	}

	jsonutil.Message(c, "Permission removed successfully")
}

// ============================================================================
// Permission Management
// ============================================================================

// ListPermissions returns all permissions
// @Summary      List All Permissions
// @Description  Get a list of all permissions in the system (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  jsonutil.ListResponse{data=[]PermissionResponse}
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/permissions [get]
func (h *AdminHandler) ListPermissions(c *gin.Context) {
	permissions, err := h.service.ListPermissions()
	if err != nil {
		httperr.InternalServerError(c, "Failed to list permissions")
		return
	}

	jsonutil.List(c, permissions, len(permissions))
}

// GetPermission returns detailed permission information
// @Summary      Get Permission by ID
// @Description  Get detailed information about a specific permission (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "Permission ID (UUID)"
// @Success      200  {object}  jsonutil.SuccessResponse{data=PermissionResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/permissions/{id} [get]
func (h *AdminHandler) GetPermission(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid permission ID")
		return
	}

	permission, err := h.service.GetPermission(id)
	if err != nil {
		if err == ErrPermissionNotFound {
			httperr.NotFound(c, "Permission not found")
			return
		}
		httperr.InternalServerError(c, "Failed to get permission")
		return
	}

	jsonutil.Success(c, permission)
}

// CreatePermission creates a new permission
// @Summary      Create New Permission
// @Description  Create a new permission in the system (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body  CreatePermissionRequest  true  "Permission creation data"
// @Success      201  {object}  jsonutil.SuccessResponse{data=PermissionResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      409  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/permissions [post]
func (h *AdminHandler) CreatePermission(c *gin.Context) {
	var req CreatePermissionRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	permission, err := h.service.CreatePermission(&req)
	if err != nil {
		if err == ErrDuplicatePermission {
			httperr.Conflict(c, err.Error())
			return
		}
		httperr.InternalServerError(c, "Failed to create permission")
		return
	}

	jsonutil.Created(c, permission)
}

// UpdatePermission updates a permission
// @Summary      Update Permission
// @Description  Update an existing permission (admin only)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path  string                   true  "Permission ID (UUID)"
// @Param        request  body  UpdatePermissionRequest  true  "Permission update data"
// @Success      200  {object}  jsonutil.SuccessResponse{data=PermissionResponse}
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      409  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/permissions/{id} [put]
func (h *AdminHandler) UpdatePermission(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid permission ID")
		return
	}

	var req UpdatePermissionRequest
	if err := jsonutil.ParseJSON(c, &req); err != nil {
		httperr.HandleValidationError(c, err)
		return
	}

	permission, err := h.service.UpdatePermission(id, &req)
	if err != nil {
		if err == ErrPermissionNotFound {
			httperr.NotFound(c, "Permission not found")
			return
		}
		if err == ErrDuplicatePermission {
			httperr.Conflict(c, err.Error())
			return
		}
		httperr.InternalServerError(c, "Failed to update permission")
		return
	}

	jsonutil.Updated(c, permission)
}

// DeletePermission deletes a permission
// @Summary      Delete Permission
// @Description  Delete a permission from the system (admin only, cannot delete if in use)
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "Permission ID (UUID)"
// @Success      200  {object}  jsonutil.MessageResponse
// @Failure      400  {object}  httperr.ErrorResponse
// @Failure      401  {object}  httperr.ErrorResponse
// @Failure      403  {object}  httperr.ErrorResponse
// @Failure      404  {object}  httperr.ErrorResponse
// @Failure      409  {object}  httperr.ErrorResponse
// @Failure      500  {object}  httperr.ErrorResponse
// @Router       /api/v1/admin/permissions/{id} [delete]
func (h *AdminHandler) DeletePermission(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httperr.BadRequest(c, "Invalid permission ID")
		return
	}

	err = h.service.DeletePermission(id)
	if err != nil {
		if err == ErrPermissionNotFound {
			httperr.NotFound(c, "Permission not found")
			return
		}
		if err == ErrPermissionInUse {
			httperr.Conflict(c, err.Error())
			return
		}
		httperr.InternalServerError(c, "Failed to delete permission")
		return
	}

	jsonutil.Deleted(c)
}

// ============================================================================
// Test Endpoint (for auto-reload demo)
// ============================================================================

// TestAutoReload is a test endpoint to demonstrate auto-reload
// @Summary      Test Auto-Reload
// @Description  This is a test endpoint to verify Swagger auto-reload works
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  jsonutil.MessageResponse
// @Router       /api/v1/admin/test-reload [get]
func (h *AdminHandler) TestAutoReload(c *gin.Context) {
	jsonutil.Message(c, "ðŸŽ‰ Auto-reload is working! This endpoint was just added!")
}