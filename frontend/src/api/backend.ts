import type {
  AppInfo,
  AppSettings,
  UpdateRelease,
  BackupFileResult,
  BackupManifest,
  Connection,
  ConnectionSecret,
  ConnectSSHRequest,
  CredentialProfile,
  DNSResult,
  DHCPLease,
  DHCPProbeAdapter,
  DHCPOffer,
  Folder,
  ImportResult,
  KnownHost,
  ListResult,
  PingResult,
  PingTarget,
  SaveConnectionRequest,
  SaveProfileRequest,
  SerialPortInfo,
  Snippet,
  TCPCheckResult,
  Tunnel,
  TunnelRuntimeState,
  VaultStatus,
  BitwardenConnectRequest,
  BitwardenItemSummary,
  BitwardenStatus,
  VNCSessionInfo,
  WebCredentials,
  WebLaunchResult,
} from '../types/models';

declare global {
  interface Window {
    go?: {
      app?: {
        App?: {
          GetAppInfo(): Promise<AppInfo>;
          GetSettings(): Promise<AppSettings>;
          SaveSettings(s: AppSettings): Promise<void>;
          CheckUpdates(): Promise<UpdateRelease>;
          InstallUpdate(): Promise<void>;
          CancelUpdate(): Promise<void>;
          OpenUpdatesPage(): Promise<void>;
          GetVaultStatus(): Promise<VaultStatus>;
          SetupVault(password: string, lockTimeoutMin: number): Promise<void>;
          UnlockVault(password: string): Promise<void>;
          LockVault(): Promise<void>;
          TouchVault(): Promise<void>;
          ChangeMasterPassword(oldPass: string, newPass: string): Promise<void>;
          ListFolders(): Promise<Folder[]>;
          SaveFolder(f: Folder): Promise<Folder>;
          SetFolderExpanded(id: string, expanded: boolean): Promise<void>;
          DeleteFolder(id: string): Promise<void>;
          ListConnections(): Promise<Connection[]>;
          SaveConnection(req: SaveConnectionRequest): Promise<Connection>;
          GetConnectionSecret(id: string): Promise<ConnectionSecret>;
          UpdateConnectionComment(id: string, comment: string): Promise<void>;
          MoveConnection(id: string, folderId: string): Promise<void>;
          DuplicateConnection(id: string): Promise<Connection>;
          DeleteConnection(id: string): Promise<void>;
          BrowsePrivateKeyFile(): Promise<string>;
          ListKnownHosts(): Promise<KnownHost[]>;
          DeleteKnownHost(hostPort: string): Promise<void>;
          ConnectSSH(req: ConnectSSHRequest): Promise<string>;
          RespondHostKey(requestId: string, trust: boolean): Promise<void>;
          WriteSSH(sessionId: string, data: string): Promise<void>;
          ResizeSSH(sessionId: string, cols: number, rows: number): Promise<void>;
          CloseSSH(sessionId: string): Promise<void>;
          // SFTP
          OpenSFTPForSSH(sshSessionId: string): Promise<string>;
          ConnectSFTP(connectionId: string, overridePassword: string): Promise<string>;
          CloseSFTP(sftpId: string): Promise<void>;
          SFTPListDir(sftpId: string, remotePath: string): Promise<ListResult>;
          SFTPMkdir(sftpId: string, remotePath: string): Promise<void>;
          SFTPRename(sftpId: string, oldPath: string, newPath: string): Promise<void>;
          SFTPDelete(sftpId: string, remotePath: string): Promise<void>;
          SFTPChmod(sftpId: string, remotePath: string, modeOctal: string): Promise<void>;
          SFTPReadTextFile(sftpId: string, remotePath: string): Promise<string>;
          SFTPWriteTextFile(sftpId: string, remotePath: string, content: string): Promise<void>;
          SFTPDownloadDialog(sftpId: string, remotePath: string): Promise<string>;
          SFTPUploadDialog(sftpId: string, remoteDir: string): Promise<string[]>;
          // Tunnels
          ListTunnels(): Promise<Tunnel[]>;
          SaveTunnel(t: Tunnel): Promise<Tunnel>;
          DeleteTunnel(id: string): Promise<void>;
          ListTunnelStates(): Promise<TunnelRuntimeState[]>;
          StartTunnel(id: string): Promise<void>;
          StopTunnel(id: string): Promise<void>;
          AutoStartTunnels(): Promise<void>;
          // Serial
          ListSerialPorts(): Promise<SerialPortInfo[]>;
          ConnectSerial(connectionId: string): Promise<string>;
          WriteSerial(sessionId: string, data: string): Promise<void>;
          CloseSerial(sessionId: string): Promise<void>;
          // FTP / FTPS
          ConnectFTP(connectionId: string, overridePassword: string): Promise<string>;
          CloseFTP(ftpId: string): Promise<void>;
          FTPListDir(ftpId: string, remotePath: string): Promise<ListResult>;
          FTPMkdir(ftpId: string, remotePath: string): Promise<void>;
          FTPRename(ftpId: string, oldPath: string, newPath: string): Promise<void>;
          FTPDelete(ftpId: string, remotePath: string, isDir: boolean): Promise<void>;
          FTPReadTextFile(ftpId: string, remotePath: string): Promise<string>;
          FTPWriteTextFile(ftpId: string, remotePath: string, content: string): Promise<void>;
          FTPDownloadDialog(ftpId: string, remotePath: string): Promise<string>;
          FTPUploadDialog(ftpId: string, remoteDir: string): Promise<string[]>;
          // VNC & RDP
          ConnectVNC(connectionId: string, overridePassword: string): Promise<VNCSessionInfo>;
          CloseVNC(sessionId: string): Promise<void>;
          LaunchRDP(connectionId: string, overridePassword: string): Promise<string>;
          CreateRDPSigningCertificate(): Promise<string>;
          TrustRDPSigningCertificate(thumbprint: string): Promise<void>;
          TrustRDPSigningCertificateForComputer(thumbprint: string): Promise<void>;
          ListRDPDrives(): Promise<string[]>;
          // Profiles & Bitwarden
          ListCredentialProfiles(): Promise<CredentialProfile[]>;
          SaveCredentialProfile(req: SaveProfileRequest): Promise<CredentialProfile>;
          DeleteCredentialProfile(id: string): Promise<void>;
          GetBitwardenStatus(): Promise<BitwardenStatus>;
          ConnectBitwarden(req: BitwardenConnectRequest): Promise<BitwardenStatus>;
          SyncBitwarden(): Promise<BitwardenStatus>;
          DisconnectBitwarden(): Promise<void>;
          ListBitwardenItems(): Promise<BitwardenItemSummary[]>;
          // Snippets, Logging, Import/Export
          ListSnippets(): Promise<Snippet[]>;
          SaveSnippet(sn: Snippet): Promise<Snippet>;
          DeleteSnippet(id: string): Promise<void>;
          StartSessionLog(sessionId: string, sessionTitle: string): Promise<string>;
          StopSessionLog(sessionId: string): Promise<string>;
          GetLogsDir(): Promise<string>;
          ImportSSHConfigDialog(): Promise<ImportResult | null>;
          ImportMobaXtermDialog(): Promise<ImportResult | null>;
          ImportTermikJSONDialog(): Promise<ImportResult | null>;
          ExportStructureDialog(): Promise<string>;
          ExportSelectedConnectionsDialog(connectionIds: string[]): Promise<string>;
          // Full 1-file encrypted backup & restore
          CreateFullBackupDialog(embedDiskKeys: boolean): Promise<BackupFileResult | null>;
          InspectBackupDialog(): Promise<BackupFileResult | null>;
          RestoreFullBackup(filePath: string): Promise<BackupManifest>;
          // WEB, Drag&Drop upload, Quit
          OpenWebConnection(connectionId: string): Promise<WebLaunchResult>;
          GetWebCredentials(connectionId: string): Promise<WebCredentials>;
          SFTPUploadPaths(sftpId: string, remoteDir: string, localPaths: string[]): Promise<string[]>;
          FTPUploadPaths(ftpId: string, remoteDir: string, localPaths: string[]): Promise<string[]>;
          QuitApp(): Promise<void>;
          // Network tools
          CheckConnectionsAvailability(folderId: string): Promise<TCPCheckResult[]>;
          PingTargetsBatch(targets: PingTarget[]): Promise<PingResult[]>;
          StartSubnetScan(spec: string, ports: number[]): Promise<void>;
          CancelSubnetScan(): Promise<void>;
          SendWOL(macAddr: string, broadcastIp: string, port: number): Promise<void>;
          LookupDNS(query: string): Promise<DNSResult>;
          LocalDHCPLeases(): Promise<DHCPLease[]>;
          DHCPProbeAdapters(): Promise<DHCPProbeAdapter[]>;
          DiscoverDHCP(index: number, ip: string): Promise<DHCPOffer[]>;
        };
      };
    };
    runtime?: {
      EventsOn(eventName: string, callback: (...data: any[]) => void): () => void;
      EventsOff(eventName: string): void;
    };
  }
}

function getApp() {
  const api = window.go?.app?.App;
  if (!api) {
    throw new Error('Wails runtime недоступен (запустите приложение через Termik / wails dev)');
  }
  return api;
}

export const backend = {
  createRDPSigningCertificate: () => getApp().CreateRDPSigningCertificate(),
  trustRDPSigningCertificate: (thumbprint: string) => getApp().TrustRDPSigningCertificate(thumbprint),
  trustRDPSigningCertificateForComputer: (thumbprint: string) => getApp().TrustRDPSigningCertificateForComputer(thumbprint),
  listRDPDrives: () => getApp().ListRDPDrives(),
  getAppInfo: () => getApp().GetAppInfo(),
  getSettings: () => getApp().GetSettings(),
  saveSettings: (s: AppSettings) => getApp().SaveSettings(s),
  checkUpdates: () => getApp().CheckUpdates(),
  installUpdate: () => getApp().InstallUpdate(),
  cancelUpdate: () => getApp().CancelUpdate(),
  openUpdatesPage: () => getApp().OpenUpdatesPage(),

  getVaultStatus: () => getApp().GetVaultStatus(),
  setupVault: (password: string, lockTimeoutMin: number) => getApp().SetupVault(password, lockTimeoutMin),
  unlockVault: (password: string) => getApp().UnlockVault(password),
  lockVault: () => getApp().LockVault(),
  touchVault: () => getApp().TouchVault(),
  changeMasterPassword: (oldPass: string, newPass: string) => getApp().ChangeMasterPassword(oldPass, newPass),

  listFolders: () => getApp().ListFolders(),
  saveFolder: (f: Folder) => getApp().SaveFolder(f),
  setFolderExpanded: (id: string, expanded: boolean) => getApp().SetFolderExpanded(id, expanded),
  deleteFolder: (id: string) => getApp().DeleteFolder(id),

  listConnections: () => getApp().ListConnections(),
  saveConnection: (req: SaveConnectionRequest) => getApp().SaveConnection(req),
  getConnectionSecret: (id: string) => getApp().GetConnectionSecret(id),
  updateConnectionComment: (id: string, comment: string) => getApp().UpdateConnectionComment(id, comment),
  moveConnection: (id: string, folderId: string) => getApp().MoveConnection(id, folderId),
  duplicateConnection: (id: string) => getApp().DuplicateConnection(id),
  deleteConnection: (id: string) => getApp().DeleteConnection(id),
  browsePrivateKeyFile: () => getApp().BrowsePrivateKeyFile(),

  listKnownHosts: () => getApp().ListKnownHosts(),
  deleteKnownHost: (hostPort: string) => getApp().DeleteKnownHost(hostPort),

  connectSSH: (req: ConnectSSHRequest) => getApp().ConnectSSH(req),
  respondHostKey: (requestId: string, trust: boolean) => getApp().RespondHostKey(requestId, trust),
  writeSSH: (sessionId: string, data: string) => getApp().WriteSSH(sessionId, data),
  resizeSSH: (sessionId: string, cols: number, rows: number) => getApp().ResizeSSH(sessionId, cols, rows),
  closeSSH: (sessionId: string) => getApp().CloseSSH(sessionId),

  openSFTPForSSH: (sshSessionId: string) => getApp().OpenSFTPForSSH(sshSessionId),
  connectSFTP: (connectionId: string, overridePassword = '') =>
    getApp().ConnectSFTP(connectionId, overridePassword),
  closeSFTP: (sftpId: string) => getApp().CloseSFTP(sftpId),
  sftpListDir: (sftpId: string, remotePath: string) => getApp().SFTPListDir(sftpId, remotePath),
  sftpMkdir: (sftpId: string, remotePath: string) => getApp().SFTPMkdir(sftpId, remotePath),
  sftpRename: (sftpId: string, oldPath: string, newPath: string) =>
    getApp().SFTPRename(sftpId, oldPath, newPath),
  sftpDelete: (sftpId: string, remotePath: string) => getApp().SFTPDelete(sftpId, remotePath),
  sftpChmod: (sftpId: string, remotePath: string, modeOctal: string) =>
    getApp().SFTPChmod(sftpId, remotePath, modeOctal),
  sftpReadTextFile: (sftpId: string, remotePath: string) =>
    getApp().SFTPReadTextFile(sftpId, remotePath),
  sftpWriteTextFile: (sftpId: string, remotePath: string, content: string) =>
    getApp().SFTPWriteTextFile(sftpId, remotePath, content),
  sftpDownloadDialog: (sftpId: string, remotePath: string) =>
    getApp().SFTPDownloadDialog(sftpId, remotePath),
  sftpUploadDialog: (sftpId: string, remoteDir: string) =>
    getApp().SFTPUploadDialog(sftpId, remoteDir),

  listTunnels: () => getApp().ListTunnels(),
  saveTunnel: (t: Tunnel) => getApp().SaveTunnel(t),
  deleteTunnel: (id: string) => getApp().DeleteTunnel(id),
  listTunnelStates: () => getApp().ListTunnelStates(),
  startTunnel: (id: string) => getApp().StartTunnel(id),
  stopTunnel: (id: string) => getApp().StopTunnel(id),
  autoStartTunnels: () => getApp().AutoStartTunnels(),

  listSerialPorts: () => getApp().ListSerialPorts(),
  connectSerial: (connectionId: string) => getApp().ConnectSerial(connectionId),
  writeSerial: (sessionId: string, data: string) => getApp().WriteSerial(sessionId, data),
  closeSerial: (sessionId: string) => getApp().CloseSerial(sessionId),

  connectFTP: (connectionId: string, overridePassword = '') =>
    getApp().ConnectFTP(connectionId, overridePassword),
  closeFTP: (ftpId: string) => getApp().CloseFTP(ftpId),
  ftpListDir: (ftpId: string, remotePath: string) => getApp().FTPListDir(ftpId, remotePath),
  ftpMkdir: (ftpId: string, remotePath: string) => getApp().FTPMkdir(ftpId, remotePath),
  ftpRename: (ftpId: string, oldPath: string, newPath: string) =>
    getApp().FTPRename(ftpId, oldPath, newPath),
  ftpDelete: (ftpId: string, remotePath: string, isDir: boolean) =>
    getApp().FTPDelete(ftpId, remotePath, isDir),
  ftpReadTextFile: (ftpId: string, remotePath: string) =>
    getApp().FTPReadTextFile(ftpId, remotePath),
  ftpWriteTextFile: (ftpId: string, remotePath: string, content: string) =>
    getApp().FTPWriteTextFile(ftpId, remotePath, content),
  ftpDownloadDialog: (ftpId: string, remotePath: string) =>
    getApp().FTPDownloadDialog(ftpId, remotePath),
  ftpUploadDialog: (ftpId: string, remoteDir: string) =>
    getApp().FTPUploadDialog(ftpId, remoteDir),

  connectVNC: (connectionId: string, overridePassword = '') =>
    getApp().ConnectVNC(connectionId, overridePassword),
  closeVNC: (sessionId: string) => getApp().CloseVNC(sessionId),
  launchRDP: (connectionId: string, overridePassword = '') =>
    getApp().LaunchRDP(connectionId, overridePassword),

  listCredentialProfiles: () => getApp().ListCredentialProfiles(),
  saveCredentialProfile: (req: SaveProfileRequest) => getApp().SaveCredentialProfile(req),
  deleteCredentialProfile: (id: string) => getApp().DeleteCredentialProfile(id),

  getBitwardenStatus: () => getApp().GetBitwardenStatus(),
  connectBitwarden: (req: BitwardenConnectRequest) => getApp().ConnectBitwarden(req),
  syncBitwarden: () => getApp().SyncBitwarden(),
  disconnectBitwarden: () => getApp().DisconnectBitwarden(),
  listBitwardenItems: () => getApp().ListBitwardenItems(),

  listSnippets: () => getApp().ListSnippets(),
  saveSnippet: (sn: Snippet) => getApp().SaveSnippet(sn),
  deleteSnippet: (id: string) => getApp().DeleteSnippet(id),

  startSessionLog: (sessionId: string, sessionTitle: string) =>
    getApp().StartSessionLog(sessionId, sessionTitle),
  stopSessionLog: (sessionId: string) => getApp().StopSessionLog(sessionId),
  getLogsDir: () => getApp().GetLogsDir(),

  importSSHConfigDialog: () => getApp().ImportSSHConfigDialog(),
  importMobaXtermDialog: () => getApp().ImportMobaXtermDialog(),
  importTermikJSONDialog: () => getApp().ImportTermikJSONDialog(),
  exportStructureDialog: () => getApp().ExportStructureDialog(),
  exportSelectedConnectionsDialog: (connectionIds: string[]) =>
    getApp().ExportSelectedConnectionsDialog(connectionIds),

  createFullBackupDialog: (embedDiskKeys: boolean) =>
    getApp().CreateFullBackupDialog(embedDiskKeys),
  inspectBackupDialog: () => getApp().InspectBackupDialog(),
  restoreFullBackup: (filePath: string) => getApp().RestoreFullBackup(filePath),

  openWebConnection: (connectionId: string) => getApp().OpenWebConnection(connectionId),
  getWebCredentials: (connectionId: string) => getApp().GetWebCredentials(connectionId),
  sftpUploadPaths: (sftpId: string, remoteDir: string, localPaths: string[]) =>
    getApp().SFTPUploadPaths(sftpId, remoteDir, localPaths),
  ftpUploadPaths: (ftpId: string, remoteDir: string, localPaths: string[]) =>
    getApp().FTPUploadPaths(ftpId, remoteDir, localPaths),
  quitApp: () => getApp().QuitApp(),

  checkConnectionsAvailability: (folderId = '') =>
    getApp().CheckConnectionsAvailability(folderId),
  pingTargetsBatch: (targets: PingTarget[]) => getApp().PingTargetsBatch(targets),
  startSubnetScan: (spec: string, ports: number[]) => getApp().StartSubnetScan(spec, ports),
  cancelSubnetScan: () => getApp().CancelSubnetScan(),
  sendWOL: (macAddr: string, broadcastIp: string, port: number) =>
    getApp().SendWOL(macAddr, broadcastIp, port),
  lookupDNS: (query: string) => getApp().LookupDNS(query),
  localDHCPLeases: () => getApp().LocalDHCPLeases(),
  dhcpProbeAdapters: () => getApp().DHCPProbeAdapters(),
  discoverDHCP: (index: number, ip: string) => getApp().DiscoverDHCP(index, ip),

  onEvent<T>(eventName: string, handler: (payload: T) => void): () => void {
    if (!window.runtime?.EventsOn) {
      return () => {};
    }
    return window.runtime.EventsOn(eventName, (payload: T) => handler(payload));
  },
};
