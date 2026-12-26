package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"simulation-client/api"
	"simulation-client/config"
	"simulation-client/db"
	"simulation-client/logging"
	"simulation-client/models"
	"simulation-client/views"
	"time"

	"github.com/gorilla/sessions"
)

var Store = sessions.NewCookieStore([]byte("super-secret-password"))

type ServerUserDetails struct {
	Username string `json:"username"`
	ApiKey   string `json:"apikey"`
}

// Simplified message type to pass into templates
// without calculating Views
type messageData struct {
	Message  string
	Username string
}

// Services a post request to create a new registered user from user data in a form,
// validates the form, and checks for duplicates in the local RegisteredUser database.
//
// Synchronises with the server.
//
// Creates a local RegisteredUser record.
func RegisterAuthHandler(w http.ResponseWriter, r *http.Request) {
	var err error
	var req *http.Request
	var res *http.Response
	var ServerData ServerUserDetails
	var password string
	var username string
	var email string

	// This branch is for when the user just navigates to the registration page. It serves the registration form.
	if r.Method == http.MethodGet {
		logging.TraceInfo(logging.BrightGreen, "Enter RegisterHandler with GET method")
		views.Tpl.ExecuteTemplate(w, "register.html", nil)
		return
	}
	
	// This branch is for when the user submits the registration form. It processes the form data.
	logging.TraceInfo(logging.BrightGreen, "Enter RegisterAuthHandler with POST method")
	// validate the form
	if r.ParseForm() != nil {
		logging.TraceError("Form incorrectly filled out")
		views.Tpl.ExecuteTemplate(w, "register.html", "Form incorrectly filled out. Try again")
	}

	// pick up the form values
	username = r.FormValue("username")
	email = r.FormValue("email")	
	password = r.FormValue("password")

	// validate username
	if len(username) < 2 {
		logging.TraceError("Username is too short")
		views.Tpl.ExecuteTemplate(w, "register.html", "Username is too short")
		return
	}

	logging.TraceInfo(logging.BrightGreen, fmt.Sprintf("User Name %s is valid. email is %s. Checking database", username, email))

	// check if username already exists in the local database
	if _, err = db.DataBase.FindRegisteredUser(username); err == nil {
		logging.TraceError("User already exists")
		views.Tpl.ExecuteTemplate(w, "register.html", messageData{Message: "This user already exists; please log in or change your username", Username: "admin"})
		return
	}
	logging.TraceInfo(logging.BrightGreen, "User Name is new")

	registrationPayload := map[string]string{
		"username": username,
		"password": password,
		"email":    email,
	}
	body, _ := json.Marshal(registrationPayload)

	req, err = http.NewRequest("POST", config.Config.ApiSource+"/auth/register", bytes.NewBuffer(body))
	if err != nil {
		logging.TraceErrorf("Error constructing server request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("x-api-key", config.Config.AdminKey)

	client := &http.Client{}
	res, err = client.Do(req)
	if err != nil {
		logging.TraceErrorf("Server network error: %v", err)
		return
	}
	defer res.Body.Close()

	respBody, _ := io.ReadAll(res.Body)

	// Handle duplicate username or bad request responses from the FastAPI backend
	if res.StatusCode == http.StatusConflict || res.StatusCode == http.StatusBadRequest {
		logging.TraceInfo(logging.BrightYellow, "User already provisioned on FastAPI backend.")
		views.Tpl.ExecuteTemplate(w, "register.html", messageData{Message: "Username is already taken.", Username: "admin"})
		return
	}

	if res.StatusCode != http.StatusCreated && res.StatusCode != http.StatusOK {
		logging.TraceErrorf("FastAPI turned down registration with code: %d", res.StatusCode)
		return
	}

	// Parse the response body to extract the API key and username returned by the FastAPI backend
	json.Unmarshal(respBody, &ServerData)

	// Update the local RegisteredUser database with the new user and their API key
	// Only build the local profile once the backend verifies everything is clear
	registeredUser := models.NewRegisteredUser(username, "", ServerData.ApiKey)
	db.DataBase.CreateRegisteredUser(registeredUser)

	logging.TraceInfo(logging.BrightGreen, "Registration workflow fully synchronized across platforms!")
	
	// Bounce to login template screen
	views.Tpl.ExecuteTemplate(w, "login.html", nil)
	// http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// loginHandler serves a form for users to login with
func LoginFormDisplay(w http.ResponseWriter, r *http.Request) {
	logging.TraceInfo(logging.BrightGreen, "Enter LoginHandler")
	views.Tpl.ExecuteTemplate(w, "login.html", "Login")
	logging.TraceInfo(logging.BrightGreen, "Exit LoginHandler")
}

// loginAuthHandler authenticates user login
func LoginAuthHandler(w http.ResponseWriter, r *http.Request) {
	var registeredUser *models.RegisteredUser
	var err error

	logging.TraceInfo(logging.BrightGreen, "Enter LoginAuthHandler")

	// Extract the username and password from the form submission naively. 
	// TODO in production environment, use HTTPS and secure form handling.
	r.ParseForm()
	username := r.FormValue("username")
	password := r.FormValue("password")
	logging.TraceInfo(logging.BrightGreen, fmt.Sprintf("Request to log in from User %s", username))

	// Package the credentials into a JSON payload to send to the FastAPI backend for authentication.
	loginPayload := map[string]string{
		"username": username,
		"password": password,
	}
	body, _ := json.Marshal(loginPayload)

	logging.TraceInfo(logging.BrightGreen, fmt.Sprintf("The request that is going to the API is %s", body))
	req, err := http.NewRequest("POST", config.Config.ApiSource+"/auth/login", bytes.NewBuffer(body))
	if err != nil {
		logging.TraceError("Error constructing backend login request")
		return
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		logging.TraceError(fmt.Sprintf("Could not connect to FastAPI server: %v", err))
		views.Tpl.ExecuteTemplate(w, "login.html", "Authentication server unreachable")
		return
	}
	defer res.Body.Close()

	// Handle the response from the FastAPI backend. If the status code indicates unauthorized access, inform the user of incorrect credentials. 
	// If the status code is not OK, log an error and inform the user of a server error during authentication.
	if res.StatusCode == http.StatusUnauthorized {
		logging.TraceError("Incorrect password or username rejected by FastAPI")
		views.Tpl.ExecuteTemplate(w, "login.html", "Check the username and the password")
		return
	}

	if res.StatusCode != http.StatusOK {
		logging.TraceError(fmt.Sprintf("Backend returned an unexpected status code: %d", res.StatusCode))
		views.Tpl.ExecuteTemplate(w, "login.html", "Server error during authentication")
		return
	}

	// Parse the response body to extract the API key and username returned by the FastAPI backend. 
	// This information is used to hydrate the local database profile skeleton.
	respBody, _ := io.ReadAll(res.Body)
	var loginResponse struct {
		ApiKey   string `json:"api_key"`
		Username string `json:"username"`
	}
	json.Unmarshal(respBody, &loginResponse)

	// Attemp to find the registered user in the local database. 
	// If they do not exist locally, create a new record with the API key provided by the FastAPI backend.
	registeredUser, err = db.DataBase.FindRegisteredUser(username)
	if err != nil {
		// Fallback: If they exist in Python but are missing locally, provision them here
		registeredUser = models.NewRegisteredUser(username, "", loginResponse.ApiKey)
		db.DataBase.CreateRegisteredUser(registeredUser)
	}

	// Send the Registered User's name to the server and retrieve a fullblown user.
	user := models.NewUser(username)
	status, err := api.AdminGetRequest(config.Config.ApiSource+"/admin/user/"+username, &user)
	logging.TraceInfo(logging.BrightGreen, fmt.Sprintf("The server responded with status %d and error %v", status, err))
	if status != http.StatusOK {
		logging.TraceError("The server doesn't know this user, sorry")
		views.Tpl.ExecuteTemplate(w, "login.html", "Check username and password")
		return
	}

	// Override local registeredUser store with the apikey supplied by the server.
	// They should be the same anyhow but this is an added precaution.
	registeredUser.ApiKey = user.ApiKey

	// save the name in the authentication store
	session, _ := Store.Get(r, "session") // session struct has field make(map[interface{}]interface{})
	session.Values["userID"] = username
	session.Save(r, w) // save before writing to response/return from handler
	logging.TraceInfof(logging.BrightGreen, "User %s has successfully logged in with apikey %s", registeredUser.UserName, registeredUser.ApiKey)

	// Add the fullblown user to the client list of logged-in users
	models.LoggedInUsers[username] = user

	//Grab all the templates from the server
	//See note in DOCS folder
	api.FetchRemoteTemplates()

	//Grab this user's data from the server TODO degrade gracefully if this doesn't work
	logging.TraceInfof(logging.BrightGreen, "the user's current simulation is %d", user.CurrentSimulationID)

	// display the welcome screen
	user.CurrentPage = models.CurrentPageType{Url: "welcome.html", Id: 0}
	views.Tpl.ExecuteTemplate(w, user.CurrentPage.Url, messageData{Message: "", Username: user.UserName})
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	logging.TraceInfo(logging.BrightGreen, "Entered LogoutHandler")
	session, _ := Store.Get(r, "session")
	delete(session.Values, "userID")
	session.Save(r, w)
	views.Tpl.ExecuteTemplate(w, "login.html", "Logged Out")
}

// Auth adds authentication code to handler before returning handler
// func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request)
func Auth(HandlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, _ := Store.Get(r, "session")
		content, ok := session.Values["userID"]
		if !ok {
			http.Redirect(w, r, "auth/login", http.StatusFound)
			return
		}
		logging.TraceInfof(logging.BrightGreen, "Auth was called and retrieved %s", content)

		// Check that the cookie refers to a logged in user
		_, ok = models.LoggedInUsers[content.(string)]
		if !ok {
			http.Redirect(w, r, "auth/login", http.StatusFound)
			return
		}

		// ServeHTTP calls f(w, r)
		// func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request)
		HandlerFunc.ServeHTTP(w, r)
	}
}

// type FastAPIAuthRequest struct {
// 	Username string `json:"username"`
// 	Password string `json:"password"`
// }

// type FastAPIAuthResponse struct {
// 	ApiKey string `json:"api_key"`
// }

// func ProcessLoginSubmit(w http.ResponseWriter, r *http.Request) {
// 	// if the user just navigates to the page (GET) -> Display the HTML Form
// 	if r.Method == http.MethodGet {
// 		// Pass an empty user model to let the template compile cleanly
// 		views.Tpl.ExecuteTemplate(w, "login.html", views.CreateTemplateData(nil, ""))
// 		return
// 	}

// 	// If the user submits the form (POST) -> Authenticate with FastAPI
// 	if r.Method == http.MethodPost {
// 		username := r.FormValue("username")
// 		password := r.FormValue("password")

// 		if username == "" || password == "" {
// 			logging.TraceInfo(logging.Red, "SUBMISSION REJECTED: Blank credentials submitted.")
// 			// Return them to the form with an alert
// 			return
// 		}
// 		logging.TraceInfo(logging.Yellow, fmt.Sprintf("OUTBOUND: Verifying credentials for user: %s", username))
		
// 	// Accept query strings for easy manual browser URL execution testing
// 	username = r.FormValue("username")
// 	password = r.FormValue("password")
	
// 	if username == "" { username = "testuser" }
// 	if password == "" { password = "testpassword" }

// 	// Highlight-start
// 	logging.TraceInfo(logging.Yellow, fmt.Sprintf("OUTBOUND: Dispatching authentication payload to FastAPI for user: %s", username))
// 	// Highlight-end
	
// 	authPayload, err := json.Marshal(FastAPIAuthRequest{Username: username, Password: password})
// 	if err != nil {
// 		logging.TraceInfo(logging.Red, "ERROR: Failed to marshal outbound JSON credentials payload")
// 		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
// 		return
// 	}

// 	apiURL := "http://dummiesunited.com"
// 	client := &http.Client{Timeout: 5 * time.Second}
// 	resp, err := client.Post(apiURL, "application/json", bytes.NewBuffer(authPayload))
	
// 	if err != nil {
// 		// Highlight-start
// 		logging.TraceInfo(logging.Red, fmt.Sprintf("TRANSPORT FAILURE: FastAPI server at %s could not be reached: %s", apiURL, err.Error()))
// 		// Highlight-end
// 		w.Write([]byte("Network bridge down. Could not connect to FastAPI backend."))
// 		return
// 	}
// 	defer resp.Body.Close()

// 	// Highlight-start
// 	logging.TraceInfo(logging.BrightYellow, fmt.Sprintf("INBOUND: FastAPI responded with status code: %d", resp.StatusCode))
// 	// Highlight-end
	
// 	if resp.StatusCode != http.StatusOK {
// 		logging.TraceInfo(logging.Red, fmt.Sprintf("AUTH REJECTED: Credentials turned down by FastAPI backend for user: %s", username))
// 	var responseBytes []byte
// 		responseBytes = fmt.Appendf(responseBytes, "Authentication failed. Backend returned status: %d", resp.StatusCode)
		
// 		// Write the byte slice directly to the browser
// 		w.Write(responseBytes)
// 		return
// 	}

	
// 	var authResponse FastAPIAuthResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&authResponse); err != nil {
// 		logging.TraceInfo(logging.Red, "PARSING ERROR: Unable to cleanly decode allocated API key from JSON response")
// 		return
// 	}

// 	// Highlight-start
// 	logging.TraceInfo(logging.Green, fmt.Sprintf("SUCCESS: Token [%s...] securely retrieved and allocated to memory for user: %s", authResponse.ApiKey[:5], username))
// 	// Highlight-end
// 	var responseBytes []byte
// 		responseBytes = fmt.Appendf(responseBytes, "ATransaction verified! Secure API key mapped successfully to local memory state pipeline: %d", resp.StatusCode)
		
// 		// Write the byte slice directly to the browser
// 		w.Write(responseBytes)
// 	}
// }
