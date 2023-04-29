package main

import (
	"bufio"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"io"
	"log"
	"os"
	"os/exec"
	"time"
)

func ifInsideDocker() bool {
	if _, err := os.Stat("/.dockerenv"); os.IsNotExist(err) {
		return false
	}
	return true
}

func createNewUser() (string, error) {
	username := uuid.New().String()
	cmd := exec.Command("adduser", "-D", username)
	err := cmd.Run()
	if err != nil {
		fmt.Println("Error creating user:", err)
		return username, err
	}
	fmt.Println("User", username, "created successfully")
	return username, nil
}

func deleteUser(username string) error {
	cmd := exec.Command("deluser", "--remove-home", username)
	err := cmd.Run()
	if err != nil {
		fmt.Println("Error deleting user:", err)
		return err
	}
	fmt.Println("User", username, "deleted successfully")
	return nil
}

func giveUserPermissions(username string, filename string) error {
	permission := "r-x"
	cmd := exec.Command("setfacl", "-m", fmt.Sprintf("u:%s:%s", username, permission), ".")
	fmt.Printf("Command is :%s\n", cmd.String())
	dir, _ := os.Getwd()
	fmt.Printf("Current dir is :%s\n", dir)
	err := cmd.Run()
	if err != nil {
		fmt.Println("Error setting file permissions:", err)
		return err
	}
	fmt.Println("File permissions updated for", filename)
	return nil
}

// writeCodeToFile writes the code to a temporary file as root user
func writeCodeToFile(code string, name string, language string) (*os.File, string, error) {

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

func executeCommandAndGetError(command string, args string, username string) (string, string) {
	errorString, outputString := "", ""
	cmd := exec.Command("su", username, "-c", fmt.Sprintf("%s %s", command, args))
	if !ifInsideDocker() {
		cmd = exec.Command(command, args)
	}

	stderr, _ := cmd.StderrPipe()
	stdout, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	scanner := bufio.NewScanner(stderr)
	for scanner.Scan() {
		errorString += scanner.Text()
	}

	scanner = bufio.NewScanner(stdout)
	for scanner.Scan() {
		outputString += scanner.Text()
	}

	return outputString, errorString
}

// executeCode executes the code based on the specified language
func executeCode(language string, codeFile *os.File, username string) (string, float64, error) {
	var output, errorString string
	startTime := time.Now()
	switch language {
	case "java":
		output, errorString = executeCommandAndGetError("java", codeFile.Name(), username) // compile the Java code
	case "python":
		output, errorString = executeCommandAndGetError("python3", codeFile.Name(), username)
	default:
		return "", float64(time.Now().Sub(startTime)) / 1e9, errors.New(fmt.Sprintf("Unsuppported langauge %s", language))
	}

	timeTaken := float64(time.Now().Sub(startTime)) / 1e9
	if errorString != "" {
		return "", timeTaken, errors.New(errorString)
	}
	return output, timeTaken, nil
}
