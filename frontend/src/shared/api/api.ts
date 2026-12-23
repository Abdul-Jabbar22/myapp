// Single entry point to the Go backend (Wails generated bindings).
// No other file imports the bindings directly.
import * as ERPService from '@bindings/myerp/internal/erp/erpservice';

export const api = {
  // Accounting
  postJournal: ERPService.PostJournalEntry,
  saleReceipt: ERPService.SaleReceipt,
  saveReceiptPDF: ERPService.SaveReceiptPDF,
  listJournalLines: ERPService.ListJournalLines,
  profile: ERPService.Profile,
  saveMyProfile: ERPService.SaveMyProfile,
  saveBusinessProfile: ERPService.SaveBusinessProfile,
  listVouchers: ERPService.ListVouchers,
  postVoucher: ERPService.PostVoucher,
  postGRN: ERPService.PostGRN,
  postReturn: ERPService.PostSalesReturn,
  report: ERPService.Report,

  // Activation
  activationStatus: ERPService.ActivationStatus,
  activate: ERPService.Activate,

  // Authentication
  setupRequired: ERPService.SetupRequired,
  setupAdmin: ERPService.SetupAdmin,
  login: ERPService.Login,
  logout: ERPService.Logout,
  currentUser: ERPService.CurrentUser,
  changePassword: ERPService.ChangePassword,

  // Generic records
  listRecords: ERPService.ListRecords,
  saveRecord: ERPService.SaveRecord,
  deleteRecord: ERPService.DeleteRecord,
  savePOSSale: ERPService.SavePOSSale,

  // Dashboard and local database
  dashboard: ERPService.Dashboard,
  databaseLocation: ERPService.DatabaseLocation,
  createBackup: ERPService.CreateBackup,

  // Users and roles
  listUsers: ERPService.ListUsers,
  saveUser: ERPService.SaveUser,
  deleteUser: ERPService.DeleteUser,
  listUserRoles: ERPService.ListUserRoles,
  listRoles: ERPService.ListRoles,
  listPermissions: ERPService.ListPermissions,
  getRolePermissions: ERPService.GetRolePermissions,
  saveRole: ERPService.SaveRole,
  deleteRole: ERPService.DeleteRole,

  // Cloud backup
  cloudBackupStatus: ERPService.CloudBackupStatus,
  listCloudBackups: ERPService.ListCloudBackups,
  configureGoogleDrive: ERPService.ConfigureGoogleDrive,
  connectGoogleDrive: ERPService.ConnectGoogleDrive,
  disconnectGoogleDrive: ERPService.DisconnectGoogleDrive,
  setCloudBackupRecoveryPassword: ERPService.SetCloudBackupRecoveryPassword,
  setCloudBackupSchedule: ERPService.SetCloudBackupSchedule,
  createCloudBackup: ERPService.CreateCloudBackup,
  restoreCloudBackup: ERPService.RestoreCloudBackup,
};
