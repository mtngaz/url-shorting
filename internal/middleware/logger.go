package middleware

import (
	"fmt"
	"log"
	"time"

	"github.com/fatih/color"
	"github.com/gin-gonic/gin"
)

// LoggerMiddleware создает middleware для цветного логирования каждого запроса
// Логирует: метод, путь, статус ответа, время выполнения, IP клиента
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)

		statusCode := c.Writer.Status()

		var statusColor func(format string, a ...interface{}) string
		switch {
		case statusCode >= 500:
			statusColor = color.New(color.FgRed, color.Bold).SprintfFunc()
		case statusCode >= 400:
			statusColor = color.New(color.FgYellow, color.Bold).SprintfFunc()
		case statusCode >= 300:
			statusColor = color.New(color.FgCyan, color.Bold).SprintfFunc()
		default:
			statusColor = color.New(color.FgGreen, color.Bold).SprintfFunc()
		}

		var methodColor func(format string, a ...interface{}) string
		switch c.Request.Method {
		case "GET":
			methodColor = color.New(color.FgBlue, color.Bold).SprintfFunc()
		case "POST":
			methodColor = color.New(color.FgGreen, color.Bold).SprintfFunc()
		case "PUT":
			methodColor = color.New(color.FgYellow, color.Bold).SprintfFunc()
		case "DELETE":
			methodColor = color.New(color.FgRed, color.Bold).SprintfFunc()
		default:
			methodColor = color.New(color.FgWhite, color.Bold).SprintfFunc()
		}

		// Определяем цвет для длительности
		var durationColor func(format string, a ...interface{}) string
		if duration > 1*time.Second {
			durationColor = color.New(color.FgRed).SprintfFunc()
		} else if duration > 500*time.Millisecond {
			durationColor = color.New(color.FgYellow).SprintfFunc()
		} else {
			durationColor = color.New(color.FgGreen).SprintfFunc()
		}

		// Получаем Request ID из контекста
		requestID, _ := c.Get("request_id")

		logMsg := fmt.Sprintf(
			"[%s] %s %s | %s | %3d | %7v | %s",
			time.Now().Format("2006-01-02 15:04:05"),
			methodColor("%-6s", c.Request.Method),
			c.Request.URL.Path,
			statusColor("%3s", httpStatusText(statusCode)),
			statusCode,
			durationColor("%7v", duration),
			requestID,
		)

		log.Println(logMsg)
	}
}

func httpStatusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "CREATED"
	case 301:
		return "MOVED"
	case 400:
		return "BAD REQ"
	case 404:
		return "NOT FOUND"
	case 409:
		return "CONFLICT"
	case 500:
		return "ERROR"
	default:
		return fmt.Sprintf("%d", code)
	}
}