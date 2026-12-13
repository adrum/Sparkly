package installevents

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/present"
)

type Filters struct {
	App string `json:"app"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.InstallEvent]().With("app", "user", "device")
	if filters.App != "" {
		query = query.WhereEq("app_slug", filters.App)
	}

	events, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/installs", inertia.Props{
		"events": events.Map(present.InstallEventOf),
	})
}
