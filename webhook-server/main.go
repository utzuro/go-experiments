package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {

	logFile, err := os.OpenFile("log.json", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		panic(err)
	}
	defer logFile.Close()

	writer := io.MultiWriter(os.Stdout, logFile)

	logger := slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	r := gin.Default()
	ctx := context.Background()
	r.Any("/*path", func(c *gin.Context) {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			slog.ErrorContext(ctx, "failed to read request body", "error", err)
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "failed to read request body",
			})
			return
		}

		slog.InfoContext(ctx, "received webhook request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"query", c.Request.URL.RawQuery,
			"headers", c.Request.Header,
			"body", string(body),
		)

		c.JSON(http.StatusOK, gin.H{
			"message": "ack",
		})
	})

	if err := r.Run(); err != nil {
		slog.ErrorContext(ctx, "failed to run server", "error", err)
	}
}
