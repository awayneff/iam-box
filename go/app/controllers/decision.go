// app/controllers/decision.go

package controllers

import (
	"context"
	"iam-box/app/api"
	"iam-box/app/dto/http/responses"
	"iam-box/app/service"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
)

type decisionController struct {
	decisionService service.DecisionService
	validator       *validator.Validate
}

func NewDecisionController(decisionService service.DecisionService) *decisionController {
	validator := validator.New()

	return &decisionController{
		decisionService: decisionService,
		validator:       validator,
	}
}

func (c *decisionController) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	limit, offset, err := api.ParsePagination(r, api.DefaultLimit)
	if err != nil {
		api.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	decisions, err := c.decisionService.List(ctx, limit, offset)
	if err != nil {
		api.RespondWithInternalError(w, err)
		return
	}

	d := make([]responses.Decision, len(decisions))
	for i, decision := range decisions {
		d[i] = responses.Decision{
			ID:           decision.ID,
			UserID:       decision.UserID,
			Action:       decision.Action,
			ResourceType: decision.ResourceType,
			ResourceID:   decision.ResourceID,
			Allowed:      decision.Allowed,
			Reason:       decision.Reason,
			Timestamp:    decision.Timestamp,
		}
	}

	api.RespondWithOK(w, responses.DecisionsResponse{
		Decisions: d,
		Count:     len(d),
	})
}
