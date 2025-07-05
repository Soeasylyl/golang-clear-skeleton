package validation

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golang-gosu/clear-skeleton/i18n"
	wrapper "github.com/golang-gosu/clear-skeleton/internal/delivery/helpers"
	"net/http"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

func ValidateStruct(s any) (map[string]string, bool) {
	err := validate.Struct(s)
	if err == nil {
		return nil, true
	}

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return map[string]string{"_": i18n.KeyValidationFailed}, false
	}

	errs := make(map[string]string)
	for _, ve := range validationErrors {
		errs[ve.Field()] = ErrorToText(ve)
	}
	return errs, false
}

// BindAndValidate binds JSON body and validates the struct.
// Returns nil and writes JSON error response if invalid.
func BindAndValidate[T any](c *gin.Context) (*T, bool) {
	var req T
	if err := c.ShouldBindJSON(&req); err != nil {
		wrapper.Error(c, http.StatusBadRequest, i18n.KeyCommonInvalidRequestBody)
		return nil, false
	}

	if errs, ok := ValidateStruct(req); !ok {
		wrapper.ValidationErrors(c, errs)
		return nil, false
	}

	return &req, true
}
