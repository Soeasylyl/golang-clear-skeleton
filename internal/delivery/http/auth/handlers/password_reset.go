package auth

import (
	"clear-skeleton/internal/delivery/helpers/validation"
	authReq "clear-skeleton/internal/delivery/http/auth/requests"
	"net/http"

	"clear-skeleton/internal/usecase/auth"
	"github.com/gin-gonic/gin"
)

type PasswordResetHandler struct {
	svc          usecase.PasswordResetService
	resetURLBase string
}

func NewPasswordResetHandler(svc usecase.PasswordResetService, resetURLBase string) *PasswordResetHandler {
	return &PasswordResetHandler{
		svc:          svc,
		resetURLBase: resetURLBase,
	}
}

func (h *PasswordResetHandler) Request(c *gin.Context) {
	req, ok := validation.BindAndValidate[authReq.PasswordReset](c)
	if !ok {
		return
	}
	if err := h.svc.Request(c.Request.Context(), req.Email, h.resetURLBase); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *PasswordResetHandler) Confirm(c *gin.Context) {
	req, ok := validation.BindAndValidate[authReq.PasswordConfirm](c)
	if !ok {
		return
	}
	if err := h.svc.Confirm(c.Request.Context(), req.Token, req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
