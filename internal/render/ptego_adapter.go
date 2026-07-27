package render

import (
	"io"
	"reflect"

	"github.com/lemadane/master-router/router"
	"github.com/lemadane/piped-template-engine-in-go"
)

type PTEGoAdapter struct {
	Engine *pte.Engine
}

func NewPTEGoAdapter(engine *pte.Engine) router.Renderer {
	return &PTEGoAdapter{Engine: engine}
}

func (a *PTEGoAdapter) Render(w io.Writer, templateName string, data any) error {
	values := ConvertToMap(data)
	return a.Engine.Render(w, templateName, values)
}

func (a *PTEGoAdapter) RenderFragment(w io.Writer, templateName, fragmentName string, data any) error {
	values := ConvertToMap(data)
	return a.Engine.RenderFragment(w, templateName, fragmentName, values)
}

func ConvertToMap(data any) map[string]any {
	if data == nil {
		return make(map[string]any)
	}

	if m, ok := data.(map[string]any); ok {
		return m
	}

	val := reflect.ValueOf(data)
	for val.Kind() == reflect.Ptr || val.Kind() == reflect.Interface {
		if val.IsNil() {
			return make(map[string]any)
		}
		val = val.Elem()
	}

	if val.Kind() == reflect.Struct {
		m := make(map[string]any)
		typ := val.Type()
		for i := 0; i < val.NumField(); i++ {
			field := typ.Field(i)
			if field.PkgPath == "" { // Exported field
				m[field.Name] = val.Field(i).Interface()
			}
		}
		return m
	}

	// Fallback wrapper for primitives or slices
	return map[string]any{"Value": data}
}
