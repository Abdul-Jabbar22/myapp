package erp

import (
	"errors"
	"strconv"
	"strings"
)

var businessKeys = []string{"business_name", "business_address", "business_phone", "business_logo"}

func validImage(data string) bool {
	return data == "" || (len(data) < 700_000 && (strings.HasPrefix(data, "data:image/png;base64,") || strings.HasPrefix(data, "data:image/jpeg;base64,")))
}

func (s *ERPService) setting(key string) (value string) {
	_ = s.db.QueryRow(`SELECT value FROM app_settings WHERE key=?`, key).Scan(&value)
	return
}

// Profile returns the business details and the signed-in user's picture.
func (s *ERPService) Profile() (map[string]any, error) {
	user := s.CurrentUser()
	if user == nil {
		return nil, errors.New("authentication required; please sign in")
	}
	out := map[string]any{"user_name": user["name"], "avatar": s.setting("avatar_" + strconv.FormatInt(intValue(user["id"]), 10))}
	for _, key := range businessKeys {
		out[key] = s.setting(key)
	}
	return out, nil
}

// SaveMyProfile updates the signed-in user's name and picture.
func (s *ERPService) SaveMyProfile(name, avatar string) error {
	user := s.CurrentUser()
	if user == nil {
		return errors.New("authentication required; please sign in")
	}
	name = strings.TrimSpace(name)
	if name == "" || !validImage(avatar) {
		return errors.New("enter a name and choose a PNG or JPG picture")
	}
	id := intValue(user["id"])
	if _, err := s.db.Exec(`UPDATE users SET name=? WHERE id=?`, name, id); err != nil {
		return err
	}
	_, err := s.db.Exec(`INSERT OR REPLACE INTO app_settings(key,value) VALUES(?,?)`, "avatar_"+strconv.FormatInt(id, 10), avatar)
	return err
}

// SaveBusinessProfile updates the company details used across the app and on receipts.
func (s *ERPService) SaveBusinessProfile(name, address, phone, logo string) error {
	if err := s.require("users.edit"); err != nil {
		return err
	}
	if strings.TrimSpace(name) == "" || !validImage(logo) {
		return errors.New("enter a company name and choose a PNG or JPG logo")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, value := range []string{strings.TrimSpace(name), strings.TrimSpace(address), strings.TrimSpace(phone), logo} {
		if _, err = tx.Exec(`INSERT OR REPLACE INTO app_settings(key,value) VALUES(?,?)`, businessKeys[i], value); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	s.recordAudit("edit", "settings", 0, "business profile saved")
	return nil
}
