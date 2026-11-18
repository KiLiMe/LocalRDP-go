package rdp

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type clipConfig struct {
	Dir string
	Run string
}
type clipPacket struct {
	Run    string   `json:"run"`
	Source int      `json:"source"`
	ID     string   `json:"id"`
	Paths  []string `json:"paths"`
}
type clipReady struct {
	Run     string
	PID     uint32
	Session uint32
}

func clipID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(id[:]), nil
}

func (c clipConfig) paths(role int) (string, string) {
	host := filepath.Join(c.Dir, "to-child.json")
	child := filepath.Join(c.Dir, "to-parent.json")
	if role == clipRoleHost {
		return host, child
	}
	return child, host
}
func (c clipConfig) readyPath() string { return filepath.Join(c.Dir, "child-ready.json") }

func readClipPacket(path, run string, role int) (clipPacket, error) {
	var packet clipPacket
	data, err := os.ReadFile(path)
	if err != nil {
		return packet, err
	}
	if err := json.Unmarshal(data, &packet); err != nil {
		return packet, err
	}
	if packet.Run != run || packet.Source != 3-role || packet.ID == "" || len(packet.Paths) == 0 {
		return packet, fmt.Errorf("无效的文件剪贴板报文")
	}
	for _, path := range packet.Paths {
		if path == "" {
			return packet, fmt.Errorf("空文件剪贴板路径")
		}
	}
	return packet, nil
}

func writeClipJSON(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".clip-*")
	if err != nil {
		return err
	}
	temp := file.Name()
	defer os.Remove(temp)
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	// Both names are in the same directory; readers only see complete JSON.
	return os.Rename(temp, path)
}

func (c clipConfig) childReady(sid uint32) bool {
	data, err := os.ReadFile(c.readyPath())
	if err != nil {
		return false
	}
	var ready clipReady
	if json.Unmarshal(data, &ready) != nil || ready.Run != c.Run || ready.Session != sid || ready.PID == 0 || !processAlive(ready.PID) {
		return false
	}
	actual, ok := processSessionID(ready.PID)
	return ok && actual == sid
}

// Only remove this run's known files, never recursively delete a directory
// supplied through the helper command line.
func cleanupClipFiles(config clipConfig) {
	out, in := config.paths(clipRoleHost)
	for _, path := range []string{out, in, config.readyPath()} {
		_ = os.Remove(path)
	}
	_ = os.Remove(config.Dir)
}
