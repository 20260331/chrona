package cli

import (
	"encoding/json"
	"fmt"
	"github.com/chrona/chrona/internal/domain"
	"os"
)

func UpdateTask(client Client, id, file string, version int64) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var task domain.Task
	if err = json.Unmarshal(raw, &task); err != nil {
		return err
	}
	var out any
	err = clientWithVersion(client, "PATCH", "/api/v1/tasks/"+id, task, version, &out)
	if err == nil {
		return Print(out)
	}
	return err
}
func DeleteTask(client Client, id string, cancel bool) error {
	path := "/api/v1/tasks/" + id
	if cancel {
		path += "?cancel_pending=true"
	}
	var out any
	err := client.Do("DELETE", path, nil, &out)
	if err != nil {
		return err
	}
	return nil
}
func clientWithVersion(client Client, method, path string, body any, version int64, out any) error {
	if version < 1 {
		return fmt.Errorf("version must be positive")
	}
	return client.DoHeaders(method, path, body, map[string]string{"If-Match": fmt.Sprint(version)}, out)
}
