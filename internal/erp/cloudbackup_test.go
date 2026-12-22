package erp

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestCloudBackupEncryptionRoundTrip(t *testing.T) {
	salt := bytes.Repeat([]byte{0x42}, 16)
	c := &CloudBackup{secrets: cloudSecrets{
		BackupPassphrase: "correct horse battery staple",
		RecoverySalt:     base64.StdEncoding.EncodeToString(salt),
	}}
	original := []byte("MyERP SQLite backup test data")
	ciphertext, err := c.encrypt(original)
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := c.decrypt(ciphertext, "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(plaintext, original) {
		t.Fatal("decrypted content does not match original")
	}
}

func TestCloudBackupRejectsWrongRecoveryPassword(t *testing.T) {
	salt := bytes.Repeat([]byte{0x24}, 16)
	c := &CloudBackup{secrets: cloudSecrets{
		BackupPassphrase: "correct horse battery staple",
		RecoverySalt:     base64.StdEncoding.EncodeToString(salt),
	}}
	ciphertext, err := c.encrypt([]byte("sensitive business data"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.decrypt(ciphertext, "incorrect recovery password"); err == nil {
		t.Fatal("expected authentication failure for wrong recovery password")
	}
}
