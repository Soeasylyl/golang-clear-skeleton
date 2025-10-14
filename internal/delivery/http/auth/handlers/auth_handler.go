package auth

import (
	"clear-skeleton/i18n"
	wrapper "clear-skeleton/internal/delivery/helpers"
	"clear-skeleton/internal/delivery/helpers/validation"
	authReq "clear-skeleton/internal/delivery/http/auth/requests"
	authRes "clear-skeleton/internal/delivery/http/auth/resources"
	domain "clear-skeleton/internal/domain/user"
	"clear-skeleton/internal/usecase/auth"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Auth struct {
	auth usecase.AuthService
}

func NewAuthHandler(auth usecase.AuthService) *Auth {
	return &Auth{auth: auth}
}

func (h *Auth) Register(c *gin.Context) {
	req, ok := validation.BindAndValidate[authReq.RegisterRequest](c)
	if !ok {
		return
	}

	user, err := h.auth.Register(c.Request.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEmailAlreadyInUse):
			wrapper.Error(c, http.StatusConflict, i18n.KeyAuthEmailTaken)
		default:
			wrapper.Error(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	wrapper.Data(c, http.StatusCreated, authRes.NewRegisterResponse(user))
}

func (h *Auth) Login(c *gin.Context) {
	req, ok := validation.BindAndValidate[authReq.LoginRequest](c)
	if !ok {
		return
	}

	tokens, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		wrapper.Error(c, http.StatusUnauthorized, i18n.KeyAuthInvalidCredentials)
		return
	}

	wrapper.Data(c, http.StatusOK, tokens)
}

func (h *Auth) Refresh(c *gin.Context) {
	req, ok := validation.BindAndValidate[authReq.RefreshToken](c)
	if !ok {
		return
	}

	pair, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		wrapper.Error(c, http.StatusUnauthorized, i18n.KeyAuthInvalidRefresh)
		return
	}
	wrapper.Data(c, http.StatusOK, pair)
}

func (h *Auth) Logout(c *gin.Context) {
	req, ok := validation.BindAndValidate[authReq.RefreshToken](c)
	if !ok {
		return
	}

	if err := h.auth.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		wrapper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}
