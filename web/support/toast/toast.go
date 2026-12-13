package toast

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Type string

const (
	TypeSuccess Type = "success"
	TypeInfo    Type = "info"
	TypeWarning Type = "warning"
	TypeError   Type = "error"
)

type Toast struct {
	Type    Type   `json:"type"`
	Message string `json:"message"`
}

func Flash(r *web.Request, kind Type, message string) {
	if message == "" {
		return
	}

	inertia.Flash(r, "toast", Toast{Type: kind, Message: message})
}

func Success(r *web.Request, message string) { Flash(r, TypeSuccess, message) }
func Info(r *web.Request, message string)    { Flash(r, TypeInfo, message) }
func Warning(r *web.Request, message string) { Flash(r, TypeWarning, message) }
func Error(r *web.Request, message string)   { Flash(r, TypeError, message) }
