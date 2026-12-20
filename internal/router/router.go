package router

import (
	"net/http"

	"github.com/vaidusdp/chronos/internal/organisations"
)

func NewRouter(orgHandler *organisations.Handler, secret []byte) *http.ServeMux {
	mux := http.NewServeMux()

	RegisterOrganisationRoutes(mux, orgHandler, secret)

	return mux
}
