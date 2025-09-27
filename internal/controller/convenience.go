package controller

import (
	"context"
	"net/http"
)

func (c *Controller) RenderPage(w http.ResponseWriter, r *http.Request, tmpl string, variables, data any) error {
	return c.AppCont.Renderer.RenderPage(w, r, tmpl, variables, data)
}

func (c *Controller) SessionPut(ctx context.Context, key string, value any) {
	c.AppCont.Session.Put(ctx, key, value)
}

func (c *Controller) SessionExists(ctx context.Context, key string) bool {
	return c.AppCont.Session.Exists(ctx, key)
}

func (c *Controller) SessionGet(ctx context.Context, key string) any {
	return c.AppCont.Session.Get(ctx, key)
}

func (c *Controller) SessionRemove(ctx context.Context, key string) {
	c.AppCont.Session.Remove(ctx, key)
}

func (c *Controller) SessionRenew(ctx context.Context) error {
	return c.AppCont.Session.RenewToken(ctx)
}

func (c *Controller) SessionDestroy(ctx context.Context) error {
	return c.AppCont.Session.Destroy(ctx)
}

func (c *Controller) RandomStrings(n int) string {
	return c.AppCont.GenerateRandomString(n)
}
