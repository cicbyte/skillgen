package logic

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type SessionRecord struct {
	SessionID string `json:"session_id"`
	Project   string `json:"project"`
	Mode      string `json:"mode"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func sessionsDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".cicbyte", "skillgen", "sessions")
	}
	return filepath.Join(os.Getenv("USERPROFILE"), ".cicbyte", "skillgen", "sessions")
}

func sessionKey(projectDir string) string {
	name := strings.ToLower(filepath.Base(projectDir))
	name = strings.ReplaceAll(name, " ", "-")
	return name + ".json"
}

func loadSession(projectDir string) string {
	rec, err := loadSessionRecord(projectDir)
	if err != nil {
		return ""
	}
	return rec.SessionID
}

func loadSessionRecord(projectDir string) (*SessionRecord, error) {
	path := filepath.Join(sessionsDir(), sessionKey(projectDir))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rec SessionRecord
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

func saveSession(projectDir, mode, sessionID string) {
	dir := sessionsDir()
	os.MkdirAll(dir, 0755)
	now := time.Now().Format("2006-01-02 15:04:05")
	rec := SessionRecord{
		SessionID: sessionID,
		Project:   projectDir,
		Mode:      mode,
		CreatedAt: now,
		UpdatedAt: now,
	}
	data, _ := json.MarshalIndent(rec, "", "  ")
	os.WriteFile(filepath.Join(dir, sessionKey(projectDir)), data, 0644)
}

func updateSession(projectDir, mode, sessionID string) {
	rec, err := loadSessionRecord(projectDir)
	if err != nil {
		saveSession(projectDir, mode, sessionID)
		return
	}
	rec.SessionID = sessionID
	rec.UpdatedAt = time.Now().Format("2006-01-02 15:04:05")
	data, _ := json.MarshalIndent(rec, "", "  ")
	os.WriteFile(filepath.Join(sessionsDir(), sessionKey(projectDir)), data, 0644)
}

func ListSessions() ([]SessionRecord, error) {
	dir := sessionsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var sessions []SessionRecord
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var rec SessionRecord
		if json.Unmarshal(data, &rec) != nil {
			continue
		}
		sessions = append(sessions, rec)
	}
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt > sessions[j].UpdatedAt
	})
	return sessions, nil
}

func DeleteSession(projectDir string) error {
	path := filepath.Join(sessionsDir(), sessionKey(projectDir))
	return os.Remove(path)
}

func CleanSessions() (int, error) {
	dir := sessionsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if err := os.Remove(filepath.Join(dir, e.Name())); err == nil {
			count++
		}
	}
	return count, nil
}
