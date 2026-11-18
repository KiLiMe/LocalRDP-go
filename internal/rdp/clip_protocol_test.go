package rdp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClipPacketRejectsOtherRunOrDirection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "message.json")
	packet := clipPacket{Run: "current", Source: clipRoleHost, ID: "one", Paths: []string{`C:\a.txt`}}
	for _, tc := range []struct {
		name, run string
		role      int
		valid     bool
	}{
		{"correct", "current", clipRoleChild, true},
		{"old run", "previous", clipRoleChild, false},
		{"own direction", "current", clipRoleHost, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := writeClipJSON(path, packet); err != nil {
				t.Fatal(err)
			}
			_, err := readClipPacket(path, tc.run, tc.role)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
		})
	}
}

func TestClipPacketRejectsPartialOrEmptyData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "message.json")
	for _, data := range []string{`{"run":`, `{"run":"current","source":1,"id":"one","paths":[]}`, `{"run":"current","source":1,"id":"one","paths":[""]}`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readClipPacket(path, "current", clipRoleChild); err == nil {
			t.Fatalf("accepted %s", data)
		}
	}
}

func TestClipReplaceKeepsLastCompletePacket(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "message.json")
	for _, id := range []string{"one", "two", "three"} {
		packet := clipPacket{Run: "current", Source: clipRoleHost, ID: id, Paths: []string{`C:\中文 文件.txt`}}
		if err := writeClipJSON(path, packet); err != nil {
			t.Fatal(err)
		}
		got, err := readClipPacket(path, "current", clipRoleChild)
		if err != nil || got.ID != id || got.Paths[0] != packet.Paths[0] {
			t.Fatalf("got=%+v, error=%v", got, err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("temporary files remain: %v, %v", entries, err)
	}
}
