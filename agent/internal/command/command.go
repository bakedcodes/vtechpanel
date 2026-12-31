package command

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Command represents a command received from the backend
type Command struct {
	ID     string `json:"id"`
	Type   string `json:"type"`   // exec, read_file, write_file, get_status, heartbeat
	Args   string `json:"args"`   // JSON-encoded arguments
}

// Result represents the result of a command execution
type Result struct {
	CommandID string `json:"command_id"`
	Success   bool   `json:"success"`
	Output    string `json:"output"`
	Error     string `json:"error,omitempty"`
}

// ExecArgs are arguments for exec commands
type ExecArgs struct {
	Command string   `json:"command"`   // evilginx CLI subcommand
	Args    []string `json:"args"`      // additional arguments
}

// ReadFileArgs are arguments for read_file commands
type ReadFileArgs struct {
	Path string `json:"path"`
}

// WriteFileArgs are arguments for write_file commands
type WriteFileArgs struct {
	Path string `json:"path"`
	Data string `json:"data"`
}

// Evilginx represents the evilginx2 CLI interface
type Evilginx struct {
	Binary     string
	ConfigDir  string
}

// NewEvilginx creates a new evilginx controller
func NewEvilginx(binary, configDir string) *Evilginx {
	return &Evilginx{
		Binary:    binary,
		ConfigDir: configDir,
	}
}

// Exec runs an evilginx CLI command
func (e *Evilginx) Exec(cmd string, args ...string) (string, error) {
	allArgs := append([]string{cmd}, args...)
	c := exec.Command(e.Binary, allArgs...)
	output, err := c.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("command failed: %w", err)
	}
	return string(output), nil
}

// ReadFile reads a file from the evilginx config directory or absolute path
func (e *Evilginx) ReadFile(path string) (string, error) {
	// If path is relative, resolve against config dir
	if !filepath.IsAbs(path) {
		path = filepath.Join(e.ConfigDir, path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteFile writes data to a file
func (e *Evilginx) WriteFile(path, data string) error {
	if !filepath.IsAbs(path) {
		path = filepath.Join(e.ConfigDir, path)
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	return os.WriteFile(path, []byte(data), 0600)
}

// GetStatus returns evilginx2 status information
func (e *Evilginx) GetStatus() (map[string]interface{}, error) {
	status := make(map[string]interface{})

	// Check if evilginx binary exists
	if _, err := os.Stat(e.Binary); os.IsNotExist(err) {
		status["binary_found"] = false
		status["error"] = "evilginx binary not found"
		return status, nil
	}
	status["binary_found"] = true

	// Try to get version
	output, err := e.Exec("version")
	if err != nil {
		status["version_error"] = err.Error()
	} else {
		status["version"] = strings.TrimSpace(output)
	}

	// List phishlets
	output, err = e.Exec("phishlets", "list")
	if err != nil {
		status["phishlets_error"] = err.Error()
	} else {
		status["phishlets"] = strings.TrimSpace(output)
	}

	return status, nil
}

// ProcessCommand processes a command and returns a result
func ProcessCommand(cmd Command, evilginx *Evilginx) Result {
	result := Result{
		CommandID: cmd.ID,
		Success:   false,
	}

	switch cmd.Type {
	case "exec":
		var args ExecArgs
		if err := json.Unmarshal([]byte(cmd.Args), &args); err != nil {
			result.Error = fmt.Sprintf("invalid args: %v", err)
			return result
		}
		output, err := evilginx.Exec(args.Command, args.Args...)
		if err != nil {
			result.Error = err.Error()
			result.Output = output
			return result
		}
		result.Output = output
		result.Success = true

	case "read_file":
		var args ReadFileArgs
		if err := json.Unmarshal([]byte(cmd.Args), &args); err != nil {
			result.Error = fmt.Sprintf("invalid args: %v", err)
			return result
		}
		content, err := evilginx.ReadFile(args.Path)
		if err != nil {
			result.Error = err.Error()
			return result
		}
		result.Output = content
		result.Success = true

	case "write_file":
		var args WriteFileArgs
		if err := json.Unmarshal([]byte(cmd.Args), &args); err != nil {
			result.Error = fmt.Sprintf("invalid args: %v", err)
			return result
		}
		if err := evilginx.WriteFile(args.Path, args.Data); err != nil {
			result.Error = err.Error()
			return result
		}
		result.Output = "ok"
		result.Success = true

	case "get_status":
		status, err := evilginx.GetStatus()
		if err != nil {
			result.Error = err.Error()
			return result
		}
		data, _ := json.Marshal(status)
		result.Output = string(data)
		result.Success = true

	case "heartbeat":
		result.Output = "pong"
		result.Success = true

	default:
		result.Error = fmt.Sprintf("unknown command type: %s", cmd.Type)
	}

	return result
}

// Ensure io is used
var _ = io.EOF
