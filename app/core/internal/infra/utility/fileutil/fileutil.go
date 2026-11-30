package fileutil

import (
	"fmt"
	"os"

	"log/slog"
)

var logger = slog.Default()

func GetWorkingDirectory() string {
	root, err := os.Getwd()
	if err != nil {
		logger.Warn(fmt.Sprintf("[InitConfig] Failed to get current working directory: %v", err))
		root = os.Getenv("PWD")
	}
	return root
}
