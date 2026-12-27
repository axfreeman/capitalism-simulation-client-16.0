package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"simulation-client/api"
	"simulation-client/config"
	"simulation-client/db"
	"simulation-client/logging"
	"simulation-client/models"
	"simulation-client/views"
	"strings"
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

// Helper function to redirect user if the session has expired
func FlashSessionExpired(w http.ResponseWriter, r *http.Request, fromMsg string) {
	logging.TraceError(fmt.Sprintf("Missing/expired session or logged-out state encountered in %s",fromMsg))	
	session, err := Store.Get(r, "session")
	if err != nil {
		return
	}
	session.AddFlash("Your session expired. Please log in again.")
	_ = session.Save(r, w)
}

// generic failure handler using gorilla flash messages
func failLogin(w http.ResponseWriter, r *http.Request, logMsg, flashMsg string) {
	logging.TraceError(logMsg)

	session, err := Store.Get(r, "session")
	if err != nil {
		// Fallback if cookie decode failed: still redirect cleanly instead of hanging/blanking
		logging.TraceError(fmt.Sprintf("Session read error during login flash: %v", err))
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	session.AddFlash(flashMsg)
	if err := session.Save(r, w); err != nil {
		logging.TraceError(fmt.Sprintf("Session save error during login flash: %v", err))
	}

	http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
}

// Fetch the current user from the cookie Store
// TODO OLD CODE - REPLACE IN DUE COURSE
// func CurrentUser(r *http.Request) *models.User {
// 	session, _ := auth.Store.Get(r, "session")
// 	content := session.Values["userID"]
// 	return models.LoggedInUsers[content.(string)]
// }

func CurrentUser(r *http.Request) *models.User {
	if r == nil || Store == nil {
		return nil
	}

	session, err := Store.Get(r, "session")
	if session == nil {
		if err != nil {
			logging.TraceError(fmt.Sprintf("CurrentUser: Store.Get returned nil session: %v", err))
		}
		return nil
	}
	if err != nil {
		// Often happens on expired, tampered, or key-rotated cookies; treat as logged out.
		logging.TraceError(fmt.Sprintf("CurrentUser: Store.Get error: %v", err))
		return nil
	}

	rawID, ok := session.Values["userID"]
	if !ok || rawID == nil {
		return nil
	}

	userID, ok := rawID.(string)
	if !ok || userID == "" {
		logging.TraceError(fmt.Sprintf("CurrentUser: unexpected userID type %T", rawID))
		return nil
	}

	user, exists := models.LoggedInUsers[userID]
	if !exists {
		return nil
	}
	return user
}


// AuthedHandler is an HTTP handler that requires an authenticated user.
// Handlers using this signature may assume user is non-nil.
type AuthedHandler func(w http.ResponseWriter, r *http.Request, user *models.User)

// RequireUser adapts an AuthedHandler into an http.HandlerFunc by resolving
// the current session user once per request. If the session is missing,
// expired, unreadable, or no longer present in models.LoggedInUsers, it logs
// the request path, flashes a session-expired message via Gorilla sessions,
// redirects (303 See Other) to /auth/login, and stops before h runs.
//
// Do not wrap /auth/login or public routes with RequireUser.
func RequireUser(h AuthedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := CurrentUser(r)
		if user == nil {
			FlashSessionExpired(w, r, r.URL.Path)
			http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
			return
		}
		h(w, r, user)
	}
}

// SimHandler is an authenticated HTTP handler that also requires an active
// simulation. Both user and sim are guaranteed non-nil when h is invoked.
type SimHandler func(w http.ResponseWriter, r *http.Request, user *models.User, sim *models.Simulation)

// RequireSimulation adapts a SimHandler into an AuthedHandler by checking
// user.GetCurrentSimulation() once per request. If no simulation is active, it
// logs the miss and redirects away from simulation-only views instead of
// letting handlers dereference a nil simulation.
//
// Compose inside RequireUser so authentication is checked first:
//
//	auth.RequireUser(auth.RequireSimulation(controllers.Back))
func RequireSimulation(h SimHandler) AuthedHandler {
	return func(w http.ResponseWriter, r *http.Request, user *models.User) {
		sim := user.GetCurrentSimulation()
		if sim == nil {
			logging.TraceErrorf("RequireSimulation: nil current simulation for user %s on %s", user.UserName, r.URL.Path)
			http.Redirect(w, r, "/user/dashboard", http.StatusSeeOther)
			return
		}
		h(w, r, user, sim)
	}
}

//generic post-flash page handler
func LoginPageHandler(w http.ResponseWriter, r *http.Request) {
	var flashMsg string

	session, err := Store.Get(r, "session")
	if err == nil {
		if flashes := session.Flashes(); len(flashes) > 0 {
			flashMsg, _ = flashes[0].(string)
			_ = session.Save(r, w)
		}
	}

	views.Tpl.ExecuteTemplate(w, "login.html", flashMsg)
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
	logging.TraceInfo(logging.BrightGreen, "Enter LoginAuthHandler")

	if err := r.ParseForm(); err != nil {
		failLogin(w, r, fmt.Sprintf("Failed to parse login form: %v", err), "Invalid login request.")
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	logging.TraceInfo(logging.BrightGreen, fmt.Sprintf("Request to log in from User %s", username))

	loginPayload := map[string]string{
		"username": username,
		"password": password,
	}
	body, err := json.Marshal(loginPayload)
	if err != nil {
		failLogin(w, r, fmt.Sprintf("Failed to marshal login payload: %v", err), "Authentication error. Please try again.")
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, config.Config.ApiSource+"/auth/login", bytes.NewReader(body))
	if err != nil {
		failLogin(w, r, fmt.Sprintf("Error constructing backend login request: %v", err), "Authentication error. Please try again.")
		return
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		failLogin(w, r, fmt.Sprintf("Could not connect to FastAPI server: %v", err), "Authentication server unreachable.")
		return
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusUnauthorized {
		fmt.Fprintln(os.Stderr, "DBG: before failLogin")
		failLogin(w, r, "Incorrect password or username rejected by FastAPI", "Invalid username or password.")
		return
	}
	if res.StatusCode != http.StatusOK {
		failLogin(w, r, fmt.Sprintf("Backend returned unexpected status code: %d", res.StatusCode), "Server error during authentication.")
		return
	}

	respBody, err := io.ReadAll(res.Body)
	if err != nil {
		failLogin(w, r, fmt.Sprintf("Failed reading login response body: %v", err), "Server error during authentication.")
		return
	}

	var loginResponse struct {
		ApiKey   string `json:"api_key"`
		Username string `json:"username"`
	}
	if err := json.Unmarshal(respBody, &loginResponse); err != nil {
		failLogin(w, r, fmt.Sprintf("Failed decoding login response JSON: %v", err), "Server error during authentication.")
		return
	}

	registeredUser, err := db.DataBase.FindRegisteredUser(username)
	if err != nil {
		registeredUser = models.NewRegisteredUser(username, "", loginResponse.ApiKey)
		if createErr := db.DataBase.CreateRegisteredUser(registeredUser); createErr != nil {
			failLogin(w, r, fmt.Sprintf("Failed creating local user %s: %v", username, createErr), "Local profile error during login.")
			return
		}
	}

	user := models.NewUser(username)
	status, err := api.AdminGetRequest(config.Config.ApiSource+"/admin/user/"+username, &user)
	logging.TraceInfo(logging.BrightGreen, fmt.Sprintf("The server responded with status %d and error %v", status, err))
	if err != nil || status != http.StatusOK {
		failLogin(w, r, fmt.Sprintf("Admin user lookup failed (status=%d, err=%v)", status, err), "Invalid username or password.")
		return
	}

	registeredUser.ApiKey = user.ApiKey

	session, err := Store.Get(r, "session")
	if err != nil {
		failLogin(w, r, fmt.Sprintf("Failed loading session for %s: %v", username, err), "Session error during login.")
		return
	}
	session.Values["userID"] = username
	if err := session.Save(r, w); err != nil {
		failLogin(w, r, fmt.Sprintf("Failed saving session for %s: %v", username, err), "Session error during login.")
		return
	}

	logging.TraceInfof(logging.BrightGreen, "User %s has successfully logged in with apikey %s", registeredUser.UserName, registeredUser.ApiKey)
	models.LoggedInUsers[username] = user

	api.FetchRemoteTemplates()
	logging.TraceInfof(logging.BrightGreen, "the user's current simulation is %d", user.CurrentSimulationID)

	// Prefer redirecting after successful POST too, or keep your welcome render if intentional
	http.Redirect(w, r, "/welcome", http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	logging.TraceInfo(logging.BrightGreen, "Entered LogoutHandler")
	session, _ := Store.Get(r, "session")
	delete(session.Values, "userID")
	session.Save(r, w)
	views.Tpl.ExecuteTemplate(w, "login.html", "Logged Out")
}

// Auth adds authentication code to any handler before the handler is executed. 
// It checks if the user is logged in and has a valid session. If not, it redirects to the login page. 
// If the user is authenticated, it calls the original handler function.
// TODO WAS func (f HandlerFunc) ServeHTTP(w ResponseWriter, r *Request) remove this in due course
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

