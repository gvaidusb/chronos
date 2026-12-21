package router

import (
	"net/http"

	"github.com/vaidusdp/chronos/internal/users"
)

func RegisterAuthRoutes(mux *http.ServeMux, handler *users.Handler) {
	mux.HandleFunc("POST /auth/register", handler.Register)
	mux.HandleFunc("POST /auth/login", handler.Login)
}
