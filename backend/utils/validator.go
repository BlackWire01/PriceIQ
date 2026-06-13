package utils

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Validator struct {
	v *validator.Validate
}

func NewValidator() *Validator {
	v := validator.New()

	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	v.RegisterValidation("uuid", validateUUID)
	v.RegisterValidation("platform", validatePlatform)

	return &Validator{v: v}
}

func (v *Validator) ValidateStruct(s interface{}) error {
	return v.v.Struct(s)
}

func validateUUID(fl validator.FieldLevel) bool {
	_, err := uuid.Parse(fl.Field().String())
	return err == nil
}

func validatePlatform(fl validator.FieldLevel) bool {
	valid := map[string]bool{
		"amazon": true, "flipkart": true, "meesho": true,
		"myntra": true, "snapdeal": true,
	}
	return valid[fl.Field().String()]
}

func ParseValidationErrors(err error) map[string]string {
	out := make(map[string]string)
	if err == nil {
		return out
	}
	if verrs, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range verrs {
			field := fe.Field()
			switch fe.Tag() {
			case "required":
				out[field] = "is required"
			case "min":
				out[field] = fmt.Sprintf("must be at least %s characters", fe.Param())
			case "max":
				out[field] = fmt.Sprintf("must be at most %s characters", fe.Param())
			case "url":
				out[field] = "must be a valid URL"
			case "uuid":
				out[field] = "must be a valid UUID"
			case "platform":
				out[field] = "must be one of: amazon, flipkart, meesho, myntra, snapdeal"
			default:
				out[field] = "is invalid"
			}
		}
	} else {
		out["_"] = err.Error()
	}
	return out
}
