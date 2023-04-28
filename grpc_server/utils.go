package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// getFileExtension returns the file extension based on the language
func getFileExtension(language string) (string, error) {
	switch language {
	case "java":
		return ".java", nil
	case "python":
		return ".py", nil
	default:
		return "", fmt.Errorf("unsupported language")
	}
}

// createTemporaryFile creates a temporary file with the specified extension
func createTemporaryFile(ext string) (*os.File, error) {
	return os.CreateTemp("", "code.*"+ext)
}

// writeCodeToFile writes the code to the specified file
func writeCodeToFile(file *os.File, code string) error {
	_, err := file.WriteString(code)
	return err
}

// buildCommand builds the command to execute based on the language
func buildCommand(language string, filename string) (*exec.Cmd, error) {
	switch language {
	case "java":
		classFile := strings.TrimSuffix(filename, filepath.Ext(filename)) + ".class"
		return exec.Command("javac", filename), os.Remove(classFile)
	case "python":
		return exec.Command("python3", filename), nil
	default:
		return nil, fmt.Errorf("unsupported language")
	}
}
