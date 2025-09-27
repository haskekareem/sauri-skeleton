package middleware

import (
	"github.com/deenikarim/sauri"
	"myapp/internal/model"
)

type Middleware struct {
	AppSauri *sauri.Sauri
	Models   model.Models
}
