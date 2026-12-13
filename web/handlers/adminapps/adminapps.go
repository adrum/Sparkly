package adminapps

import (
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/present"
	"app/support/toast"
)

type UpdateApp struct {
	Name        string  `json:"name"`
	BundleID    *string `json:"bundle_id"`
	Description *string `json:"description"`
	IsHidden    bool    `json:"is_hidden"`
}

func (f *UpdateApp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.BundleID, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

func Index(r *web.Request) *web.Response {
	apps, err := model.Query[models.App]().
		With("feeds").
		WithMax("builds", "published_at").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	presented := make([]present.App, 0, len(apps))
	for _, app := range apps {
		presented = append(presented, present.AppOf(r, app, present.Detail{Feeds: true}))
	}

	settings := services.From(r).Builds

	return inertia.Render("admin/apps/index", inertia.Props{
		"apps":   presented,
		"disk":   settings.Disk,
		"prefix": settings.Prefix,
	})
}

func Show(r *web.Request) *web.Response {
	app, err := model.Query[models.App]().
		WithQuery("feeds.builds", models.InFeedOrder).
		WithMax("builds", "published_at").
		FromRoute(r, "app")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/apps/show", inertia.Props{
		"app": present.AppOf(r, app, present.Detail{Feeds: true, Builds: true, Source: true}),
	})
}

// Update records which sidecar-backed fields the admin changed, so the next
// sync leaves them alone.
func Update(r *web.Request) *web.Response {
	app, err := model.FromRoute[models.App](r, "app")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateApp]()
	if err != nil {
		return web.Fail(err)
	}

	var overrides []string
	if app.Overrides != nil {
		overrides = slices.Clone(app.Overrides.V)
	}
	changed := map[string]bool{
		"name":        form.Name != app.Name,
		"bundle_id":   !sameText(form.BundleID, app.BundleID),
		"description": !sameText(form.Description, app.Description),
	}
	for _, field := range []string{"name", "bundle_id", "description"} {
		if changed[field] && !slices.Contains(overrides, field) {
			overrides = append(overrides, field)
		}
	}

	err = model.Update(r, &app, db.Values{
		"name":        form.Name,
		"bundle_id":   form.BundleID,
		"description": form.Description,
		"is_hidden":   form.IsHidden,
		"overrides":   &db.JSON[[]string]{V: overrides},
	})
	if err != nil {
		return web.Fail(err)
	}

	toast.Success(r, "App updated.")

	return web.Back()
}

func sameText(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}
