package validation

import (
	"encoding/json"
	"errors"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslations "github.com/go-playground/validator/v10/translations/en"

	"sub-iv/infrastructure/rest_errors"
)

var translator ut.Translator

func init() {
	validate, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}

	locale := en.New()
	universalTranslator := ut.New(locale, locale)

	trans, found := universalTranslator.GetTranslator("en")
	if !found {
		return
	}

	if err := enTranslations.RegisterDefaultTranslations(validate, trans); err != nil {
		return
	}

	translator = trans
}

func ValidateUserError(err error) *rest_errors.RestErr {
	var jsonErr *json.UnmarshalTypeError
	if errors.As(err, &jsonErr) {
		return rest_errors.NewBadRequestError("tipo de campo inválido")
	}

	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		causes := make([]rest_errors.Causes, 0, len(validationErrs))

		for _, validationErr := range validationErrs {
			causes = append(causes, rest_errors.Causes{
				Message: validationErr.Translate(translator),
				Field:   validationErr.Field(),
			})
		}

		return rest_errors.NewBadRequestValidationError(
			"some fields are invalid",
			causes,
		)
	}

	return rest_errors.NewBadRequestError("Erro ao tentar converter os campos")
}