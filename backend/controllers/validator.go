package controllers

import (
	"regexp"
	"sync"

	"github.com/go-playground/validator/v10"
)

var(
	validate *validator.Validate
	once sync.Once
)

func getValidator() *validator.Validate {
	once.Do(func() {
		validate = validator.New()
		validate.RegisterValidation("password", validatePassword)
	})

	return validate
}

func validatePassword(fl validator.FieldLevel) bool {
	value := fl.Field().String()

	hasLower := regexp.MustCompile(`[a-z]`).MatchString(value)
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(value)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(value)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`).MatchString(value)

	return hasLower && hasUpper && hasDigit && hasSpecial
}

