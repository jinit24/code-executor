package utils

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/google/uuid"
)

func InsideDocker() bool {
	if _, err := os.Stat("/.dockerenv"); os.IsNotExist(err) {
		return false
	}
	return true
}

func CreateNewUser() (string, error) {
	username := uuid.New().String()
	cmd := exec.Command("adduser", "-D", username)
	_, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("Error creating user:", err)
		return username, err
	}
	// fmt.Println("User", username, "created successfully")
	return username, nil
}

func DeleteUser(username string) error {
	cmd := exec.Command("deluser", "--remove-home", username)
	_, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("Error deleting user:", err)
		return err
	}
	//fmt.Println("User", username, "deleted successfully")
	return nil
}

func GiveUserPermissions(username string, filename string) error {
	permission := "r-x"
	cmd := exec.Command("setfacl", "-m", fmt.Sprintf("u:%s:%s", username, permission), ".")
	//fmt.Printf("Command is :%s\n", cmd.String())
	_, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("Error setting file permissions:", err)
		return err
	}
	//fmt.Println("File permissions updated for", filename)
	return nil
}

// WriteCodeToFile writes the code to a temporary file as root user
func WriteCodeToFile(code string, name string, language string) (*os.File, string, error) {

	ext, err := getFileExtension(language)
	if err != nil {
		return nil, "", err
	}

	if name == "" && ext == ".java" {
		return nil, "", errors.New("class name required for java")
	}

	// Create a temporary Directory and change working directory to that
	// Each execution has its own directory to work with
	tempDirectory, err := os.MkdirTemp("", "*")
	if err != nil {
		return nil, tempDirectory, err
	}

	err = os.Chdir(tempDirectory)
	if err != nil {
		return nil, tempDirectory, err
	}

	codeFile, err := os.Create(fmt.Sprintf("%s%s", name, ext))
	if err != nil {
		return nil, tempDirectory, err
	}
	_, err = io.WriteString(codeFile, code)
	if err != nil {
		return nil, tempDirectory, err
	}
	return codeFile, tempDirectory, nil
}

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

func executeCommandAndGetError(command string, args string, input string, username string) (string, error) {
	cmd := exec.Command("su", username, "-c", fmt.Sprintf("%s %s", command, args))
	if !InsideDocker() {
		cmd = exec.Command(command, args)
	}
	cmd.Stdin = strings.NewReader(input)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// ExecuteCode executes the code based on the specified language
func ExecuteCode(language string, codeFile *os.File, input string, username string) (string, float64, error) {
	var output string
	var err error
	startTime := time.Now()
	switch language {
	case "java":
		output, err = executeCommandAndGetError("java", codeFile.Name(), input, username) // compile the Java code
	case "python":
		output, err = executeCommandAndGetError("python3", codeFile.Name(), input, username)
	default:
		return "", float64(time.Since(startTime)) / 1e9, errors.New(fmt.Sprintf("Unsuppported langauge %s", language))
	}
	timeTaken := float64(time.Since(startTime)) / 1e9
	return output, timeTaken, err
}
