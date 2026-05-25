package middleware

import (
	"fmt"
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// Recovery is a middleware that recovers from panics and returns a 500 error
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic with stack trace
				log.Printf("[PANIC RECOVERED] %v\n%s", err, debug.Stack())

				// Return error response
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "Internal server error",
					"message": "An unexpected error occurred",
				})

				// Abort the request
				c.Abort()
			}
		}()

		c.Next()
	}
}

// CustomRecovery provides custom recovery with detailed error information
func CustomRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Get stack trace
				stack := string(debug.Stack())

				// Log detailed error information
				log.Printf("[PANIC RECOVERED]\n"+
					"Error: %v\n"+
					"Method: %s\n"+
					"Path: %s\n"+
					"Client IP: %s\n"+
					"Stack Trace:\n%s",
					err,
					c.Request.Method,
					c.Request.URL.Path,
					c.ClientIP(),
					stack,
				)

				// Determine error message based on error type
				var errorMessage string
				switch e := err.(type) {
				case string:
					errorMessage = e
				case error:
					errorMessage = e.Error()
				default:
					errorMessage = fmt.Sprintf("%v", e)
				}

				// Return error response
				response := gin.H{
					"error":   "Internal server error",
					"message": "An unexpected error occurred. Please try again later.",
				}

				// In development mode, include more details
				if gin.Mode() == gin.DebugMode {
					response["details"] = errorMessage
					response["path"] = c.Request.URL.Path
				}

				c.JSON(http.StatusInternalServerError, response)
				c.Abort()
			}
		}()

		c.Next()
	}
}

// Made with Bob
