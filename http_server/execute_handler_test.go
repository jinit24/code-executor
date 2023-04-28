package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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

	for _, req := range [2]*strings.Reader{javaRequest, pythonRequest} {
		// Create a new HTTP request to the /execute endpoint
		req, err := http.NewRequest("POST", "/execute", req)
		if err != nil {
			t.Fatal(err)
		}

		// Create a new HTTP recorder to capture the response
		rr := httptest.NewRecorder()

		// Call the ExecuteHandler function and pass in the recorder and request
		executeHandler(rr, req)

		// Check the status code of the response
		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		fmt.Printf("%+v", rr.Body)
		// Check the content type of the response
		expectedContentType := "application/json"
		if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
			t.Errorf("handler returned unexpected content type: got %v want %v", contentType, expectedContentType)
		}

		// Check the body of the response
		expectedOutput := "Hello, World!"
		var response map[string]string
		if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if strings.Compare(response["output"], expectedOutput) != 0 {
			t.Errorf("handler returned unexpected output: got %v want %v", response["output"], expectedOutput)
		}
	}

}
