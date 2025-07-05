package auth

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/golang-gosu/clear-skeleton/i18n"
	wrapper "github.com/golang-gosu/clear-skeleton/internal/delivery/helpers"
	"github.com/golang-gosu/clear-skeleton/internal/delivery/helpers/validation"
	authReq "github.com/golang-gosu/clear-skeleton/internal/delivery/http/auth/requests"
	authRes "github.com/golang-gosu/clear-skeleton/internal/delivery/http/auth/resources"
	domain "github.com/golang-gosu/clear-skeleton/internal/domain/user"
	"github.com/golang-gosu/clear-skeleton/internal/usecase/auth"
	"net/http"
)

type Auth struct {
	auth usecase.AuthService
}

func NewAuthHandler(auth usecase.AuthService) *Auth {
	return &Auth{auth: auth}
}

func (h *Auth) Register(c *gin.Context) {
	ctx := c.Request.Context()
	req, ok := validation.BindAndValidate[authReq.RegisterRequest](c)
	if !ok {
		return
	}

	user, err := h.auth.Register(ctx, req.Username, req.Email, req.Password)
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
	ctx := c.Request.Context()
	req, ok := validation.BindAndValidate[authReq.LoginRequest](c)
	if !ok {
		return
	}

	tokens, err := h.auth.Login(ctx, req.Email, req.Password)
	if err != nil {
		wrapper.Error(c, http.StatusUnauthorized, i18n.KeyAuthInvalidCredentials)
		return
	}

	wrapper.Data(c, http.StatusOK, tokens)
}

func (h *Auth) Refresh(c *gin.Context) {
	ctx := c.Request.Context()
	req, ok := validation.BindAndValidate[authReq.RefreshToken](c)
	if !ok {
		return
	}

	pair, err := h.auth.Refresh(ctx, req.RefreshToken)
	if err != nil {
		wrapper.Error(c, http.StatusUnauthorized, i18n.KeyAuthInvalidRefresh)
		return
	}
	wrapper.Data(c, http.StatusOK, pair)
}

func (h *Auth) Logout(c *gin.Context) {
	ctx := c.Request.Context()
	req, ok := validation.BindAndValidate[authReq.RefreshToken](c)
	if !ok {
		return
	}

	if err := h.auth.Logout(ctx, req.RefreshToken); err != nil {
		wrapper.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}
