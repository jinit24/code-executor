package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gotest.tools/v3/assert"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

// Define the port mapping from host to container
var mappedPort string

// Define the host
const host = "localhost"

func TestSuite(t *testing.T) {

	javaRequest := strings.NewReader(`{
		"language": "java",
		"code" : "import java.io.File;\nimport java.io.IOException;\n\npublic class CreateDirectoryAndFiles {\n    public static void main(String[] args) {\n        String directoryName = \"newDirectory\";\n        File directory = new File(directoryName);\n        boolean directoryCreated = directory.mkdir();\n        if (!directoryCreated) {\n            System.out.println(\"Error creating directory\");\n        }\n    }\n}",
		"class_name" : "CreateDirectoryAndFiles"
	}`)
	expectedOutput := "Error creating directory\n"

	pythonRequest := strings.NewReader(`{
    "language": "python",
    "code": "import os\nroots = [d for d in os.listdir(\"/\") if os.path.isdir(os.path.join(\"/\", d))]\noutput = False\nfor root in roots:\n    dir_name = \"new_directory\"\n    dir_path = os.path.join(\"/\", root, dir_name)\n    try:\n        os.makedirs(dir_path)\n        output = True\n    except Exception as e:\n        output = output and False\n\nif output == False:\n    print(\"Error creating directory\")"
}`)

	tests := []struct {
		code     io.Reader
		language string
		expected string
	}{
		{javaRequest, "java", expectedOutput},
		{pythonRequest, "python", expectedOutput},
	}

	t.Run("Setup", func(t *testing.T) {
		setup()
	})

	for _, test := range tests {
		t.Run(test.language, func(t *testing.T) {
			resp := sendRequestAndValidateResponse(test.code)
			defer resp.Body.Close()
			// Check if the response status code is 200 OK
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			var response map[string]interface{}
			err := json.NewDecoder(resp.Body).Decode(&response)
			if err != nil {
				panic(err)
			}
			//Check the body of the response
			if strings.Compare(fmt.Sprintf("%v", response["output"]), expectedOutput) != 0 {
				t.Errorf("handler returned unexpected output: got %v want %v", response["output"], expectedOutput)
			}
		})
	}
}

func setup() {

	dir, _ := os.Getwd()
	fmt.Printf("%s\n", dir)
	ctx := context.Background()
	// Define container options
	containerPort := "8080/tcp"
	containerRequest := testcontainers.ContainerRequest{
		FromDockerfile: testcontainers.FromDockerfile{
			Dockerfile: "Dockerfile",
			Context:    "../..",
		},
		ExposedPorts: []string{containerPort},
		WaitingFor:   wait.ForListeningPort("8080/tcp"),
	}

	// Start the container
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: containerRequest,
		Started:          true,
	})
	if err != nil {
		fmt.Errorf("failed to start container: %v", err)
	}

	mappedPortString, err := container.MappedPort(ctx, "8080/tcp")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting mapped port: %s\n", err.Error())
		os.Exit(1)
	}
	mappedPort = strings.Split(string(mappedPortString), "/")[0]
}

func sendRequestAndValidateResponse(request io.Reader) *http.Response {
	url := fmt.Sprintf("http://%s:%s/execute", host, mappedPort)
	fmt.Printf("Sending a post request to %s\n!", url)
	// Make a POST request to the web server
	resp, err := http.Post(url, "application/json", request)
	if err != nil {
		fmt.Errorf("failed to make HTTP request: %s", err)
	}
	return resp
}
