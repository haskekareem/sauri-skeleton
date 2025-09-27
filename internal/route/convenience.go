package route

import (
	"myapp/cmd/server/app"
	"net/http"
)

func GetEnd(urlPath string, h http.HandlerFunc, a *app.Application) {
	a.AppSauri.Router.Get(urlPath, h)
}

func PostEnd(urlPath string, h http.HandlerFunc, a *app.Application) {
	a.AppSauri.Router.Post(urlPath, h)
}

func PutEnd(urlPath string, h http.HandlerFunc, a *app.Application) {
	a.AppSauri.Router.Put(urlPath, h)
}

func UseMid(a *app.Application, m ...func(http.Handler) http.Handler) {
	a.AppSauri.Router.Use(m...)
}
