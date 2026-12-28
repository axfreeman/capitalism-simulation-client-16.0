package controllers

// General package-wide variables, types and functions

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"simulation-client/logging"
	"simulation-client/models"
	"simulation-client/views"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

// Display the data that are available for the user who made this call
// Fetch the data from the client local store, not from the server
func UserData(w http.ResponseWriter, r *http.Request, user *models.User) {

	logging.TraceInfof(logging.Green, "Get Data for user %s", user.UserName)

	data, err := json.MarshalIndent(user, " ", " ")

	if err != nil {
		logging.TraceErrorf("Error %v retrieving base data", err)
	}

	logging.TraceInfof(logging.Blue, "User %s asked to view base data", user.UserName)
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// Display the tables that are available for the user who made this call
// Fetch the data from the client local store, not from the server
func DisplayData(w http.ResponseWriter, r *http.Request, user *models.User) {
	logging.TraceInfof(logging.Green, "Get display data for user %s", user.UserName)
	output := views.CreateTemplateData(user, "Your display data")
	templateData, _ := json.MarshalIndent(output, " ", " ")
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(templateData))
}

// Diagnostic function mainly for the developer, to show all the DisplayData
// TODO this is a crude implementation. Rewrite to display in a template
func AllDisplayData(w http.ResponseWriter, r *http.Request, user *models.User) {
	fmt.Println("Enter ShowDisplayData")
	// views.Tpl.ExecuteTemplate(w, "displayData.html", views.CreateTemplateData(user,""))

	templateData := views.CreateTemplateData(user, "")
	logging.TraceLogf(logging.White, "Template data is %v\n", templateData)

	// Log all the commodities
	commodityData := templateData.CommodityViews
	fmt.Println("Commodities")
	logging.TraceLogf(logging.White, "CommodityViews (%v)\n", commodityData)
	for i := range *commodityData {
		v := (*commodityData)[i].(*views.CommodityView).Viewed().(*models.Commodity)
		fmt.Println(v.Write())
	}
	// Log all the Industries
	industryData := templateData.IndustryViews
	fmt.Println("Industries")
	logging.TraceLogf(logging.White, "IndustryViews (%v)\n", industryData)
	for i := range *industryData {
		v := (*industryData)[i].(*views.IndustryView).Viewed().(*models.Industry)
		fmt.Println(v.Write())
	}

	// TODO send this to a page to be viewed
}

// Report an error by redisplaying the current template with an error message
//
//	user.CurrentPageDetail.Url must be set with the template name
//
//	user: the current user
//	w: the ResponseWriter to which the message should be sent
//	message: the error message
func ReportError(user *models.User, w http.ResponseWriter, message string) {
	t := views.CreateTemplateData(user, message)
	logging.TraceError(t.Message)

	// use standard error page if no Current Page is set
	if len(user.CurrentPage.Url) < 1 {
		user.CurrentPage = models.CurrentPageType{Url: "errors.html", Id: 0}
	}
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, t)
}

// The state which follows each action.
var nextStates = map[string]string{
	`demand`:  `SUPPLY`,
	`supply`:  `TRADE`,
	`trade`:   `PRODUCE`,
	`produce`: `CONSUME`,
	`consume`: `INVEST`,
	`invest`:  `DEMAND`,
}

// pages for which redirection is OK.
func useLastVisited(last string) bool {
	if last == "" {
		return false
	}
	switch last {
	case
		`commodities.html`,
		`industries.html`,
		`classes.html`,
		`industry_stocks.html`,
		`class_stocks.html`,
		`flexible-index.html`,
		`/`:
		return true
	}
	return false
}

// returns the last visited URL. If we were rendering flexible-index.html
func pageURLForTemplate(tmpl string) string {
	switch tmpl {
	case "flexible-index.html":
		return "/flexible-index"
	default:
		if strings.HasPrefix(tmpl, "/") {
			return tmpl
		}
		return "/" + strings.TrimSuffix(tmpl, ".html")
	}
}

// Helper function to extract an object ID from a URL and ensure
// it is an integer (eg /commodity/3)
//
//	returns:
//	 if the URL is well-formed, (the id as int, nil)
//	 if the URL is malformed, (0, error saying 'malformed')
func FetchIDfromURL(r *http.Request) (int, error) {
	var idAsString string
	var ok bool
	var err error
	var id int
	if idAsString, ok = mux.Vars(r)["id"]; !ok {
		return 0, errors.New("unspecified object id. Please report this to the developer")
	}
	if id, err = strconv.Atoi(idAsString); err != nil {
		return 0, errors.New("malformed object id. Please report this to the developer")
	}
	return id, nil
}
