package router

import (
	"net/http"

	"github.com/vaidusdp/chronos/internal/auth"
	"github.com/vaidusdp/chronos/internal/organisations"
)

func RegisterOrganisationRoutes(mux *http.ServeMux, handler *organisations.Handler, secret []byte) {
	mux.Handle("POST /organisations", auth.AuthMiddleware(secret)(http.HandlerFunc(handler.CreateOrganisation)))
	mux.Handle("POST /organisations/{id}/members", auth.AuthMiddleware(secret)(http.HandlerFunc(handler.AddMember)))
	mux.Handle("DELETE /organisations/{id}/members/{userId}", auth.AuthMiddleware(secret)(http.HandlerFunc(handler.RemoveMember)))
	mux.Handle("PATCH /organisations/{id}/members/{userId}", auth.AuthMiddleware(secret)(http.HandlerFunc(handler.UpdateMemberRole)))
}
