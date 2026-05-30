package httputil

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/angelsinghal/logsense/internal/auth"
	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/models"
	"github.com/angelsinghal/logsense/internal/services"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func JSONError(c *gin.Context, status int, message string) {
	c.JSON(status, ErrorResponse{Error: message})
}

func AbortWithError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message})
}

func HandleError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	switch {
	case errors.Is(err, auth.ErrInvalidPassword):
		JSONError(c, http.StatusUnauthorized, "invalid email or password")
	case errors.Is(err, auth.ErrInvalidToken):
		JSONError(c, http.StatusUnauthorized, "invalid or expired session")
	case errors.Is(err, db.ErrBootstrapComplete):
		JSONError(c, http.StatusConflict, "admin already registered")
	case errors.Is(err, db.ErrUserExists):
		JSONError(c, http.StatusConflict, "user already exists")
	case errors.Is(err, db.ErrOrganizationExists):
		JSONError(c, http.StatusConflict, "organization already exists")
	case errors.Is(err, db.ErrUserNotFound):
		JSONError(c, http.StatusNotFound, "user not found")
	case errors.Is(err, db.ErrIncidentNotFound):
		JSONError(c, http.StatusNotFound, "incident not found")
	case errors.Is(err, db.ErrIncidentNotOpen):
		JSONError(c, http.StatusConflict, "incident is not open or does not exist")
	case errors.Is(err, db.ErrAlertRuleNotFound):
		JSONError(c, http.StatusNotFound, "alert rule not found")
	case errors.Is(err, db.ErrOnCallScheduleOverlap):
		JSONError(c, http.StatusConflict, "schedule overlaps with existing on-call assignment")
	case errors.Is(err, db.ErrUserOutsideOrganization):
		JSONError(c, http.StatusBadRequest, "user does not belong to your organization")
	case errors.Is(err, db.ErrOnCallAssigneeMustBeDeveloper):
		JSONError(c, http.StatusBadRequest, "on-call assignee must be a developer")
	case errors.Is(err, models.ErrInvalidMetricType):
		JSONError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrInvalidOperator):
		JSONError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrInvalidThreshold):
		JSONError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrInvalidDateRange):
		JSONError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrForbiddenRole):
		JSONError(c, http.StatusBadRequest, "only developer accounts can be created")
	case errors.Is(err, services.ErrOrganizationMismatch):
		JSONError(c, http.StatusForbidden, "forbidden")
	default:
		var validationErr validator.ValidationErrors
		if errors.As(err, &validationErr) {
			JSONError(c, http.StatusBadRequest, validationErr.Error())
			return
		}
		JSONError(c, http.StatusInternalServerError, "internal server error")
	}
}

func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		var validationErr validator.ValidationErrors
		if errors.As(err, &validationErr) {
			JSONError(c, http.StatusBadRequest, validationErr.Error())
			return false
		}
		JSONError(c, http.StatusBadRequest, err.Error())
		return false
	}
	return true
}
