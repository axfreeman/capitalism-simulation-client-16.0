package errors

import (
	"fmt"
	"os"
	"simulation-client/models"
	"time"
)

// 🟢 Helper utility to dump corrupted memory blocks to an offline file
func WriteCorruptionLog(u *models.User, panicErr interface{}, stackTrace []byte) string {
	logFilename := fmt.Sprintf("crash_profile_%d.txt", time.Now().Unix())
	
	// Open or create the text file with write privileges
	file, err := os.OpenFile(logFilename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	if err != nil {
		return "Failed to write diagnostic file"
	}
	defer file.Close()

	// Format a detailed snapshot of the user's active state configuration
	fmt.Fprintf(file, "=== ECONOMIC SIMULATION CORRUPTION REPORT ===\n")
	fmt.Fprintf(file, "Timestamp: %s\n", time.Now().Format(time.RFC3339))
	if u != nil {
		fmt.Fprintf(file, "Username: %s\n", u.UserName)
		fmt.Fprintf(file, "Current Simulation ID: %d\n", u.CurrentSimulationID)
	} else {
		fmt.Fprintf(file, "User Object: NIL\n")
	}
	fmt.Fprintf(file, "\n=== CRITICAL ERROR PROFILE ===\n%v\n", panicErr)
	fmt.Fprintf(file, "\n=== SYSTEM COMPILATION STACK TRACE ===\n%s\n", string(stackTrace))

	return logFilename
}
