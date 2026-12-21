package router

import (
	"net/http"

	"github.com/vaidusdp/chronos/internal/organisations"
	"github.com/vaidusdp/chronos/internal/users"
)

func NewRouter(userHandler *users.Handler, orgHandler *organisations.Handler, secret []byte) *http.ServeMux {
	mux := http.NewServeMux()

	RegisterOrganisationRoutes(mux, orgHandler, secret)
	RegisterAuthRoutes(mux, userHandler)

	return mux
}
