package renderer

import (
	"bytes"
	"text/template"
)

type TemplateRenderer struct{}

func NewTemplateRenderer() *TemplateRenderer {

	return &TemplateRenderer{}
}

func (r *TemplateRenderer) Render(
	body string,
	data map[string]interface{},
) (string, error) {

	tmpl, err := template.New(
		"notification",
	).Parse(body)

	if err != nil {
		return "", err
	}

	var result bytes.Buffer

	err = tmpl.Execute(
		&result,
		data,
	)

	if err != nil {
		return "", err
	}

	return result.String(), nil
}
