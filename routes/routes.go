package routes

import (
	"net/http"
	"simulation-client/auth"
	"simulation-client/controllers"

	"github.com/gorilla/mux"
)

var Router *mux.Router

// TODO convert " to ` where appropriate

func AuthRoutes() {
	// Export router to globally accessible variable
	var ds http.Handler
	Router = mux.NewRouter()

	// create static file server for css, js, and image files
	fs := http.FileServer(http.Dir("./static"))
	ds = http.StripPrefix("/static/", fs)
	Router.PathPrefix("/static/").Handler(ds)

	Router.HandleFunc("/auth/login", auth.LoginPageHandler).Methods(http.MethodGet)
	Router.HandleFunc("/auth/loginauth", auth.LoginAuthHandler).Methods(http.MethodPost)
	Router.HandleFunc("/auth/logout", auth.LogoutHandler)
	Router.HandleFunc("/auth/register", auth.RegisterAuthHandler)
	Router.HandleFunc("/auth/registerauth", auth.RegisterAuthHandler)

	Router.HandleFunc("/welcome", auth.RequireUser(controllers.WelcomeHandler))
	Router.HandleFunc("/user/data", auth.RequireUser(controllers.UserData))
	Router.HandleFunc("/user/table-data", auth.RequireUser(controllers.DisplayData))
	Router.HandleFunc(`/user/all-display-data`, auth.RequireUser(controllers.AllDisplayData))
	Router.HandleFunc("/user/dashboard", auth.RequireUser(controllers.UserDashboard))
	Router.HandleFunc(`/user/delete/{id}`, auth.Auth(controllers.DeleteSimulation))
	Router.HandleFunc(`/user/switch/{id}`, auth.Auth(controllers.SwitchSimulation))
	Router.HandleFunc(`/user/restart/{id}`, auth.Auth(controllers.RestartSimulation))

	// actions
	Router.HandleFunc("/action/{action}", auth.RequireUser(auth.RequireSimulation(controllers.ActionHandler)))

	// Display controls
	Router.HandleFunc("/user/forward", auth.RequireUser(auth.RequireSimulation(controllers.Forward)))
	Router.HandleFunc("/user/back", auth.RequireUser(auth.RequireSimulation(controllers.Back)))
	Router.HandleFunc("/user/create/{id}", auth.RequireUser((controllers.CreateSimulation)))

	Router.HandleFunc("/user/display-size", auth.RequireUser(auth.RequireSimulation(controllers.DisplaySize)))
	Router.HandleFunc("/user/display-value", auth.RequireUser(auth.RequireSimulation(controllers.DisplayValue)))
	Router.HandleFunc("/user/display-price", auth.RequireUser(auth.RequireSimulation(controllers.DisplayPrice)))

	// Table displays
	Router.HandleFunc("/commodities", auth.RequireUser(controllers.ShowCommodities))
	Router.HandleFunc("/industries", auth.RequireUser(controllers.ShowIndustries))
	Router.HandleFunc("/classes", auth.RequireUser(controllers.ShowClasses))
	Router.HandleFunc("/industry_stocks", auth.RequireUser(controllers.ShowIndustryStocks))
	Router.HandleFunc("/industry_stock/{id}", auth.RequireUser(controllers.ShowIndustryStock))
	Router.HandleFunc("/class_stocks", auth.RequireUser(controllers.ShowClassStocks))
	Router.HandleFunc("/class_stock/{id}", auth.RequireUser(controllers.ShowClassStock))
	Router.HandleFunc("/industry_stock/{id}", auth.RequireUser(controllers.ShowIndustryStock))
	Router.HandleFunc("/commodity/{id}", auth.RequireUser(controllers.ShowCommodity))
	Router.HandleFunc("/industry/{id}", auth.RequireUser(controllers.ShowIndustry))
	Router.HandleFunc("/class/{id}", auth.RequireUser(controllers.ShowClass))
	Router.HandleFunc("/trace", auth.RequireUser(controllers.ShowTrace))
	// Router.HandleFunc("/index", auth.RequireUser(controllers.ShowIndexPage))
	// Router.HandleFunc("/", auth.RequireUser(controllers.ShowIndexPage))


	// Persist drag-and-drop panel ordering
	Router.HandleFunc("/flexible-index/reorder", auth.RequireUser(auth.RequireSimulation(controllers.ReorderFlexibleIndex))).Methods("POST")
	// Flexible economy-wide index view (requires an active simulation)
	// TODO in due course, rationalise the names and routes for index.
	// TODO the irrationality arose when we substituted the experimental flexible-index page for the clunky old index page
	Router.HandleFunc("/flexible-index", auth.RequireUser(auth.RequireSimulation(controllers.ShowFlexibleIndex))).Methods("GET")
	Router.HandleFunc("/index", auth.RequireUser(auth.RequireSimulation(controllers.ShowFlexibleIndex))).Methods("GET")
	Router.HandleFunc("/", auth.RequireUser(auth.RequireSimulation(controllers.ShowFlexibleIndex))).Methods("GET")

	// Optional: add/remove or reset pinned FlexibleIndexPanel items
	// Router.HandleFunc("/flexible-index/toggle",auth.RequireUser(auth.RequireSimulation(controllers.ToggleFlexibleIndexPanel))).Methods("POST")
	// Router.HandleFunc("/flexible-index/reset",auth.RequireUser(auth.RequireSimulation(controllers.ResetFlexibleIndexPanels))).Methods("POST")

	// Not found page
	Router.NotFoundHandler = http.HandlerFunc(controllers.NotFound)

}
