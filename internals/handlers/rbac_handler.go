package handlers

import (
	"authforge/internals/response"
	"authforge/internals/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RBACHandler struct {
	RBACService *services.RBACService
}

func NewRBACHandler(rbacService *services.RBACService) *RBACHandler {
	return &RBACHandler{RBACService: rbacService}
}

type createRBACResourceRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *RBACHandler) CreateRole(c *gin.Context) {
	var request createRBACResourceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	role, err := h.RBACService.CreateRole(c.Request.Context(), request.Name, request.Description)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "role created", role)
}

func (h *RBACHandler) ListRoles(c *gin.Context) {
	roles, err := h.RBACService.ListRoles(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "roles retrieved", roles)
}

func (h *RBACHandler) CreatePermission(c *gin.Context) {
	var request createRBACResourceRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	permission, err := h.RBACService.CreatePermission(c.Request.Context(), request.Name, request.Description)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "permission created", permission)
}

func (h *RBACHandler) ListPermissions(c *gin.Context) {
	permissions, err := h.RBACService.ListPermissions(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "permissions retrieved", permissions)
}

func (h *RBACHandler) AssignRoleToUser(c *gin.Context) {
	userID, roleID, ok := parseTwoPositiveIDs(c, "userID", "roleID")
	if !ok {
		return
	}
	actorIDValue, exists := c.Get("user_id")
	actorID, valid := actorIDValue.(int64)
	if !exists || !valid || actorID <= 0 {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid authenticated user"})
		return
	}

	if err := h.RBACService.AssignRoleToUser(c.Request.Context(), userID, roleID, actorID); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "role assigned to user", nil)
}

func (h *RBACHandler) RemoveRoleFromUser(c *gin.Context) {
	userID, roleID, ok := parseTwoPositiveIDs(c, "userID", "roleID")
	if !ok {
		return
	}
	if err := h.RBACService.RemoveRoleFromUser(c.Request.Context(), userID, roleID); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "role removed from user", nil)
}

func (h *RBACHandler) AssignPermissionToRole(c *gin.Context) {
	roleID, permissionID, ok := parseTwoPositiveIDs(c, "roleID", "permissionID")
	if !ok {
		return
	}
	if err := h.RBACService.AssignPermissionToRole(c.Request.Context(), roleID, permissionID); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "permission assigned to role", nil)
}

func (h *RBACHandler) RemovePermissionFromRole(c *gin.Context) {
	roleID, permissionID, ok := parseTwoPositiveIDs(c, "roleID", "permissionID")
	if !ok {
		return
	}
	if err := h.RBACService.RemovePermissionFromRole(c.Request.Context(), roleID, permissionID); err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "permission removed from role", nil)
}

func (h *RBACHandler) ListUserRoles(c *gin.Context) {
	userID, ok := parsePositiveID(c, "userID")
	if !ok {
		return
	}

	roles, err := h.RBACService.ListUserRoles(c.Request.Context(), userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "user roles retrieved", roles)
}

func (h *RBACHandler) ListRolePermissions(c *gin.Context) {
	roleID, ok := parsePositiveID(c, "roleID")
	if !ok {
		return
	}

	permissions, err := h.RBACService.ListRolePermissions(c.Request.Context(), roleID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "role permissions retrieved", permissions)
}

func (h *RBACHandler) ListUserPermissions(c *gin.Context) {
	userID, ok := parsePositiveID(c, "userID")
	if !ok {
		return
	}

	permissions, err := h.RBACService.ListUserPermissions(c.Request.Context(), userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "user permissions retrieved", permissions)
}

func parseTwoPositiveIDs(c *gin.Context, first, second string) (int64, int64, bool) {
	firstID, firstErr := strconv.ParseInt(c.Param(first), 10, 64)
	secondID, secondErr := strconv.ParseInt(c.Param(second), 10, 64)
	if firstErr != nil || secondErr != nil || firstID <= 0 || secondID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "resource IDs must be positive integers"})
		return 0, 0, false
	}
	return firstID, secondID, true
}

func parsePositiveID(c *gin.Context, parameter string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(parameter), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": parameter + " must be a positive integer"})
		return 0, false
	}
	return id, true
}
