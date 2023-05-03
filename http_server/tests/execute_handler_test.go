package tests

import (
	"encoding/json"
	"fmt"
	"github.com/jinit24/code-executor/http_server/handlers"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_executeHandler(t *testing.T) {
	testCases := []struct {
		name              string
		requestBody       string
		expectedOutput    string
		expectedTimeTaken float64
	}{
		{
			name: "Hello World (Java)",
			requestBody: `{
				"language": "java",
				"code" : "public class Main {\n  public static void main(String[] args) {\n    System.out.println(\"Hello, World!\");\n  }\n}\n",
				"class_name" : "Main"
			}`,
			expectedOutput: "Hello, World!\n",
		},
		{
			name: "Hello World (Python)",
			requestBody: `{
				"code": "print('Hello, World!')", 
				"language": "python"
			}`,
			expectedOutput: "Hello, World!\n",
		},
		{
			name: "Loop (Java)",
			requestBody: `{
				"language": "java",
				"code" : "class LoopClass {\n\tpublic static void main(String[] args)\n\t{\n\t\tfor (int i = 1; i <= 10000; i++) {\n\t\t\tSystem.out.println(i%2);\n\t\t}\n\t}\n}\n",
				"class_name" : "LoopClass"
			}`,
			expectedTimeTaken: 1.0,
		},
		{
			name: "Loop (Python)",
			requestBody: `{
				"code": "for x in range(10000):\n\t print(x)", 
				"language": "python"
			}`,
			expectedTimeTaken: 1.0,
		},
		{
			name: "Test with Input (Python)",
			requestBody: `{
				"language": "python",
				"code": "username = input()\nname = input()\nprint(\"name is: \" + username)\nprint(\"Username is: \" + name)\n",
				"input" : "user1\nuser2"
			}`,
			expectedOutput: "name is: user1\nUsername is: user2\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/execute", strings.NewReader(tc.requestBody))
			rr := httptest.NewRecorder()

			handlers.ExecuteHandler(rr, req)

			// Check the status code of the response
			assert.Equal(t, http.StatusOK, rr.Code, "handler returned wrong status code")

			// Check the content type of the response
			assert.Equal(t, "application/json", rr.Header().Get("Content-Type"), "handler returned unexpected content type")

			// Check the body of the response
			var response map[string]interface{}
			err := json.Unmarshal(rr.Body.Bytes(), &response)
			assert.NoError(t, err, "error unmarshalling response body")

			if tc.expectedOutput != "" {
				assert.Equal(t, tc.expectedOutput, fmt.Sprintf("%v", response["output"]), "handler returned unexpected output")
			}

			if tc.expectedTimeTaken > 0 {
				timeTaken, err := strconv.ParseFloat(fmt.Sprintf("%v", response["time"]), 64)
				assert.NoError(t, err, "error parsing response time")
				assert.LessOrEqual(t, timeTaken, tc.expectedTimeTaken, "handler took too long")
			}
		})
	}
}
