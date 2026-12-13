package jobs

import "app/actions"

var All = []any{
	actions.SyncCatalogJob{},
	actions.SendPush{},
	actions.RegisterDevice{},
}
