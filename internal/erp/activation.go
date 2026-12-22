package erp

import (
	"myerp/internal/platform"

	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// developerKeyHash is the SHA-256 of the developer key. The key itself is not stored in the app.
const developerKeyHash = "685fac5a02c6cf635ab4192ab40aa78a83c2bd44c1cf37fcc3ff35a9e3c3409b"

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// installMarker ties an activation to this PC and to the current installation.
// The installer writes a new install.id next to the exe on every install.
func installMarker() (string, error) {
	machine, err := platform.MachineID()
	if err != nil {
		return "", err
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	installID, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "install.id"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return sha256Hex(developerKeyHash + "|" + machine + "|" + string(installID)), nil
}

// ActivationStatus reports whether this installation is activated.
func (s *ERPService) ActivationStatus() (map[string]any, error) {
	marker, err := installMarker()
	if err != nil {
		return nil, err
	}
	var saved string
	_ = s.db.QueryRow(`SELECT value FROM app_settings WHERE key='activation_marker'`).Scan(&saved)
	return map[string]any{"activated": saved == marker}, nil
}

// Activate unlocks this installation when the developer key is correct.
func (s *ERPService) Activate(key string) error {
	if sha256Hex(strings.ToUpper(strings.TrimSpace(key))) != developerKeyHash {
		return errors.New("invalid developer key")
	}
	marker, err := installMarker()
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT OR REPLACE INTO app_settings(key,value) VALUES('activation_marker',?)`, marker)
	return err
}

func (s *ERPService) requireActivation() error {
	status, err := s.ActivationStatus()
	if err != nil {
		return err
	}
	if status["activated"] != true {
		return errors.New("this installation is not activated")
	}
	return nil
}
