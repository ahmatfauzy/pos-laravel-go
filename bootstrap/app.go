package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Filesystems.Disks["product-images"] = config.S3Disk{
				Bucket:    env.String("R2_BUCKET", ""),
				Endpoint:  env.String("R2_ENDPOINT", ""),
				Region:    env.String("R2_REGION", "auto"),
				PathStyle: true,
				URL:       env.String("R2_URL", ""),
				Credentials: config.AWSCredentials{
					AccessKeyID:     env.String("R2_ACCESS_KEY_ID", ""),
					SecretAccessKey: env.String("R2_SECRET_ACCESS_KEY", ""),
				},
			}
		},
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth": inertia.Props{
			"user":        nil,
			"permissions": []string{},
			"outlets":     []models.Outlet{},
		},
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	permissions, err := models.PermissionKeys(r, user.ID)
	if err != nil {
		return nil, err
	}
	outlets, err := models.AccessibleOutlets(r, user.ID)
	if err != nil {
		return nil, err
	}
	activeOutletID, ok := r.Session().Value[int64]("active_outlet_id")
	if !ok || !containsOutlet(outlets, activeOutletID) {
		activeOutletID = 0
		if len(outlets) > 0 {
			activeOutletID = outlets[0].ID
		}
	}

	props["auth"] = inertia.Props{
		"user": inertia.Props{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
		"permissions":    permissions,
		"outlets":        outlets,
		"activeOutletId": activeOutletID,
	}

	return props, nil
}

func containsOutlet(outlets []models.Outlet, id int64) bool {
	for _, outlet := range outlets {
		if outlet.ID == id {
			return true
		}
	}
	return false
}
