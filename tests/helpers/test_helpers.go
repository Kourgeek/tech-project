package helpers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	TestUserEmail    = "buyer@example.com"
	TestUserPassword = "TestPass123!"
	TestSellerEmail  = "seller@example.com"
	TestSellerPass   = "SellerPass123!"
)

func GetProjectRoot(t *testing.T) string {
	if testing.Short() {
		t.Skip("skipping in short mode")
	}

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("unable to get runtime.Caller")
	}
	dir := filepath.Dir(file)
	for dir != filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "SPECIFICATION_SDD.md")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	return filepath.Join(filepath.Dir(dir), "basic_project")
}

func LoadFixture(t *testing.T, filename string) []byte {
	t.Helper()

	projectRoot := GetProjectRoot(t)
	fixturePath := filepath.Join(projectRoot, "tests", "fixtures", filename)

	data, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("failed to read fixture %s: %v", filename, err)
	}
	return data
}

func UnmarshalFixture[T any](t *testing.T, filename string) []T {
	t.Helper()
	data := LoadFixture(t, filename)

	var result []T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal fixture %s: %v", filename, err)
	}
	return result
}

func WaitForService(t *testing.T, ctx context.Context, baseURL string, maxRetries int, delay time.Duration) bool {
	t.Helper()
	client := NewAPIClient()
	client.SetBaseURL(baseURL)

	for i := 0; i < maxRetries; i++ {
		select {
		case <-ctx.Done():
			return false
		default:
			_, err := client.GetHealth(ctx)
			if err == nil {
				return true
			}
			time.Sleep(delay)
		}
	}
	return false
}

func StartTestInfrastructure(t *testing.T) context.CancelFunc {
	t.Helper()

	projectRoot := GetProjectRoot(t)
	composeFile := filepath.Join(projectRoot, "tests", "docker-compose.test.yml")

	ctx, cancel := context.WithCancel(context.Background())

	cmd := exec.CommandContext(ctx, "docker", "compose", "-f", composeFile, "up", "-d")
	cmd.Dir = filepath.Join(projectRoot, "tests")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("docker compose output: %s", string(output))
		t.Logf("warning: failed to start test infrastructure: %v", err)
		cancel()
		return func() {}
	}

	t.Log("Test infrastructure started successfully")

	done := make(chan struct{})
	go func() {
		<-ctx.Done()
		close(done)
	}()

	return func() {
		cancel()
		<-done
		teardown := exec.CommandContext(context.Background(), "docker", "compose", "-f", composeFile, "down", "-v", "--remove-orphans")
		teardown.Dir = filepath.Join(projectRoot, "tests")
		teardown.Output()
		t.Log("Test infrastructure torn down")
	}
}

func SkipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
}

func SkipIfNoDocker(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "info")
	err := cmd.Run()
	if err != nil {
		t.Skip("Docker is not available, skipping integration tests")
	}
}

func AssertStatusCode(t *testing.T, resp interface{ StatusCode int }, expected int) {
	t.Helper()
	if resp.StatusCode != expected {
		t.Errorf("expected status code %d, got %d", expected, resp.StatusCode)
	}
}

func AssertJSONField(t *testing.T, body []byte, field, expectedValue string) {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	val, ok := data[field]
	if !ok {
		t.Errorf("field %q not found in response", field)
		return
	}
	valStr := fmt.Sprintf("%v", val)
	if valStr != expectedValue {
		t.Errorf("field %q: expected %q, got %q", field, expectedValue, valStr)
	}
}

func AssertJSONFieldNotEmpty(t *testing.T, body []byte, field string) {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	val, ok := data[field]
	if !ok {
		t.Errorf("field %q not found in response", field)
		return
	}
	if val == nil {
		t.Errorf("field %q is nil", field)
		return
	}
	str := fmt.Sprintf("%v", val)
	if str == "" || str == "<nil>" {
		t.Errorf("field %q is empty", field)
	}
}

func AssertJSONFieldContains(t *testing.T, body []byte, field, substr string) {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	val, ok := data[field]
	if !ok {
		t.Errorf("field %q not found in response", field)
		return
	}
	valStr := fmt.Sprintf("%v", val)
	if !strings.Contains(valStr, substr) {
		t.Errorf("field %q: expected to contain %q, got %q", field, substr, valStr)
	}
}

func AssertJSONFieldEquals(t *testing.T, body []byte, field string, expected interface{}) {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	val, ok := data[field]
	if !ok {
		t.Errorf("field %q not found in response", field)
		return
	}
	switch e := expected.(type) {
	case string:
		if fmt.Sprintf("%v", val) != e {
			t.Errorf("field %q: expected %q, got %q", field, e, val)
		}
	case float64:
		if v, ok := val.(float64); !ok || v != e {
			t.Errorf("field %q: expected %v, got %v", field, e, val)
		}
	case bool:
		if v, ok := val.(bool); !ok || v != e {
			t.Errorf("field %q: expected %v, got %v", field, e, val)
		}
	case int:
		if v, ok := val.(float64); !ok || int(v) != e {
			t.Errorf("field %q: expected %v, got %v", field, e, val)
		}
	default:
		t.Errorf("unsupported expected type %T for field %q", expected, field)
	}
}

func AssertJSONFieldGreater(t *testing.T, body []byte, field string, minVal float64) {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	val, ok := data[field]
	if !ok {
		t.Errorf("field %q not found in response", field)
		return
	}
	if num, ok := val.(float64); ok {
		if num < minVal {
			t.Errorf("field %q: expected >= %v, got %v", field, minVal, num)
		}
	} else {
		t.Errorf("field %q is not a number, got %T", field, val)
	}
}

func AssertJSONFieldIsMap(t *testing.T, body []byte, field string) {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	val, ok := data[field]
	if !ok {
		t.Errorf("field %q not found in response", field)
		return
	}
	if _, ok := val.(map[string]interface{}); !ok {
		t.Errorf("field %q: expected map, got %T", field, val)
	}
}

func AssertJSONFieldIsArray(t *testing.T, body []byte, field string) {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	val, ok := data[field]
	if !ok {
		t.Errorf("field %q not found in response", field)
		return
	}
	if _, ok := val.([]interface{}); !ok {
		t.Errorf("field %q: expected array, got %T", field, val)
	}
}
