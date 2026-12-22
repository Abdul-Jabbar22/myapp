// Single entry point to the Go backend (Wails generated bindings).
// No other file imports the bindings directly.
import * as ERPService from '../../bindings/myerp/internal/erp/erpservice.js';
import { Call } from '@wailsio/runtime';

// Prefer the generated service method. The name-based bridge is a compatibility
// fallback for stale/incomplete generated bindings in an existing installation.
async function login(email, password) {
  if (typeof ERPService.Login === 'function') return ERPService.Login(email, password);
  return Call.ByName('myerp/internal/erp.ERPService.Login', email, password);
}

export const api = {
  // Accounting
  postJournal: (date, memo, lines) => ERPService.PostJournalEntry(date, memo, lines),
  saleReceipt: (no) => ERPService.SaleReceipt(no),
  saveReceiptPDF: (no, data) => ERPService.SaveReceiptPDF(no, data),
  listJournalLines: () => ERPService.ListJournalLines(),
  profile: () => ERPService.Profile(),
  saveMyProfile: (name, avatar) => ERPService.SaveMyProfile(name, avatar),
  saveBusinessProfile: (...args) => ERPService.SaveBusinessProfile(...args),
  listVouchers: () => ERPService.ListVouchers(),
  postVoucher: (...args) => ERPService.PostVoucher(...args),
  postGRN: (...args) => ERPService.PostGRN(...args),
  postReturn: (...args) => ERPService.PostSalesReturn(...args),
  report: (...args) => ERPService.Report(...args),

  // Activation
  activationStatus: () => ERPService.ActivationStatus(),
  activate: (code) => ERPService.Activate(code),

  // Authentication
  setupRequired: () => ERPService.SetupRequired(),
  setupAdmin: (name, email, password) => ERPService.SetupAdmin(name, email, password),
  login,
  logout: () => ERPService.Logout(),
  currentUser: () => ERPService.CurrentUser(),
  changePassword: (current, next) => ERPService.ChangePassword(current, next),

  // Generic records
  listRecords: (table) => ERPService.ListRecords(table),
  saveRecord: (table, payload) => ERPService.SaveRecord(table, payload),
  deleteRecord: (table, id) => ERPService.DeleteRecord(table, id),
  savePOSSale: (header, lines) => ERPService.SavePOSSale(header, lines),

  // Dashboard and local database
  dashboard: () => ERPService.Dashboard(),
  databaseLocation: () => ERPService.DatabaseLocation(),
  createBackup: () => ERPService.CreateBackup(),

  // Users and roles
  listUsers: () => ERPService.ListUsers(),
  saveUser: (payload) => ERPService.SaveUser(payload),
  deleteUser: (id) => ERPService.DeleteUser(id),
  listUserRoles: () => ERPService.ListUserRoles(),
  listRoles: () => ERPService.ListRoles(),
  listPermissions: () => ERPService.ListPermissions(),
  getRolePermissions: (roleId) => ERPService.GetRolePermissions(roleId),
  saveRole: (payload, permissionCodes) => ERPService.SaveRole(payload, permissionCodes),
  deleteRole: (id) => ERPService.DeleteRole(id),

  // Cloud backup
  cloudBackupStatus: () => ERPService.CloudBackupStatus(),
  listCloudBackups: () => ERPService.ListCloudBackups(),
  configureGoogleDrive: (clientId, clientSecret) => ERPService.ConfigureGoogleDrive(clientId, clientSecret),
  connectGoogleDrive: () => ERPService.ConnectGoogleDrive(),
  disconnectGoogleDrive: () => ERPService.DisconnectGoogleDrive(),
  setCloudBackupRecoveryPassword: (password) => ERPService.SetCloudBackupRecoveryPassword(password),
  setCloudBackupSchedule: (hours, enabled) => ERPService.SetCloudBackupSchedule(hours, enabled),
  createCloudBackup: () => ERPService.CreateCloudBackup(),
  restoreCloudBackup: (fileId, password) => ERPService.RestoreCloudBackup(fileId, password),
};
