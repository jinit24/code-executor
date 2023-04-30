package security_test

import (
	"encoding/json"
	"fmt"
	"gotest.tools/v3/assert"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Define the Docker image name
const imageName = "http_server"

// Define the port mapping from host to container
const portMapping = "8080:8080"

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
			defer func(Body io.ReadCloser) {
				err := Body.Close()
				if err != nil {
					fmt.Errorf("failed to close body")
				}
			}(resp.Body)
			// Check if the response status code is 200 OK
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var response map[string]interface{}
			err := json.NewDecoder(resp.Body).Decode(&response)
			if err != nil {
				panic(err)
			}
			fmt.Printf("%+v", response)
			//Check the body of the response
			if strings.Compare(fmt.Sprintf("%v", response["output"]), expectedOutput) != 0 {
				t.Errorf("handler returned unexpected output: got %v want %v", response["output"], expectedOutput)
			}
		})
	}

	t.Run("Teardown", func(t *testing.T) {
		teardown()
	})

}

func setup() {
	// Build the Docker image
	cmd := exec.Command("docker", "build", "-t", imageName, "..")
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Errorf("failed to build Docker image: %s", string(output))
	}

	fmt.Printf("Docker image built!\n")
	// Run the Docker image
	cmd = exec.Command("docker", "run", "-p", portMapping, imageName)
	err = cmd.Start()
	if err != nil {
		fmt.Errorf("failed to run Docker image: %s", string(output))
	}
	fmt.Printf("Docker image Running!\n")
	time.Sleep(5 * time.Second)
}

func sendRequestAndValidateResponse(request io.Reader) *http.Response {
	url := fmt.Sprintf("http://%s:%s/execute", host, strings.Split(portMapping, ":")[0])
	fmt.Printf("Sending a post request\n!")

	// Make a POST request to the web server
	resp, err := http.Post(url, "application/json", request)
	if err != nil {
		fmt.Errorf("failed to make HTTP request: %s", err)
	}
	return resp
}

func teardown() {
	// Delete the Docker image
	//cmd := exec.Command("docker", "rmi", fmt.Sprintf("$(docker images | grep '%s')", imageName))
	//fmt.Printf("%s", cmd.String())
	//output, err := cmd.CombinedOutput()
	//if err != nil {
	//	log.Fatalf("Error deleting Docker container: %v and :%v", err, string(output))
	//}
	//log.Printf("Docker container %s deleted", imageName)
}
