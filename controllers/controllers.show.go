// controllers.show.go
// handlers to display the objects of the simulation on the user's browser

package controllers

import (
	"fmt"
	"net/http"
	"simulation-client/auth"
	"simulation-client/logging"
	"simulation-client/models"
	"simulation-client/views"
)

// display all commodities in the current simulation
func ShowCommodities(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	user.CurrentPage = models.CurrentPageType{Url: "commodities.html", Id: 0}

	logging.TraceInfof(logging.BrightYellow, "Fetching commodities for user %s", user.UserName)
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.CreateTemplateData(user, ""))
}

// display all industries in the current simulation
func ShowIndustries(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	user.CurrentPage = models.CurrentPageType{Url: "industries.html", Id: 0}

	logging.TraceInfof(logging.BrightYellow, "Fetching industries for user %s", user.UserName)
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.CreateTemplateData(user, ""))
}

// display all classes in the current simulation
func ShowClasses(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	user.CurrentPage = models.CurrentPageType{Url: "classes.html", Id: 0}

	logging.TraceInfo(logging.BrightYellow, fmt.Sprintf("Fetching classes for user %s", user.UserName))
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.CreateTemplateData(user, ""))
}

// display all industry stocks in the current simulation
func ShowIndustryStocks(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	user.CurrentPage = models.CurrentPageType{Url: "industry_stocks.html", Id: 0}

	logging.TraceInfof(logging.BrightYellow, "Fetching industry stocks for user %s", user.UserName)
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.CreateTemplateData(user, ""))
}

// display all the class stocks in the current simulation
func ShowClassStocks(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	user.CurrentPage = models.CurrentPageType{Url: "class_stocks.html", Id: 0}

	logging.TraceInfof(logging.BrightYellow, "Fetching class stocks for user %s", user.UserName)
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.CreateTemplateData(user, ""))
}

// display all Trace records in the current simulation
// TODO OLD CODE - delete in due course
	// func ShowTrace(w http.ResponseWriter, r *http.Request) {
	// 	user := auth.CurrentUser(r)
	// 	user.CurrentPage = models.CurrentPageType{Url: "trace.html", Id: 0}
	// 	logging.TraceInfof(logging.BrightYellow, "Fetching trace for user %s", user.UserName)
	// 	t := models.Traces(user)
	// 	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.TemplateData{Trace: t})
	// }

// display all Trace records in the current simulation
func ShowTrace(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	user.CurrentPage = models.CurrentPageType{Url: "trace.html", Id: 0}
	logging.TraceInfof(logging.BrightYellow, "Fetching trace for user %s", user.UserName)

	t := models.Traces(user)
	data := views.TemplateData{Trace: t}
	if t == nil || len(*t) == 0 {
		data.Message = "I don't think you have any simulations yet — visit the dashboard and create one. If you do have simulations, then there are no trace records to display. In that case, please tell the developer"
	}

	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, data)
}

// Display one specific commodity
func ShowCommodity(w http.ResponseWriter, r *http.Request) {
	var err error
	var id int
	user := auth.CurrentUser(r)
	if id, err = FetchIDfromURL(r); err != nil {
		ReportError(user, w, err.Error())
	}
	user.CurrentPage = models.CurrentPageType{Url: "commodity.html", Id: id}

	logging.TraceInfof(logging.BrightYellow, "Fetching commodity %d for user %s", id, user.UserName)
	views.Tpl.ExecuteTemplate(w,
		user.CurrentPage.Url,
		views.CommodityDisplayData(user, "", id))
}

// Display one specific industry
func ShowIndustry(w http.ResponseWriter, r *http.Request) {
	var err error
	var id int
	user := auth.CurrentUser(r)
	if id, err = FetchIDfromURL(r); err != nil {
		ReportError(user, w, err.Error())
	}
	user.CurrentPage = models.CurrentPageType{Url: "industry.html", Id: id}

	logging.TraceInfof(logging.BrightYellow, "Fetching industry %d for user %s", id, user.UserName)
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.IndustryDisplayData(user, "", id))
}

// Display one specific class
func ShowClass(w http.ResponseWriter, r *http.Request) {
	var err error
	var id int
	user := auth.CurrentUser(r)
	if id, err = FetchIDfromURL(r); err != nil {
		ReportError(user, w, err.Error())
	}
	user.CurrentPage = models.CurrentPageType{Url: "class.html", Id: id}

	logging.TraceInfof(logging.BrightYellow, "Fetching class %d for user %s", id, user.UserName)
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.ClassDisplayData(user, "", id))
}

// Display one specific industry stock
func ShowIndustryStock(w http.ResponseWriter, r *http.Request) {
	var err error
	var id int
	user := auth.CurrentUser(r)
	if id, err = FetchIDfromURL(r); err != nil {
		ReportError(user, w, err.Error())
	}
	user.CurrentPage = models.CurrentPageType{Url: "industry_stock.html", Id: id}

	logging.TraceInfof(logging.BrightYellow, "Fetching industry_stock %d for user %s", id, user.UserName)
	views.Tpl.ExecuteTemplate(w,
		user.CurrentPage.Url,
		views.IndustryStockDisplayData(user, "", id))
}

// Display one specific industry stock
func ShowClassStock(w http.ResponseWriter, r *http.Request) {
	var err error
	var id int
	user := auth.CurrentUser(r)
	if id, err = FetchIDfromURL(r); err != nil {
		ReportError(user, w, err.Error())
	}
	user.CurrentPage = models.CurrentPageType{Url: "class_stock.html", Id: id}

	logging.TraceInfof(logging.BrightYellow, "Fetching class_stock %d for user %s", id, user.UserName)
	views.Tpl.ExecuteTemplate(w,
		user.CurrentPage.Url,
		views.ClassStockDisplayData(user, "", id))
}

// Displays a snapshot of the economy
func ShowIndexPage(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	user.CurrentPage = models.CurrentPageType{Url: "index.html", Id: 0}

	logging.TraceInfo(logging.BrightYellow, fmt.Sprintf("Showing Index Page for user %s", user.UserName))
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.CreateTemplateData(user, ""))
}

func UserDashboard(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	user.CurrentPage = models.CurrentPageType{Url: "user-dashboard.html", Id: 0}

	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, views.CreateTemplateData(user, ""))
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	views.Tpl.ExecuteTemplate(w, "404.html", "")
}

// check session for logged in done with middleware Auth()
func WelcomeHandler(w http.ResponseWriter, r *http.Request) {
	logging.TraceInfo(logging.BrightGreen, "Enter WelcomeHandler")
	user := auth.CurrentUser(r)
	views.Tpl.ExecuteTemplate(w, "welcome.html", views.CreateTemplateData(user, ""))
}

