package controller

import (
	"html/template"
	"myapp/internal/model"
	"net/http"
	"strings"

	"github.com/deenikarim/sauri"
)

type Controller struct {
	AppCont *sauri.Sauri
	Models  model.Models
}

var funsMap template.FuncMap = map[string]interface{}{
	"upperCase": func(s string) string {
		return strings.ToUpper(s)
	},
}

func (c *Controller) Home(w http.ResponseWriter, r *http.Request) {

	err := c.RenderPage(w, r, "home.page.gohtml", nil, nil)
	if err != nil {
		c.AppCont.ErrorLog.Println("error rendering page:", err)
	}
}
