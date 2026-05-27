package bootstrap

import (
	"github.com/TeguhA10/e-commerce-backend/internal/middleware"
)

func RegisterMiddleware(app *App) {

	app.Router.Use(
		middleware.RequestID(),
		middleware.Logger(),
		middleware.Recovery(),
	)
}
