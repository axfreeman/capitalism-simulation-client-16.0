<!-- Checklist for tests -->
auth.RequireUser: Missing cookie, tampered/rotated cookie, and valid cookie with LoggedInUsers empty → 303 to /auth/login + flash message, wrapped handler never runs.

controllers.RequireSimulation: nil or missing Simulations[CurrentSimulationID] → no panic, handler not called; happy path → sim passed through.

End-to-end smoke check: Restart simulation-client with an active browser cookie, hit /user/create/1, /user/back, and a Display* route, then check PM2/app logs for zero panics.

Run go build and go vet
