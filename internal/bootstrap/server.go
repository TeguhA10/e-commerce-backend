package bootstrap

import "log"

func Run(app *App) {

	RegisterMiddleware(app)

	RegisterRoutes(app)

	log.Println("server running on :" + app.Config.AppPort)

	err := app.Router.Run(":" + app.Config.AppPort)

	if err != nil {
		log.Fatal(err)
	}
}
