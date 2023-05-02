package tests

import (
	"code-executor/http_server/handlers"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func Test_executeHandler_Hello_World(t *testing.T) {
	javaRequest := strings.NewReader(`{
		"language": "java",
		"code" : "public class Main {\n  public static void main(String[] args) {\n    System.out.println(\"Hello, World!\");\n  }\n}\n",
		"class_name" : "Main"
	}`)
	pythonRequest := strings.NewReader(`{
		"code": "print('Hello, World!')", 
		"language": "python"
	}`)
	expectedOutput := "Hello, World!\n"

	for _, req := range [2]*strings.Reader{javaRequest, pythonRequest} {
		// Create a new HTTP request to the /execute endpoint
		req, err := http.NewRequest("POST", "/execute", req)
		if err != nil {
			t.Fatal(err)
		}

		// Create a new HTTP recorder to capture the response
		rr := httptest.NewRecorder()

		// Call the ExecuteHandler function and pass in the recorder and request
		handlers.ExecuteHandler(rr, req)

		// Check the status code of the response
		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		// Check the content type of the response
		expectedContentType := "application/json"
		if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
			t.Errorf("handler returned unexpected content type: got %v want %v", contentType, expectedContentType)
		}

		// Check the body of the response
		var response map[string]interface{}
		if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if strings.Compare(fmt.Sprintf("%v", response["output"]), expectedOutput) != 0 {
			t.Errorf("handler returned unexpected output: got %v want %v", response["output"], expectedOutput)
		}
	}
}

func Test_executeHandler_Loop_time(t *testing.T) {
	javaRequest := strings.NewReader(`{
		"language": "java",
		"code" : "class LoopClass {\n\tpublic static void main(String[] args)\n\t{\n\t\tfor (int i = 1; i <= 10000; i++) {\n\t\t\tSystem.out.println(i%2);\n\t\t}\n\t}\n}\n",
		"class_name" : "LoopClass"
	}`)
	pythonRequest := strings.NewReader(`{
		"code": "for x in range(10000):\n\t print(x)", 
		"language": "python"
	}`)
	expectedTimeTaken := 1.0

	for _, req := range [2]*strings.Reader{javaRequest, pythonRequest} {
		// Create a new HTTP request to the /execute endpoint
		req, err := http.NewRequest("POST", "/execute", req)
		if err != nil {
			t.Fatal(err)
		}

		// Create a new HTTP recorder to capture the response
		rr := httptest.NewRecorder()

		// Call the ExecuteHandler function and pass in the recorder and request
		handlers.ExecuteHandler(rr, req)

		// Check the status code of the response
		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		// Check the content type of the response
		expectedContentType := "application/json"
		if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
			t.Errorf("handler returned unexpected content type: got %v want %v", contentType, expectedContentType)
		}

		//Check the body of the response
		var response map[string]interface{}
		if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}

		timeTaken, _ := strconv.ParseFloat(fmt.Sprintf("%v", response["time"]), 64)
		if timeTaken > expectedTimeTaken {
			t.Errorf("handler returned took too long: got %v want %v", timeTaken, expectedTimeTaken)
		}
	}
}
