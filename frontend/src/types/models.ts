export type Protocol = 'ssh' | 'sftp' | 'ftp' | 'vnc' | 'rdp' | 'serial' | 'web';

export type SplitLayout = '1' | '2' | '4';

export type CredentialMode = 'local' | 'profile' | 'bitwarden' | 'ask';

export type AuthType = 'password' | 'key' | 'key_file';

export interface AppInfo {
  name: string;
  version: string;
  dataDir: string;
  dbPath: string;
  isPortable: boolean;
}

export interface AppSettings {
  rdpSigningThumbprint: string;
  theme: 'system' | 'dark' | 'light';
  terminalTheme: 'auto' | 'oneDark' | 'dracula' | 'nord' | 'light';
  terminalFontFamily: string;
  terminalFontSize: number;
  copyOnSelect: boolean;
  rightClickPaste: boolean;
  keepAliveSec: number;
  lockTimeoutMin: number;
  sidebarWidth: number;
  minimizeToTray: boolean;
  autoUpdateCheck: boolean;
}

export interface UpdateRelease {
  tag_name: string;
  html_url: string;
  body: string;
  prerelease: boolean;
  newer: boolean;
}

export interface VaultStatus {
  initialized: boolean;
  unlocked: boolean;
  lockTimeoutMin: number;
}

export interface Folder {
  id: string;
  parentId: string;
  name: string;
  color: string;
  sortOrder: number;
  isExpanded: boolean;
  createdAt?: string;
  updatedAt?: string;
}

export interface ConnectionSecret {
  password?: string;
  privateKey?: string;
  privateKeyPath?: string;
  passphrase?: string;
}

export interface Connection {
  id: string;
  folderId: string;
  name: string;
  protocol: Protocol;
  host: string;
  port: number;
  configJson: string;
  credentialMode: CredentialMode;
  credentialProfileId: string;
  username: string;
  authType: AuthType;
  hasSecret: boolean;
  bitwardenItemId: string;
  jumpConnectionId: string;
  comment: string;
  tags: string[];
  color: string;
  isFavorite: boolean;
  lastConnectedAt?: string | null;
  sortOrder: number;
  createdAt?: string;
  updatedAt?: string;
}

export interface SaveConnectionRequest {
  connection: Connection;
  secret: ConnectionSecret;
  updateSecret: boolean;
}

export interface ConnectSSHRequest {
  connectionId?: string;
  overridePassword?: string;
  cols: number;
  rows: number;
  host?: string;
  port?: number;
  username?: string;
  authType?: AuthType;
  password?: string;
  privateKey?: string;
  privateKeyPath?: string;
  passphrase?: string;
}

export interface KnownHost {
  hostPort: string;
  keyType: string;
  fingerprint: string;
  publicKeyB64: string;
  firstSeenAt: string;
  lastSeenAt: string;
}

export interface HostKeyPrompt {
  requestId: string;
  hostPort: string;
  keyType: string;
  fingerprint: string;
}

export interface TerminalDataEvent {
  sessionId: string;
  data: string;
}

export interface TerminalClosedEvent {
  sessionId: string;
  reason: string;
}

export type SessionStatus = 'connecting' | 'connected' | 'disconnected' | 'error';

export interface SessionTab {
  id: string;
  sessionId: string;
  connectionId: string;
  title: string;
  host: string;
  port: number;
  username: string;
  protocol: Protocol;
  status: SessionStatus;
  statusMessage?: string;
  comment: string;
  quickConnectPayload?: ConnectSSHRequest;
  sftpSessionId?: string;
  sftpOpen?: boolean;
  vncWsUrl?: string;
  vncPassword?: string;
  isLogging?: boolean;
  pinned?: boolean;
}

export interface VNCSessionInfo {
  sessionId: string;
  wsUrl: string;
  password: string;
}

export interface FTPConfig {
  tlsMode: 'none' | 'explicit' | 'implicit';
  skipTlsVerify: boolean;
}

export interface RDPConfig {
  domain: string;
  fullScreen: boolean;
  width: number;
  height: number;
  useAllMonitors: boolean;
  redirectClipboard: boolean;
  redirectDrives: boolean;
  driveMode: 'none' | 'all' | 'selected';
  selectedDrives: string[];
  redirectSmartCards: boolean;
  redirectUsb: boolean;
  ignoreCertWarning: boolean;
  audioMode: number;
  enableNla: boolean;
  gatewayHost: string;
  signingThumbprint: string;
  signingMode: 'none' | 'global' | 'legacy';
  redirectPrinters: boolean | null;
}

export interface CredentialProfile {
  id: string;
  name: string;
  sourceType: 'local' | 'bitwarden';
  username: string;
  authType: AuthType;
  hasSecret: boolean;
  bitwardenItemId: string;
  comment: string;
}

export interface SaveProfileRequest {
  profile: CredentialProfile;
  secret: ConnectionSecret;
  updateSecret: boolean;
}

export interface BitwardenStatus {
  configured: boolean;
  connected: boolean;
  serverUrl: string;
  mode: 'api_key' | 'password' | string;
  email: string;
  skipTlsVerify: boolean;
  itemCount: number;
  lastSyncAt?: string | null;
  lastError?: string;
}

export interface BitwardenConnectRequest {
  serverUrl: string;
  mode: 'api_key' | 'password';
  email: string;
  clientId: string;
  clientSecret: string;
  masterPassword: string;
  twoFactorCode: string;
  skipTlsVerify: boolean;
}

export interface BitwardenItemSummary {
  id: string;
  name: string;
  username: string;
  uri: string;
  itemType: number;
  hasPassword: boolean;
  hasSshKey: boolean;
  organizationId: string;
  organizationName: string;
  collections: Array<{ id: string; name: string }>;
}

export interface Snippet {
  id: string;
  title: string;
  command: string;
  folder: string;
  comment: string;
}

export interface ImportResult {
  importedCount: number;
  foldersCount: number;
}

export interface BackupManifest {
  format: string;
  appVersion: string;
  createdAt: string;
  dbSha256: string;
  dbSizeBytes: number;
  foldersCount: number;
  connectionsCount: number;
  tunnelsCount: number;
  profilesCount: number;
  snippetsCount: number;
  knownHostsCount: number;
  hasBitwarden: boolean;
  embeddedKeysCount: number;
}

export interface WebConfig {
  tunnelId: string;
}

export interface WebLaunchResult {
  url: string;
  username: string;
  hasPassword: boolean;
  tunnelStarted: boolean;
  tunnelName: string;
}

export interface WebCredentials {
  username: string;
  password: string;
}

export interface BackupFileResult {
  filePath: string;
  manifest: BackupManifest;
}

export interface TCPCheckResult {
  id: string;
  status: 'online' | 'offline' | 'jump';
  latencyMs: number;
  error?: string;
}

export interface PingTarget {
  id: string;
  host: string;
  mode: 'icmp' | 'tcp';
  port: number;
}

export interface PingResult {
  id: string;
  alive: boolean;
  latencyMs: number;
  error?: string;
}

export interface ScanHost {
  ip: string;
  hostname: string;
  openPorts: number[];
  latencyMs: number;
}

export interface ScanProgress {
  scanned: number;
  total: number;
  found: number;
  done: boolean;
}

export interface DNSResult {
  query: string;
  addresses: string[];
  cname: string;
  mx: string[];
  ns: string[];
  txt: string[];
  ptr: string[];
}

export interface DHCPProbeAdapter {
  index: number;
  name: string;
  ip: string;
}

export interface DHCPOffer {
  server: string;
  source: string;
  address: string;
  mask: string;
  gateway: string;
  dns: string[];
}

export interface DHCPLease {
  interface: string;
  server: string;
  addresses: string[];
}

export interface FileEntry {
  name: string;
  fullPath: string;
  size: number;
  isDir: boolean;
  isSymlink: boolean;
  modeString: string;
  modeOctal: string;
  modTime: string;
}

export interface ListResult {
  path: string;
  entries: FileEntry[];
}

export interface TransferProgress {
  transferId: string;
  sessionId: string;
  direction: 'upload' | 'download';
  fileName: string;
  doneBytes: number;
  totalBytes: number;
  status: 'running' | 'done' | 'error';
  error?: string;
}

export type TunnelType = 'local' | 'remote' | 'dynamic';

export interface Tunnel {
  id: string;
  name: string;
  sshConnectionId: string;
  tunnelType: TunnelType;
  localHost: string;
  localPort: number;
  remoteHost: string;
  remotePort: number;
  autoStart: boolean;
  comment: string;
}

export interface TunnelRuntimeState {
  tunnelId: string;
  status: 'stopped' | 'connecting' | 'active' | 'error';
  error?: string;
  activeConns: number;
  bytesIn: number;
  bytesOut: number;
}

export interface SerialPortInfo {
  name: string;
  description: string;
  isUsb: boolean;
}

export interface SerialConfig {
  baudRate: number;
  dataBits: number;
  parity: 'none' | 'odd' | 'even' | 'mark' | 'space';
  stopBits: '1' | '1.5' | '2';
  localEcho: boolean;
  lineEnding: 'crlf' | 'lf' | 'cr';
}

export const PROTOCOL_META: Record<
  Protocol,
  { label: string; short: string; defaultPort: number; badgeClass: string; readyInPhase1: boolean; stageHint?: string }
> = {
  ssh: {
    label: 'SSH',
    short: 'SSH',
    defaultPort: 22,
    badgeClass: 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30',
    readyInPhase1: true,
  },
  sftp: {
    label: 'SFTP',
    short: 'SFTP',
    defaultPort: 22,
    badgeClass: 'bg-sky-500/15 text-sky-400 border-sky-500/30',
    readyInPhase1: true,
  },
  ftp: {
    label: 'FTP / FTPS',
    short: 'FTP',
    defaultPort: 21,
    badgeClass: 'bg-cyan-500/15 text-cyan-400 border-cyan-500/30',
    readyInPhase1: true,
  },
  vnc: {
    label: 'VNC',
    short: 'VNC',
    defaultPort: 5900,
    badgeClass: 'bg-violet-500/15 text-violet-400 border-violet-500/30',
    readyInPhase1: true,
  },
  rdp: {
    label: 'RDP',
    short: 'RDP',
    defaultPort: 3389,
    badgeClass: 'bg-blue-500/15 text-blue-400 border-blue-500/30',
    readyInPhase1: true,
  },
  serial: {
    label: 'Serial (COM)',
    short: 'COM',
    defaultPort: 115200,
    badgeClass: 'bg-amber-500/15 text-amber-400 border-amber-500/30',
    readyInPhase1: true,
  },
  web: {
    label: 'Веб / Админка',
    short: 'WEB',
    defaultPort: 443,
    badgeClass: 'bg-pink-500/15 text-pink-400 border-pink-500/30',
    readyInPhase1: true,
  },
};
