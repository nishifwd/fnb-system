package support

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func PasswordRules(field *string) rule.FieldRules {
	return rule.Field(field, rule.Required, rule.Password.Min(12), hash.Password)
}

func ImageRules(field **web.Upload) rule.FieldRules {
	return rule.Field(field, rule.Required, rule.Image, rule.Mimes("png", "jpeg", "webp"), rule.Max(2048))
}
