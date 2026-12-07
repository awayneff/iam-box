// app/controllers/permission.go

package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"iam-box/app/api"
	"iam-box/app/dto/http/requests"
	"iam-box/app/dto/http/responses"
	errs "iam-box/app/errors"
	"iam-box/app/service"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type permissionController struct {
	permissionService service.PermissionService
	validator         *validator.Validate
}

func NewPermissionController(permissionService service.PermissionService) *permissionController {
	validator := validator.New()

	return &permissionController{
		permissionService: permissionService,
		validator:         validator,
	}
}

func (c *permissionController) Grant(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var req requests.UnifiedPermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := c.validator.Struct(req); err != nil {
		api.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := c.permissionService.Grant(ctx, req.UserID, req.Action, req.ResourceType, req.ResourceID)
	if err != nil {
		api.RespondWithInternalError(w, err)
		return
	}

	if !created {
		api.RespondWithOK(w, map[string]string{"message": "permission already exists"})
		return
	}

	api.RespondWithCreated(w, map[string]string{"message": "permission created"})
}

func (c *permissionController) GetByUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	userID := chi.URLParam(r, "user_id")

	limit, offset, err := api.ParsePagination(r, api.DefaultLimit)
	if err != nil {
		api.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	permissions, err := c.permissionService.GetByUser(ctx, userID, limit, offset)
	if err != nil {
		api.RespondWithInternalError(w, err)
		return
	}

	if permissions == nil {
		api.RespondWithJSON(w, http.StatusOK, responses.GetPermissionsResponse{
			Permissions: []responses.Permission{},
			Count:       0,
		})
		return
	}

	perms := make([]responses.Permission, len(*permissions))
	for i, p := range *permissions {
		perms[i] = responses.Permission{
			ID:           p.ID,
			UserID:       p.UserID,
			Action:       p.Action,
			ResourceType: p.ResourceType,
			ResourceID:   p.ResourceID,
			GrantedAt:    p.GrantedAt,
			CreatedBy:    p.CreatedBy,
		}
	}

	api.RespondWithJSON(w, http.StatusOK, responses.GetPermissionsResponse{
		Permissions: perms,
		Count:       len(perms),
	})
}

func (c *permissionController) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var req requests.UnifiedPermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := c.validator.Struct(req); err != nil {
		api.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	allowed, err := c.permissionService.Check(ctx, req.UserID, req.Action, req.ResourceType, req.ResourceID)
	if err != nil {
		api.RespondWithInternalError(w, err)
		return
	}

	api.RespondWithOK(w, map[string]bool{"allowed": allowed})
}

func (c *permissionController) Revoke(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var req requests.UnifiedPermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := c.validator.Struct(req); err != nil {
		api.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := c.permissionService.Revoke(ctx, req.UserID, req.Action, req.ResourceType, req.ResourceID); err != nil {
		if errors.Is(err, errs.ErrPermissionNotFound) {
			api.RespondWithNotFound(w, "permission")
			return
		}
		api.RespondWithInternalError(w, err)
		return
	}

	api.RespondWithOK(w, map[string]string{"message": "permission deleted"})
}
