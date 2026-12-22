package erp

import (
	"myerp/internal/platform"

	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const googleAuthURL = "https://accounts.google.com/o/oauth2/v2/auth"
const googleTokenURL = "https://oauth2.googleapis.com/token"
const driveAPI = "https://www.googleapis.com/drive/v3"
const driveUploadAPI = "https://www.googleapis.com/upload/drive/v3"
const driveScope = "https://www.googleapis.com/auth/drive.file"

type cloudSecrets struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	TokenExpiry      time.Time `json:"token_expiry"`
	BackupPassphrase string    `json:"backup_passphrase"`
	RecoverySalt     string    `json:"recovery_salt"`
	GoogleEmail      string    `json:"google_email"`
}
type CloudBackupStatus struct {
	Configured          bool   `json:"configured"`
	ClientID            string `json:"client_id"`
	Connected           bool   `json:"connected"`
	RecoveryPasswordSet bool   `json:"recovery_password_set"`
	GoogleEmail         string `json:"google_email"`
	ScheduleHours       int    `json:"schedule_hours"`
	ScheduleEnabled     bool   `json:"schedule_enabled"`
	LastBackup          string `json:"last_backup"`
	LastError           string `json:"last_error"`
	BackupCount         int    `json:"backup_count"`
}
type DriveBackup struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	CreatedTime string `json:"createdTime"`
	Size        string `json:"size"`
}
type driveFileList struct {
	Files []DriveBackup `json:"files"`
}
type oauthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type CloudBackup struct {
	service     *ERPService
	secretsPath string
	mu          sync.Mutex
	secrets     cloudSecrets
	lastErr     string
}

func newCloudBackup(s *ERPService) (*CloudBackup, error) {
	c := &CloudBackup{service: s, secretsPath: filepath.Join(filepath.Dir(s.dbPath), "cloud-backup.secrets")}
	if raw, err := os.ReadFile(c.secretsPath); err == nil {
		plain, decErr := platform.UnprotectSecret(raw)
		if decErr != nil {
			c.lastErr = fmt.Sprintf("Saved Google credentials could not be opened on this Windows account: %v. Reconnect Google Drive.", decErr)
			return c, nil
		}
		if err = json.Unmarshal(plain, &c.secrets); err != nil {
			c.lastErr = "Saved cloud credentials are damaged. Reconnect Google Drive and set the recovery password again."
			return c, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return c, nil
}
func (c *CloudBackup) saveSecretsLocked() error {
	b, err := json.Marshal(c.secrets)
	if err != nil {
		return err
	}
	protected, err := platform.ProtectSecret(b)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(c.secretsPath), 0700); err != nil {
		return err
	}
	tmp := c.secretsPath + ".tmp"
	if err = os.WriteFile(tmp, protected, 0600); err != nil {
		return err
	}
	// os.Rename does not replace an existing destination on Windows.
	if err = os.Remove(c.secretsPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, c.secretsPath)
}
func (c *CloudBackup) getSetting(key, fallback string) string {
	var v string
	if c.service.db.QueryRow(`SELECT value FROM app_settings WHERE key=?`, key).Scan(&v) != nil || v == "" {
		return fallback
	}
	return v
}
func (c *CloudBackup) setSetting(key, value string) error {
	_, err := c.service.db.Exec(`INSERT INTO app_settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}
func (c *CloudBackup) Status() (CloudBackupStatus, error) {
	var st CloudBackupStatus
	st.ClientID = c.getSetting("google_client_id", "")
	st.Configured = st.ClientID != ""
	st.ScheduleHours = 24
	if v := c.getSetting("backup_schedule_hours", "24"); v != "" {
		fmt.Sscan(v, &st.ScheduleHours)
	}
	c.mu.Lock()
	st.Connected = c.secrets.RefreshToken != ""
	st.GoogleEmail = c.secrets.GoogleEmail
	st.RecoveryPasswordSet = c.secrets.BackupPassphrase != ""
	st.LastError = c.lastErr
	c.mu.Unlock()
	st.ScheduleEnabled = c.getSetting("backup_schedule_enabled", "false") == "true"
	st.LastBackup = c.getSetting("cloud_last_backup", "")
	files, err := c.listDriveFiles(context.Background())
	if err == nil {
		st.BackupCount = len(files)
	} else if st.Connected {
		st.LastError = err.Error()
	}
	return st, nil
}
func (c *CloudBackup) ConfigureGoogle(clientID, clientSecret string) error {
	if !strings.Contains(clientID, ".apps.googleusercontent.com") {
		return errors.New("enter a valid Google OAuth Desktop client ID")
	}
	if strings.TrimSpace(clientSecret) != "" {
		if err := c.setSetting("google_client_secret", strings.TrimSpace(clientSecret)); err != nil {
			return err
		}
	}
	return c.setSetting("google_client_id", strings.TrimSpace(clientID))
}
func (c *CloudBackup) ConnectGoogle() (string, error) {
	clientID := c.getSetting("google_client_id", "")
	if clientID == "" {
		return "", errors.New("save your Google OAuth client ID first")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer ln.Close()
	stateBytes := make([]byte, 24)
	if _, err = rand.Read(stateBytes); err != nil {
		return "", err
	}
	state := base64.RawURLEncoding.EncodeToString(stateBytes)
	verifierBytes := make([]byte, 32)
	if _, err = rand.Read(verifierBytes); err != nil {
		return "", err
	}
	verifier := base64.RawURLEncoding.EncodeToString(verifierBytes)
	challengeHash := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(challengeHash[:])
	redirect := "http://" + ln.Addr().String() + "/"
	result := make(chan url.Values, 1)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("state") != state {
			http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
			return
		}
		if r.URL.Query().Get("error") != "" {
			http.Error(w, "Google authorization was denied. You can close this window.", http.StatusBadRequest)
			result <- url.Values{"error": {r.URL.Query().Get("error")}}
			return
		}
		fmt.Fprintln(w, "MyERP Google Drive connected. You can close this browser window and return to MyERP.")
		result <- r.URL.Query()
	})}
	go srv.Serve(ln)
	defer srv.Shutdown(context.Background())
	u, _ := url.Parse(googleAuthURL)
	q := u.Query()
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirect)
	q.Set("response_type", "code")
	q.Set("scope", driveScope+" https://www.googleapis.com/auth/userinfo.email")
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("state", state)
	u.RawQuery = q.Encode()
	if err = openBrowser(u.String()); err != nil {
		return "", fmt.Errorf("open browser: %w", err)
	}
	var callback url.Values
	select {
	case callback = <-result:
	case <-time.After(3 * time.Minute):
		return "", errors.New("Google sign-in timed out; try again")
	}
	if callback.Get("error") != "" {
		return "", fmt.Errorf("Google authorization failed: %s", callback.Get("error"))
	}
	secret := c.getSetting("google_client_secret", "")
	tok, err := c.exchangeCode(callback.Get("code"), clientID, secret, redirect, verifier)
	if err != nil {
		return "", err
	}
	profile := map[string]string{}
	req, _ := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		defer resp.Body.Close()
		_ = json.NewDecoder(resp.Body).Decode(&profile)
	}
	c.mu.Lock()
	c.secrets.AccessToken = tok.AccessToken
	c.secrets.RefreshToken = tok.RefreshToken
	c.secrets.TokenExpiry = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	c.secrets.GoogleEmail = profile["email"]
	if c.secrets.RecoverySalt == "" {
		salt := make([]byte, 16)
		if _, err = rand.Read(salt); err != nil {
			c.mu.Unlock()
			return "", err
		}
		c.secrets.RecoverySalt = base64.StdEncoding.EncodeToString(salt)
	}
	err = c.saveSecretsLocked()
	email := c.secrets.GoogleEmail
	c.mu.Unlock()
	if err != nil {
		return "", err
	}
	return email, nil
}
func (c *CloudBackup) exchangeCode(code, clientID, clientSecret, redirect, verifier string) (oauthTokenResponse, error) {
	var t oauthTokenResponse
	form := url.Values{"code": {code}, "client_id": {clientID}, "redirect_uri": {redirect}, "grant_type": {"authorization_code"}, "code_verifier": {verifier}}
	if clientSecret != "" {
		form.Set("client_secret", clientSecret)
	}
	resp, err := http.PostForm(googleTokenURL, form)
	if err != nil {
		return t, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return t, fmt.Errorf("Google token exchange: %s", b)
	}
	err = json.NewDecoder(resp.Body).Decode(&t)
	if err == nil && t.RefreshToken == "" {
		err = errors.New("Google did not return a refresh token; disconnect the app in Google Account permissions and connect again")
	}
	return t, err
}
func (c *CloudBackup) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.secrets.RefreshToken == "" {
		return "", errors.New("connect a Google account first")
	}
	if time.Now().Before(c.secrets.TokenExpiry.Add(-90*time.Second)) && c.secrets.AccessToken != "" {
		return c.secrets.AccessToken, nil
	}
	form := url.Values{"client_id": {c.getSetting("google_client_id", "")}, "refresh_token": {c.secrets.RefreshToken}, "grant_type": {"refresh_token"}}
	if sec := c.getSetting("google_client_secret", ""); sec != "" {
		form.Set("client_secret", sec)
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", googleTokenURL, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("refresh Google token: %s", b)
	}
	var t oauthTokenResponse
	if err = json.NewDecoder(resp.Body).Decode(&t); err != nil {
		return "", err
	}
	c.secrets.AccessToken = t.AccessToken
	c.secrets.TokenExpiry = time.Now().Add(time.Duration(t.ExpiresIn) * time.Second)
	if err = c.saveSecretsLocked(); err != nil {
		return "", err
	}
	return t.AccessToken, nil
}
func (c *CloudBackup) driveRequest(ctx context.Context, method, endpoint string, body io.Reader, contentType string) (*http.Response, error) {
	token, err := c.accessToken(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return http.DefaultClient.Do(req)
}
func (c *CloudBackup) ensureDriveFolder(ctx context.Context) (string, error) {
	id := c.getSetting("google_drive_folder_id", "")
	if id != "" {
		check, err := c.driveRequest(ctx, "GET", driveAPI+"/files/"+url.PathEscape(id)+"?fields=id", nil, "")
		if err == nil {
			check.Body.Close()
			if check.StatusCode < 300 {
				return id, nil
			}
		}
		_ = c.setSetting("google_drive_folder_id", "")
	}
	// On a replacement PC, the local database may not contain the old folder ID.
	// Find the existing app-created folder by name before creating another one.
	q := url.QueryEscape("name='MyERP Backups' and mimeType='application/vnd.google-apps.folder' and trashed=false")
	findURL := driveAPI + "/files?spaces=drive&pageSize=10&fields=files(id,name)&q=" + q
	findResp, err := c.driveRequest(ctx, "GET", findURL, nil, "")
	if err != nil {
		return "", err
	}
	var found driveFileList
	if findResp.StatusCode < 300 {
		err = json.NewDecoder(findResp.Body).Decode(&found)
	}
	findResp.Body.Close()
	if err == nil && len(found.Files) > 0 {
		id = found.Files[0].ID
		if id != "" {
			if err = c.setSetting("google_drive_folder_id", id); err != nil {
				return "", err
			}
			return id, nil
		}
	}
	meta, _ := json.Marshal(map[string]string{"name": "MyERP Backups", "mimeType": "application/vnd.google-apps.folder"})
	resp, err := c.driveRequest(ctx, "POST", driveAPI+"/files?fields=id,name", bytes.NewReader(meta), "application/json")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("create Google Drive backup folder: %s", b)
	}
	var folder struct {
		ID string `json:"id"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&folder); err != nil {
		return "", err
	}
	if folder.ID == "" {
		return "", errors.New("Google Drive did not return a backup folder ID")
	}
	if err = c.setSetting("google_drive_folder_id", folder.ID); err != nil {
		return "", err
	}
	return folder.ID, nil
}
func (c *CloudBackup) listDriveFiles(ctx context.Context) ([]DriveBackup, error) {
	folderID, err := c.ensureDriveFolder(ctx)
	if err != nil {
		return nil, err
	}
	q := url.QueryEscape("'" + folderID + "' in parents and trashed=false")
	endpoint := driveAPI + "/files?spaces=drive&pageSize=100&orderBy=createdTime%20desc&fields=files(id,name,createdTime,size)&q=" + q
	resp, err := c.driveRequest(ctx, "GET", endpoint, nil, "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Google Drive list: %s", b)
	}
	var l driveFileList
	err = json.NewDecoder(resp.Body).Decode(&l)
	return l.Files, err
}
func (c *CloudBackup) ListCloudBackups() ([]DriveBackup, error) {
	if err := c.service.require("dashboard.view"); err != nil {
		return nil, err
	}
	return c.listDriveFiles(context.Background())
}
func deriveBackupKey(passphrase string, salt []byte) []byte {
	// PBKDF2-HMAC-SHA256, 300,000 iterations. This is intentionally portable
	// and allows a customer to restore on a replacement PC using their recovery password.
	const iterations = 300000
	mac := hmac.New(sha256.New, []byte(passphrase))
	mac.Write(append(append([]byte(nil), salt...), 0, 0, 0, 1))
	u := mac.Sum(nil)
	out := append([]byte(nil), u...)
	for i := 1; i < iterations; i++ {
		mac = hmac.New(sha256.New, []byte(passphrase))
		mac.Write(u)
		u = mac.Sum(nil)
		for j := range out {
			out[j] ^= u[j]
		}
	}
	return out[:32]
}
func (c *CloudBackup) encrypt(data []byte) ([]byte, error) {
	c.mu.Lock()
	pass := c.secrets.BackupPassphrase
	saltText := c.secrets.RecoverySalt
	c.mu.Unlock()
	if len(pass) < 12 {
		return nil, errors.New("set a backup recovery password of at least 12 characters in Cloud Backup settings")
	}
	salt, err := base64.StdEncoding.DecodeString(saltText)
	if err != nil || len(salt) != 16 {
		return nil, errors.New("backup recovery salt is unavailable")
	}
	block, err := aes.NewCipher(deriveBackupKey(pass, salt))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append([]byte("MYERPENC2"), salt...)
	out = append(out, nonce...)
	out = append(out, gcm.Seal(nil, nonce, data, nil)...)
	return out, nil
}
func (c *CloudBackup) decrypt(data []byte, recoveryPassword string) ([]byte, error) {
	if len(data) < 9+16+12 || string(data[:9]) != "MYERPENC2" {
		return nil, errors.New("unsupported or invalid encrypted backup")
	}
	if len(recoveryPassword) < 12 {
		return nil, errors.New("enter the backup recovery password (at least 12 characters)")
	}
	salt := data[9:25]
	block, err := aes.NewCipher(deriveBackupKey(recoveryPassword, salt))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := data[25 : 25+gcm.NonceSize()]
	return gcm.Open(nil, nonce, data[25+gcm.NonceSize():], nil)
}
func (c *CloudBackup) SetBackupRecoveryPassword(passphrase string) error {
	if len(passphrase) < 12 {
		return errors.New("recovery password must be at least 12 characters")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.secrets.RecoverySalt == "" {
		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return err
		}
		c.secrets.RecoverySalt = base64.StdEncoding.EncodeToString(salt)
	}
	c.secrets.BackupPassphrase = passphrase
	return c.saveSecretsLocked()
}
func (c *CloudBackup) createSnapshot() (string, error) {
	if _, err := c.service.db.Exec("PRAGMA wal_checkpoint(FULL)"); err != nil {
		return "", err
	}
	dir := filepath.Join(filepath.Dir(c.service.dbPath), "Backups")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "myerp-cloud-"+time.Now().Format("20060102-150405")+".db")
	if _, err := c.service.db.Exec("VACUUM INTO ?", path); err != nil {
		return "", err
	}
	return path, nil
}
func (c *CloudBackup) CreateCloudBackup() (string, error) {
	if err := c.service.require("dashboard.view"); err != nil {
		return "", err
	}
	return c.createCloudBackupInternal()
}
func (c *CloudBackup) createCloudBackupInternal() (string, error) {
	path, err := c.createSnapshot()
	if err != nil {
		return "", err
	}
	defer os.Remove(path)
	plain, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	encrypted, err := c.encrypt(plain)
	if err != nil {
		return "", err
	}
	folderID, err := c.ensureDriveFolder(context.Background())
	if err != nil {
		return "", err
	}
	meta, _ := json.Marshal(map[string]any{"name": filepath.Base(path) + ".enc", "mimeType": "application/octet-stream", "parents": []string{folderID}})
	token, err := c.accessToken(context.Background())
	if err != nil {
		return "", err
	}
	initReq, err := http.NewRequest("POST", driveUploadAPI+"/files?uploadType=resumable&fields=id,name,createdTime,size", bytes.NewReader(meta))
	if err != nil {
		return "", err
	}
	initReq.Header.Set("Authorization", "Bearer "+token)
	initReq.Header.Set("Content-Type", "application/json; charset=UTF-8")
	initReq.Header.Set("X-Upload-Content-Type", "application/octet-stream")
	initReq.Header.Set("X-Upload-Content-Length", fmt.Sprint(len(encrypted)))
	initResp, err := http.DefaultClient.Do(initReq)
	if err != nil {
		return "", err
	}
	defer initResp.Body.Close()
	if initResp.StatusCode >= 300 {
		b, _ := io.ReadAll(initResp.Body)
		return "", fmt.Errorf("start Google Drive upload: %s", b)
	}
	uploadURL := initResp.Header.Get("Location")
	if uploadURL == "" {
		return "", errors.New("Google Drive did not return a resumable upload URL")
	}
	putReq, err := http.NewRequest("PUT", uploadURL, bytes.NewReader(encrypted))
	if err != nil {
		return "", err
	}
	putReq.Header.Set("Authorization", "Bearer "+token)
	putReq.Header.Set("Content-Type", "application/octet-stream")
	putReq.Header.Set("Content-Length", fmt.Sprint(len(encrypted)))
	resp, err := http.DefaultClient.Do(putReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Google Drive upload: %s", b)
	}
	var f DriveBackup
	if err = json.NewDecoder(resp.Body).Decode(&f); err != nil {
		return "", err
	}
	_ = c.setSetting("cloud_last_backup", time.Now().Format(time.RFC3339))
	c.mu.Lock()
	c.lastErr = ""
	c.mu.Unlock()
	return f.Name, nil
}
func (c *CloudBackup) RestoreCloudBackup(fileID, recoveryPassword string) error {
	if err := c.service.require("dashboard.view"); err != nil {
		return err
	}
	resp, err := c.driveRequest(context.Background(), "GET", driveAPI+"/files/"+url.PathEscape(fileID)+"?alt=media", nil, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Google Drive download: %s", b)
	}
	enc, err := io.ReadAll(io.LimitReader(resp.Body, 1<<30))
	if err != nil {
		return err
	}
	plain, err := c.decrypt(enc, recoveryPassword)
	if err != nil {
		return err
	}
	tmp := c.service.dbPath + ".restore.tmp"
	if err = os.WriteFile(tmp, plain, 0600); err != nil {
		return err
	}
	test, err := sqlOpenForCheck(tmp)
	if err != nil {
		os.Remove(tmp)
		return err
	}
	var check string
	err = test.QueryRow("PRAGMA integrity_check").Scan(&check)
	test.Close()
	if err != nil || check != "ok" {
		os.Remove(tmp)
		return fmt.Errorf("backup integrity check failed: %s %v", check, err)
	}
	c.service.mu.Lock()
	defer c.service.mu.Unlock()
	if _, err = c.service.db.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		os.Remove(tmp)
		return err
	}
	if err = c.service.db.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	_ = os.Remove(c.service.dbPath + "-wal")
	_ = os.Remove(c.service.dbPath + "-shm")
	pre := c.service.dbPath + ".before-restore-" + time.Now().Format("20060102-150405")
	if err = os.Rename(c.service.dbPath, pre); err != nil {
		c.service.db, _ = openERPDatabase(c.service.dbPath)
		return err
	}
	if err = os.Rename(tmp, c.service.dbPath); err != nil {
		_ = os.Rename(pre, c.service.dbPath)
		return err
	}
	c.service.db, err = openERPDatabase(c.service.dbPath)
	if err != nil {
		_ = os.Remove(c.service.dbPath)
		_ = os.Rename(pre, c.service.dbPath)
		c.service.db, _ = openERPDatabase(c.service.dbPath)
		return err
	}
	return nil
}
func (c *CloudBackup) DisconnectGoogle() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.secrets.AccessToken = ""
	c.secrets.RefreshToken = ""
	c.secrets.TokenExpiry = time.Time{}
	c.secrets.GoogleEmail = ""
	_ = c.setSetting("google_drive_folder_id", "")
	return c.saveSecretsLocked()
}
func (c *CloudBackup) SetBackupSchedule(hours int) error {
	if hours < 1 || hours > 720 {
		return errors.New("schedule must be between 1 and 720 hours")
	}
	return c.setSetting("backup_schedule_hours", fmt.Sprint(hours))
}
func (c *CloudBackup) RunScheduler() {
	ticker := time.NewTicker(15 * time.Minute)
	for range ticker.C {
		if c.getSetting("backup_schedule_enabled", "false") != "true" {
			continue
		}
		if c.getSetting("google_client_id", "") == "" {
			continue
		}
		c.mu.Lock()
		connected := c.secrets.RefreshToken != ""
		c.mu.Unlock()
		if !connected {
			continue
		}
		hours := 24
		fmt.Sscan(c.getSetting("backup_schedule_hours", "24"), &hours)
		last, _ := time.Parse(time.RFC3339, c.getSetting("cloud_last_backup", ""))
		if time.Since(last) < time.Duration(hours)*time.Hour {
			continue
		}
		if _, err := c.createCloudBackupInternal(); err != nil {
			c.mu.Lock()
			c.lastErr = err.Error()
			c.mu.Unlock()
		}
	}
}
func (c *CloudBackup) SetBackupScheduleEnabled(enabled bool) error {
	v := "false"
	if enabled {
		v = "true"
	}
	return c.setSetting("backup_schedule_enabled", v)
}
func openBrowser(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}
