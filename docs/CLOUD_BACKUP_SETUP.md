# MyERP Google Drive Cloud Backup

This implementation stores encrypted SQLite snapshots in each customer's own Google Drive account. It does not send business data to a vendor server.

## Google Cloud OAuth setup (vendor: one-time)

1. Open the [Google Cloud Console](https://console.cloud.google.com/) and create/select a project.
2. Enable **Google Drive API** for that project.
3. Configure the OAuth consent screen for external users. Add the scopes:
   - `https://www.googleapis.com/auth/drive.file`
   - `https://www.googleapis.com/auth/userinfo.email`
4. Create an OAuth Client ID with application type **Desktop app**.
5. Copy the Client ID and Client Secret. Desktop OAuth clients are public clients: the client secret is not a confidential server secret. MyERP uses PKCE (S256) and a loopback callback.
6. For customer rollout, set the OAuth app publishing status to **In production** and complete any Google verification/review required for the app's branding or scopes. While an external OAuth app is in **Testing**, Google-issued refresh tokens expire after seven days, so it is not suitable for unattended long-term backups.

## Setup on each customer's PC

1. Open MyERP and sign in as an administrator.
2. Open **Administration → Cloud Backup**.
3. Enter the vendor's OAuth Client ID and Client Secret, then save.
4. Click **Connect Google account** and sign in using the customer's own Google account.
5. Create a strong recovery password (at least 12 characters), save it, and keep it somewhere safe outside this PC. It is needed to restore backups on a replacement PC. MyERP cannot recover it.
6. Choose the automatic backup interval and enable the schedule.
7. Click **Back up now** once and confirm the backup appears in the list.

MyERP creates a visible **MyERP Backups** folder in the customer's Drive. Files are encrypted locally with AES-256-GCM using a key derived by PBKDF2-HMAC-SHA256 (300,000 iterations). Google Drive receives only the encrypted file. The OAuth refresh token and locally cached recovery password are stored in a Windows DPAPI-protected file under the user's `%APPDATA%\MyERP` folder.

## Restore on a replacement PC

1. Install MyERP and complete its first administrator setup.
2. Open Cloud Backup, enter the same OAuth Client ID/Secret, and connect the same Google account.
3. Enter the original recovery password in the Restore section.
4. Select the backup and click **Restore**. MyERP validates SQLite integrity and preserves the current database as a `.before-restore-*` file before replacing it.
5. Sign in again if needed.

The recovery password is not recoverable if lost. The Windows DPAPI credential file is tied to the original Windows user profile, but the recovery password allows decrypting Drive backups on a different PC.

## Scheduling and limitations

- Automatic backups run every 15 minutes to check whether the configured interval has elapsed. They run only while MyERP is open and the PC has internet access.
- If the PC is off or MyERP is closed, the next backup is attempted after MyERP starts and the scheduler next checks.
- Google Drive storage is not unlimited. A free Google account currently includes up to 15 GB shared by Drive, Gmail, and Photos; the customer's own quota applies.
- The OAuth app must remain authorized. The customer can revoke it from their Google Account at any time.
- This feature requires Windows for DPAPI-protected credential storage. The non-Windows build intentionally reports that secure credential storage is unsupported.
