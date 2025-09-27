package app

import (
	"myapp/internal/controller"
	"myapp/internal/middleware"
	"myapp/internal/model"

	"github.com/deenikarim/sauri"
)

type Application struct {
	AppSauri      *sauri.Sauri
	AppController *controller.Controller
	Models        model.Models
	Middleware    *middleware.Middleware
}
