import { create } from 'zustand';
import { backend } from '../api/backend';
import type {
  AppInfo,
  AppSettings,
  Connection,
  ConnectSSHRequest,
  CredentialProfile,
  Folder,
  HostKeyPrompt,
  KnownHost,
  Protocol,
  SessionTab,
  Snippet,
  SplitLayout,
  TCPCheckResult,
  TransferProgress,
  Tunnel,
  TunnelRuntimeState,
  VaultStatus,
  BitwardenItemSummary,
  BitwardenStatus,
} from '../types/models';

export interface ToastMessage {
  id: string;
  kind: 'info' | 'success' | 'error';
  text: string;
}

interface TermikState {
  initialized: boolean;
  appInfo: AppInfo | null;
  settings: AppSettings;
  resolvedTheme: 'dark' | 'light';
  vaultStatus: VaultStatus;
  folders: Folder[];
  connections: Connection[];
  knownHosts: KnownHost[];
  tunnels: Tunnel[];
  tunnelStates: Record<string, TunnelRuntimeState>;
  profiles: CredentialProfile[];
  snippets: Snippet[];
  bwStatus: BitwardenStatus;
  bwItems: BitwardenItemSummary[];
  activeTransfer: TransferProgress | null;

  tabs: SessionTab[];
  activeTabId: string | null;
  splitLayout: SplitLayout;
  multiExecEnabled: boolean;
  multiExecTabIds: string[];
  tunnelsViewOpen: boolean;
  toolsViewOpen: boolean;
  tcpStatusMap: Record<string, TCPCheckResult>;
  checkingTcp: boolean;

  sidebarCollapsed: boolean;
  notesOpen: boolean;
  searchOpen: boolean;
  settingsOpen: boolean;
  settingsTab: 'general' | 'security' | 'profiles' | 'knownHosts' | 'bitwarden' | 'importExport' | 'updates' | 'about' | 'rdp';
  quickConnectOpen: boolean;

  connectionModalOpen: boolean;
  editingConnection: Connection | null;
  prefillConnection: { name?: string; host?: string; port?: number; protocol?: Protocol } | null;
  defaultFolderId: string;

  folderModalOpen: boolean;
  editingFolder: Folder | null;

  tunnelModalOpen: boolean;
  editingTunnel: Tunnel | null;

  hostKeyPrompt: HostKeyPrompt | null;
  passwordPromptConnection: Connection | null;
  toasts: ToastMessage[];

  // Actions
  bootstrap: () => Promise<void>;
  refreshData: () => Promise<void>;
  refreshKnownHosts: () => Promise<void>;
  setVaultStatus: (status: VaultStatus) => void;
  updateSettings: (settings: AppSettings) => Promise<void>;
  syncSystemTheme: () => void;
  cycleTheme: () => Promise<void>;

  openConnectionModal: (
    conn?: Connection | null,
    folderId?: string,
    prefill?: { name?: string; host?: string; port?: number; protocol?: Protocol } | null
  ) => void;
  closeConnectionModal: () => void;
  openFolderModal: (folder?: Folder | null) => void;
  closeFolderModal: () => void;
  openTunnelModal: (tunnel?: Tunnel | null) => void;
  closeTunnelModal: () => void;

  setTunnelsViewOpen: (v: boolean) => void;
  setToolsViewOpen: (v: boolean) => void;
  checkAvailability: (folderId?: string) => Promise<void>;
  setTunnelState: (st: TunnelRuntimeState) => void;
  setActiveTransfer: (p: TransferProgress | null) => void;

  setSidebarCollapsed: (v: boolean) => void;
  toggleNotes: () => void;
  setSearchOpen: (v: boolean) => void;
  setSettingsOpen: (
    v: boolean,
    tab?: 'general' | 'security' | 'profiles' | 'knownHosts' | 'bitwarden' | 'importExport' | 'updates' | 'about' | 'rdp'
  ) => void;
  setQuickConnectOpen: (v: boolean) => void;
  setHostKeyPrompt: (p: HostKeyPrompt | null) => void;
  setPasswordPromptConnection: (c: Connection | null) => void;
  setBitwardenStatus: (st: BitwardenStatus) => void;
  refreshBitwarden: () => Promise<void>;

  pushToast: (text: string, kind?: 'info' | 'success' | 'error') => void;
  dismissToast: (id: string) => void;

  // Sessions
  openSavedConnection: (conn: Connection, overridePassword?: string) => Promise<void>;
  openQuickSSH: (req: ConnectSSHRequest) => Promise<void>;
  toggleTabSFTP: (tabId: string) => Promise<void>;
  toggleTabLogging: (tabId: string) => Promise<void>;
  sendToActiveTerminal: (text: string) => Promise<void>;
  broadcastTerminalInput: (sourceTabId: string, data: string) => Promise<void>;
  setSplitLayout: (layout: SplitLayout) => void;
  toggleMultiExec: () => void;
  toggleMultiExecTab: (tabId: string) => void;
  reconnectTab: (tabId: string) => Promise<void>;
  disconnectTab: (tabId: string) => Promise<void>;
  closeTab: (tabId: string, force?: boolean) => Promise<void>;
  closeConnectionSessions: (connectionId: string) => Promise<void>;
  duplicateTab: (tabId: string) => Promise<void>;
  renameTab: (tabId: string, title: string) => void;
  togglePinTab: (tabId: string) => void;
  reorderTabs: (fromId: string, toId: string) => void;
  closeOtherTabs: (tabId: string) => Promise<void>;
  closeTabsToRight: (tabId: string) => Promise<void>;
  closeAllTabs: () => Promise<void>;
  switchTabByOffset: (delta: number) => void;
  switchTabByIndex: (idx: number) => void;
  setActiveTab: (tabId: string) => void;
  markSessionClosed: (sessionId: string, reason: string) => void;
  updateTabComment: (tabId: string, comment: string) => Promise<void>;
}

const defaultSettings: AppSettings = {
  rdpSigningThumbprint: '',
  theme: 'system',
  terminalTheme: 'auto',
  terminalFontFamily: 'JetBrains Mono, Cascadia Code, Consolas, monospace',
  terminalFontSize: 14,
  copyOnSelect: true,
  rightClickPaste: true,
  keepAliveSec: 30,
  lockTimeoutMin: 15,
  sidebarWidth: 292,
  minimizeToTray: true,
  autoUpdateCheck: false,
};

function computeResolvedTheme(theme: AppSettings['theme']): 'dark' | 'light' {
  if (theme === 'dark' || theme === 'light') return theme;
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

function applyThemeClass(theme: AppSettings['theme']): 'dark' | 'light' {
  const resolved = computeResolvedTheme(theme);
  const root = document.documentElement;
  if (resolved === 'dark') {
    root.classList.add('dark');
  } else {
    root.classList.remove('dark');
  }
  return resolved;
}

export const useTermikStore = create<TermikState>((set, get) => ({
  initialized: false,
  appInfo: null,
  settings: defaultSettings,
  resolvedTheme: computeResolvedTheme('system'),
  vaultStatus: { initialized: false, unlocked: false, lockTimeoutMin: 15 },
  folders: [],
  connections: [],
  knownHosts: [],
  tunnels: [],
  tunnelStates: {},
  profiles: [],
  snippets: [],
  bwStatus: {
    configured: false,
    connected: false,
    serverUrl: '',
    mode: 'api_key',
    email: '',
    skipTlsVerify: false,
    itemCount: 0,
  },
  bwItems: [],
  activeTransfer: null,

  tabs: [],
  activeTabId: null,
  splitLayout: '1',
  multiExecEnabled: false,
  multiExecTabIds: [],
  tunnelsViewOpen: false,
  toolsViewOpen: false,
  tcpStatusMap: {},
  checkingTcp: false,

  sidebarCollapsed: false,
  notesOpen: false,
  searchOpen: false,
  settingsOpen: false,
  settingsTab: 'general',
  quickConnectOpen: false,

  connectionModalOpen: false,
  editingConnection: null,
  prefillConnection: null,
  defaultFolderId: '',

  folderModalOpen: false,
  editingFolder: null,

  tunnelModalOpen: false,
  editingTunnel: null,

  hostKeyPrompt: null,
  passwordPromptConnection: null,
  toasts: [],

  bootstrap: async () => {
    try {
      const [info, settings, vaultStatus] = await Promise.all([
        backend.getAppInfo(),
        backend.getSettings(),
        backend.getVaultStatus(),
      ]);
      const resolved = applyThemeClass(settings.theme);
      set({
        appInfo: info,
        settings,
        resolvedTheme: resolved,
        vaultStatus,
        initialized: true,
      });
      if (vaultStatus.unlocked) {
        await get().refreshData();
        void backend.autoStartTunnels();
      }
    } catch (err) {
      set({ initialized: true });
      get().pushToast(String(err), 'error');
    }
  },

  refreshData: async () => {
    try {
      const [folders, connections, knownHosts, tunnels, states, profiles, snippets, bwStatus, bwItems] =
        await Promise.all([
          backend.listFolders(),
          backend.listConnections(),
          backend.listKnownHosts(),
          backend.listTunnels(),
          backend.listTunnelStates(),
          backend.listCredentialProfiles(),
          backend.listSnippets(),
          backend.getBitwardenStatus(),
          backend.listBitwardenItems(),
        ]);
      const stateMap: Record<string, TunnelRuntimeState> = {};
      for (const st of states) {
        stateMap[st.tunnelId] = st;
      }
      set({
        folders,
        connections,
        knownHosts,
        tunnels,
        tunnelStates: stateMap,
        profiles,
        snippets: snippets || [],
        bwStatus,
        bwItems: bwItems || [],
      });
    } catch (err) {
      get().pushToast(`Не удалось загрузить данные: ${err}`, 'error');
    }
  },

  refreshBitwarden: async () => {
    try {
      const [bwStatus, bwItems] = await Promise.all([
        backend.getBitwardenStatus(),
        backend.listBitwardenItems(),
      ]);
      set({ bwStatus, bwItems: bwItems || [] });
    } catch {
      // ignore
    }
  },

  setBitwardenStatus: (st) => {
    set({ bwStatus: st });
    void backend.listBitwardenItems().then((items) => set({ bwItems: items || [] })).catch(() => {});
  },

  refreshKnownHosts: async () => {
    try {
      const knownHosts = await backend.listKnownHosts();
      set({ knownHosts });
    } catch {
      // ignore
    }
  },

  setVaultStatus: (status) => set({ vaultStatus: status }),

  updateSettings: async (settings) => {
    const resolved = applyThemeClass(settings.theme);
    set({ settings, resolvedTheme: resolved });
    await backend.saveSettings(settings);
    const vs = await backend.getVaultStatus();
    set({ vaultStatus: vs });
  },

  syncSystemTheme: () => {
    const cur = get().settings.theme;
    const resolved = applyThemeClass(cur);
    set({ resolvedTheme: resolved });
  },

  cycleTheme: async () => {
    const cur = get().settings;
    const order: AppSettings['theme'][] = ['system', 'light', 'dark'];
    const idx = order.indexOf(cur.theme);
    const nextTheme = order[(idx + 1) % order.length];
    const labels: Record<AppSettings['theme'], string> = {
      system: 'Тема: как в системе (авто)',
      light: 'Тема: светлая (день)',
      dark: 'Тема: тёмная (ночь)',
    };
    await get().updateSettings({ ...cur, theme: nextTheme });
    get().pushToast(labels[nextTheme], 'info');
  },

  openConnectionModal: (conn = null, folderId = '', prefill = null) =>
    set({
      connectionModalOpen: true,
      editingConnection: conn,
      prefillConnection: conn ? null : prefill,
      defaultFolderId: conn ? conn.folderId : folderId,
    }),

  closeConnectionModal: () =>
    set({
      connectionModalOpen: false,
      editingConnection: null,
      prefillConnection: null,
      defaultFolderId: '',
    }),

  openFolderModal: (folder = null) =>
    set({ folderModalOpen: true, editingFolder: folder }),

  closeFolderModal: () =>
    set({ folderModalOpen: false, editingFolder: null }),

  openTunnelModal: (tunnel = null) =>
    set({ tunnelModalOpen: true, editingTunnel: tunnel }),

  closeTunnelModal: () =>
    set({ tunnelModalOpen: false, editingTunnel: null }),

  setTunnelsViewOpen: (v) =>
    set((s) => ({ tunnelsViewOpen: v, toolsViewOpen: v ? false : s.toolsViewOpen })),

  setToolsViewOpen: (v) =>
    set((s) => ({ toolsViewOpen: v, tunnelsViewOpen: v ? false : s.tunnelsViewOpen })),

  checkAvailability: async (folderId = '') => {
    set({ checkingTcp: true });
    try {
      const results = await backend.checkConnectionsAvailability(folderId);
      set((s) => {
        const next = { ...s.tcpStatusMap };
        for (const r of results || []) {
          next[r.id] = r;
        }
        return { tcpStatusMap: next };
      });
      const online = (results || []).filter((r) => r.status === 'online').length;
      const offline = (results || []).filter((r) => r.status === 'offline').length;
      get().pushToast(
        `Проверка завершена: доступно ${online}, недоступно ${offline}`,
        offline > 0 ? 'info' : 'success'
      );
    } catch (err) {
      get().pushToast(`Ошибка проверки доступности: ${err}`, 'error');
    } finally {
      set({ checkingTcp: false });
    }
  },

  setTunnelState: (st) =>
    set((s) => ({
      tunnelStates: { ...s.tunnelStates, [st.tunnelId]: st },
    })),

  setActiveTransfer: (p) => set({ activeTransfer: p }),

  setSidebarCollapsed: (v) => set({ sidebarCollapsed: v }),
  toggleNotes: () => set((s) => ({ notesOpen: !s.notesOpen })),
  setSearchOpen: (v) => set({ searchOpen: v }),
  setSettingsOpen: (v, tab) =>
    set((s) => ({ settingsOpen: v, settingsTab: tab ?? s.settingsTab })),
  setQuickConnectOpen: (v) => set({ quickConnectOpen: v }),
  setHostKeyPrompt: (p) => set({ hostKeyPrompt: p }),
  setPasswordPromptConnection: (c) => set({ passwordPromptConnection: c }),

  pushToast: (text, kind = 'info') => {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
    set((s) => ({ toasts: [...s.toasts, { id, kind, text }] }));
    setTimeout(() => {
      set((s) => ({ toasts: s.toasts.filter((t) => t.id !== id) }));
    }, 4500);
  },

  dismissToast: (id) =>
    set((s) => ({ toasts: s.toasts.filter((t) => t.id !== id) })),

  openSavedConnection: async (conn, overridePassword) => {
    if (conn.protocol !== 'serial' && conn.credentialMode === 'ask' && !overridePassword) {
      set({ passwordPromptConnection: conn });
      return;
    }

    // WEB connections auto-start linked SSH tunnel (if any) and open in system browser
    if (conn.protocol === 'web') {
      try {
        const res = await backend.openWebConnection(conn.id);
        const msg = res.tunnelStarted
          ? `Туннель «${res.tunnelName}» запущен • открыт ${res.url}`
          : `Открыт ${res.url}`;
        get().pushToast(msg, 'success');
        void get().refreshData();
      } catch (err) {
        get().pushToast(`Ошибка открытия веб-ресурса: ${err}`, 'error');
      }
      return;
    }

    // RDP launches native mstsc.exe directly without opening an empty terminal tab
    if (conn.protocol === 'rdp') {
      try {
        const msg = await backend.launchRDP(conn.id, overridePassword || '');
        get().pushToast(msg, 'success');
        void get().refreshData();
      } catch (err) {
        get().pushToast(`Ошибка запуска RDP: ${err}`, 'error');
      }
      return;
    }

    const tabId = `tab-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
    const defaultPort =
      conn.protocol === 'serial'
        ? 115200
        : conn.protocol === 'ftp'
        ? 21
        : conn.protocol === 'vnc'
        ? 5900
        : 22;

    const newTab: SessionTab = {
      id: tabId,
      sessionId: '',
      connectionId: conn.id,
      title: conn.name,
      host: conn.host,
      port: conn.port || defaultPort,
      username: conn.username,
      protocol: conn.protocol,
      status: 'connecting',
      statusMessage:
        conn.protocol === 'serial'
          ? `Открытие порта ${conn.host}...`
          : `Подключение к ${conn.host}:${conn.port || defaultPort}...`,
      comment: conn.comment || '',
    };

    set((s) => ({
      tabs: [...s.tabs, newTab],
      activeTabId: tabId,
      tunnelsViewOpen: false,
    }));

    try {
      let sessionId = '';
      let vncWsUrl: string | undefined;
      let vncPassword: string | undefined;

      if (conn.protocol === 'ssh') {
        sessionId = await backend.connectSSH({
          connectionId: conn.id,
          overridePassword: overridePassword || '',
          cols: 110,
          rows: 32,
        });
      } else if (conn.protocol === 'sftp') {
        sessionId = await backend.connectSFTP(conn.id, overridePassword || '');
      } else if (conn.protocol === 'ftp') {
        sessionId = await backend.connectFTP(conn.id, overridePassword || '');
      } else if (conn.protocol === 'serial') {
        sessionId = await backend.connectSerial(conn.id);
      } else if (conn.protocol === 'vnc') {
        const info = await backend.connectVNC(conn.id, overridePassword || '');
        sessionId = info.sessionId;
        vncWsUrl = info.wsUrl;
        vncPassword = info.password;
      }

      set((s) => ({
        tabs: s.tabs.map((t) =>
          t.id === tabId
            ? {
                ...t,
                sessionId,
                sftpSessionId: conn.protocol === 'sftp' ? sessionId : t.sftpSessionId,
                vncWsUrl,
                vncPassword,
                status: 'connected',
                statusMessage: 'Подключено',
              }
            : t
        ),
      }));
      void get().refreshData();
    } catch (err) {
      set((s) => ({
        tabs: s.tabs.map((t) =>
          t.id === tabId
            ? { ...t, status: 'error', statusMessage: String(err) }
            : t
        ),
      }));
    }
  },

  openQuickSSH: async (req) => {
    const tabId = `tab-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
    const port = req.port || 22;
    const newTab: SessionTab = {
      id: tabId,
      sessionId: '',
      connectionId: '',
      title: `${req.username}@${req.host}`,
      host: req.host || '',
      port,
      username: req.username || '',
      protocol: 'ssh',
      status: 'connecting',
      statusMessage: `Подключение к ${req.host}:${port}...`,
      comment: '',
      quickConnectPayload: req,
    };

    set((s) => ({
      tabs: [...s.tabs, newTab],
      activeTabId: tabId,
      tunnelsViewOpen: false,
    }));

    try {
      const sessionId = await backend.connectSSH({
        ...req,
        cols: 110,
        rows: 32,
      });
      set((s) => ({
        tabs: s.tabs.map((t) =>
          t.id === tabId
            ? { ...t, sessionId, status: 'connected', statusMessage: 'Подключено' }
            : t
        ),
      }));
    } catch (err) {
      set((s) => ({
        tabs: s.tabs.map((t) =>
          t.id === tabId
            ? { ...t, status: 'error', statusMessage: String(err) }
            : t
        ),
      }));
    }
  },

  toggleTabSFTP: async (tabId) => {
    const tab = get().tabs.find((t) => t.id === tabId);
    if (!tab || tab.protocol !== 'ssh' || tab.status !== 'connected' || !tab.sessionId) return;

    if (tab.sftpOpen) {
      set((s) => ({
        tabs: s.tabs.map((t) => (t.id === tabId ? { ...t, sftpOpen: false } : t)),
      }));
      return;
    }

    if (tab.sftpSessionId) {
      set((s) => ({
        tabs: s.tabs.map((t) => (t.id === tabId ? { ...t, sftpOpen: true } : t)),
      }));
      return;
    }

    try {
      const sftpId = await backend.openSFTPForSSH(tab.sessionId);
      set((s) => ({
        tabs: s.tabs.map((t) =>
          t.id === tabId ? { ...t, sftpSessionId: sftpId, sftpOpen: true } : t
        ),
      }));
    } catch (err) {
      get().pushToast(`Не удалось открыть SFTP-панель: ${err}`, 'error');
    }
  },

  toggleTabLogging: async (tabId) => {
    const tab = get().tabs.find((t) => t.id === tabId);
    if (!tab || !tab.sessionId || tab.status !== 'connected') return;
    if (tab.protocol !== 'ssh' && tab.protocol !== 'serial') return;

    if (tab.isLogging) {
      const savedPath = await backend.stopSessionLog(tab.sessionId);
      set((s) => ({
        tabs: s.tabs.map((t) => (t.id === tabId ? { ...t, isLogging: false } : t)),
      }));
      if (savedPath) {
        get().pushToast(`Лог сессии сохранён: ${savedPath}`, 'success');
      }
    } else {
      try {
        const logPath = await backend.startSessionLog(tab.sessionId, tab.title);
        set((s) => ({
          tabs: s.tabs.map((t) => (t.id === tabId ? { ...t, isLogging: true } : t)),
        }));
        get().pushToast(`Запись лога начата: ${logPath}`, 'info');
      } catch (err) {
        get().pushToast(`Не удалось начать запись лога: ${err}`, 'error');
      }
    }
  },

  setSplitLayout: (layout) => set({ splitLayout: layout, tunnelsViewOpen: false }),

  toggleMultiExec: () => {
    const { multiExecEnabled, tabs } = get();
    if (multiExecEnabled) {
      set({ multiExecEnabled: false });
      return;
    }
    const eligible = tabs
      .filter((t) => (t.protocol === 'ssh' || t.protocol === 'serial') && t.status === 'connected')
      .map((t) => t.id);
    if (eligible.length < 2) {
      get().pushToast('Для Multi-Exec откройте минимум 2 активные SSH или Serial вкладки', 'info');
      return;
    }
    set({ multiExecEnabled: true, multiExecTabIds: eligible });
    get().pushToast(`Multi-Exec включён (${eligible.length} терминалов)`, 'success');
  },

  toggleMultiExecTab: (tabId) => {
    set((s) => {
      const exists = s.multiExecTabIds.includes(tabId);
      const next = exists
        ? s.multiExecTabIds.filter((id) => id !== tabId)
        : [...s.multiExecTabIds, tabId];
      return { multiExecTabIds: next };
    });
  },

  broadcastTerminalInput: async (sourceTabId, data) => {
    const { tabs, multiExecEnabled, multiExecTabIds } = get();
    const shouldBroadcast = multiExecEnabled && multiExecTabIds.includes(sourceTabId);
    const targetTabs = shouldBroadcast
      ? tabs.filter(
          (t) =>
            multiExecTabIds.includes(t.id) &&
            t.sessionId &&
            t.status === 'connected' &&
            (t.protocol === 'ssh' || t.protocol === 'serial')
        )
      : tabs.filter((t) => t.id === sourceTabId && t.sessionId);

    await Promise.all(
      targetTabs.map((t) =>
        t.protocol === 'serial'
          ? backend.writeSerial(t.sessionId, data).catch(() => {})
          : backend.writeSSH(t.sessionId, data).catch(() => {})
      )
    );
  },

  sendToActiveTerminal: async (text) => {
    const { tabs, activeTabId, multiExecEnabled, multiExecTabIds } = get();
    if (multiExecEnabled && multiExecTabIds.length > 0) {
      const targetTabs = tabs.filter(
        (t) =>
          multiExecTabIds.includes(t.id) &&
          t.sessionId &&
          t.status === 'connected' &&
          (t.protocol === 'ssh' || t.protocol === 'serial')
      );
      if (targetTabs.length === 0) {
        get().pushToast('Нет активных терминалов в Multi-Exec', 'info');
        return;
      }
      await Promise.all(
        targetTabs.map((t) =>
          t.protocol === 'serial'
            ? backend.writeSerial(t.sessionId, text).catch(() => {})
            : backend.writeSSH(t.sessionId, text).catch(() => {})
        )
      );
      return;
    }

    const tab = tabs.find((t) => t.id === activeTabId);
    if (!tab || !tab.sessionId || tab.status !== 'connected') {
      get().pushToast('Нет активной терминальной сессии', 'info');
      return;
    }
    if (tab.protocol === 'ssh') {
      await backend.writeSSH(tab.sessionId, text);
    } else if (tab.protocol === 'serial') {
      await backend.writeSerial(tab.sessionId, text);
    }
  },

  reconnectTab: async (tabId) => {
    const tab = get().tabs.find((t) => t.id === tabId);
    if (!tab) return;

    if (tab.sftpSessionId) {
      await backend.closeSFTP(tab.sftpSessionId).catch(() => {});
    }
    if (tab.sessionId) {
      if (tab.protocol === 'ssh') await backend.closeSSH(tab.sessionId).catch(() => {});
      if (tab.protocol === 'serial') await backend.closeSerial(tab.sessionId).catch(() => {});
      if (tab.protocol === 'ftp') await backend.closeFTP(tab.sessionId).catch(() => {});
      if (tab.protocol === 'vnc') await backend.closeVNC(tab.sessionId).catch(() => {});
    }

    set((s) => ({
      tabs: s.tabs.map((t) =>
        t.id === tabId
          ? {
              ...t,
              sessionId: '',
              sftpSessionId: undefined,
              sftpOpen: false,
              vncWsUrl: undefined,
              status: 'connecting',
              statusMessage: 'Переподключение...',
            }
          : t
      ),
    }));

    try {
      let sessionId = '';
      let vncWsUrl: string | undefined;
      let vncPassword: string | undefined;

      if (tab.protocol === 'ssh') {
        const req: ConnectSSHRequest = tab.connectionId
          ? { connectionId: tab.connectionId, cols: 110, rows: 32 }
          : { ...(tab.quickConnectPayload || {}), cols: 110, rows: 32 };
        sessionId = await backend.connectSSH(req);
      } else if (tab.protocol === 'sftp') {
        sessionId = await backend.connectSFTP(tab.connectionId, '');
      } else if (tab.protocol === 'ftp') {
        sessionId = await backend.connectFTP(tab.connectionId, '');
      } else if (tab.protocol === 'serial') {
        sessionId = await backend.connectSerial(tab.connectionId);
      } else if (tab.protocol === 'vnc') {
        const info = await backend.connectVNC(tab.connectionId, '');
        sessionId = info.sessionId;
        vncWsUrl = info.wsUrl;
        vncPassword = info.password;
      }

      set((s) => ({
        tabs: s.tabs.map((t) =>
          t.id === tabId
            ? {
                ...t,
                sessionId,
                sftpSessionId: tab.protocol === 'sftp' ? sessionId : undefined,
                vncWsUrl,
                vncPassword,
                status: 'connected',
                statusMessage: 'Подключено',
              }
            : t
        ),
      }));
    } catch (err) {
      set((s) => ({
        tabs: s.tabs.map((t) =>
          t.id === tabId
            ? { ...t, status: 'error', statusMessage: String(err) }
            : t
        ),
      }));
    }
  },

  disconnectTab: async (tabId) => {
    const tab = get().tabs.find((t) => t.id === tabId);
    if (!tab) return;
    if (tab.sftpSessionId) {
      await backend.closeSFTP(tab.sftpSessionId).catch(() => {});
    }
    if (tab.sessionId) {
      if (tab.protocol === 'ssh') await backend.closeSSH(tab.sessionId).catch(() => {});
      if (tab.protocol === 'serial') await backend.closeSerial(tab.sessionId).catch(() => {});
      if (tab.protocol === 'ftp') await backend.closeFTP(tab.sessionId).catch(() => {});
      if (tab.protocol === 'vnc') await backend.closeVNC(tab.sessionId).catch(() => {});
    }
    set((s) => ({
      tabs: s.tabs.map((t) =>
        t.id === tabId
          ? {
              ...t,
              sessionId: '',
              sftpSessionId: undefined,
              sftpOpen: false,
              isLogging: false,
              status: 'disconnected',
              statusMessage: 'Отключено пользователем',
            }
          : t
      ),
    }));
  },

  closeTab: async (tabId, force = false) => {
    const tab = get().tabs.find((t) => t.id === tabId);
    if (!tab) return;
    if (tab.pinned && !force) return;
    if (tab.sftpSessionId) {
      await backend.closeSFTP(tab.sftpSessionId).catch(() => {});
    }
    if (tab.sessionId) {
      if (tab.protocol === 'ssh') await backend.closeSSH(tab.sessionId).catch(() => {});
      if (tab.protocol === 'serial') await backend.closeSerial(tab.sessionId).catch(() => {});
      if (tab.protocol === 'ftp') await backend.closeFTP(tab.sessionId).catch(() => {});
      if (tab.protocol === 'vnc') await backend.closeVNC(tab.sessionId).catch(() => {});
    }
    set((s) => {
      const idx = s.tabs.findIndex((t) => t.id === tabId);
      const nextTabs = s.tabs.filter((t) => t.id !== tabId);
      const nextMultiIds = s.multiExecTabIds.filter((id) => id !== tabId);
      let nextActive = s.activeTabId;
      if (s.activeTabId === tabId) {
        nextActive = nextTabs[idx]?.id ?? nextTabs[idx - 1]?.id ?? null;
      }
      return {
        tabs: nextTabs,
        activeTabId: nextActive,
        multiExecTabIds: nextMultiIds,
        multiExecEnabled: nextMultiIds.length >= 2 ? s.multiExecEnabled : false,
      };
    });
  },

  closeConnectionSessions: async (connectionId) => {
    const matching = get().tabs.filter((t) => t.connectionId === connectionId);
    for (const tab of matching) {
      await get().closeTab(tab.id, true);
    }
  },

  duplicateTab: async (tabId) => {
    const tab = get().tabs.find((t) => t.id === tabId);
    if (!tab) return;
    if (tab.connectionId) {
      const conn = get().connections.find((c) => c.id === tab.connectionId);
      if (conn) {
        await get().openSavedConnection(conn);
        return;
      }
    }
    if (tab.quickConnectPayload) {
      await get().openQuickSSH(tab.quickConnectPayload);
    }
  },

  renameTab: (tabId, title) => {
    const clean = title.trim();
    if (!clean) return;
    set((s) => ({
      tabs: s.tabs.map((t) => (t.id === tabId ? { ...t, title: clean } : t)),
    }));
  },

  togglePinTab: (tabId) => {
    set((s) => {
      const updated = s.tabs.map((t) =>
        t.id === tabId ? { ...t, pinned: !t.pinned } : t
      );
      const pinned = updated.filter((t) => t.pinned);
      const unpinned = updated.filter((t) => !t.pinned);
      return { tabs: [...pinned, ...unpinned] };
    });
  },

  reorderTabs: (fromId, toId) => {
    if (fromId === toId) return;
    set((s) => {
      const fromIdx = s.tabs.findIndex((t) => t.id === fromId);
      const toIdx = s.tabs.findIndex((t) => t.id === toId);
      if (fromIdx < 0 || toIdx < 0) return s;
      const next = [...s.tabs];
      const [moved] = next.splice(fromIdx, 1);
      next.splice(toIdx, 0, moved);
      return { tabs: next };
    });
  },

  closeOtherTabs: async (tabId) => {
    const toClose = get().tabs.filter((t) => t.id !== tabId && !t.pinned);
    for (const t of toClose) {
      await get().closeTab(t.id, true);
    }
    set({ activeTabId: tabId, tunnelsViewOpen: false });
  },

  closeTabsToRight: async (tabId) => {
    const idx = get().tabs.findIndex((t) => t.id === tabId);
    if (idx < 0) return;
    const toClose = get().tabs.slice(idx + 1).filter((t) => !t.pinned);
    for (const t of toClose) {
      await get().closeTab(t.id, true);
    }
  },

  closeAllTabs: async () => {
    const unpinned = get().tabs.filter((t) => !t.pinned);
    const targets = unpinned.length > 0 ? unpinned : get().tabs;
    for (const t of targets) {
      await get().closeTab(t.id, true);
    }
  },

  switchTabByOffset: (delta) => {
    const { tabs, activeTabId } = get();
    if (tabs.length === 0) return;
    const idx = tabs.findIndex((t) => t.id === activeTabId);
    const base = idx < 0 ? 0 : idx;
    const nextIdx = (base + delta + tabs.length) % tabs.length;
    set({ activeTabId: tabs[nextIdx].id, tunnelsViewOpen: false });
  },

  switchTabByIndex: (idx) => {
    const { tabs } = get();
    if (idx < 0 || idx >= tabs.length) return;
    set({ activeTabId: tabs[idx].id, tunnelsViewOpen: false });
  },

  setActiveTab: (tabId) => set({ activeTabId: tabId, tunnelsViewOpen: false, toolsViewOpen: false }),

  markSessionClosed: (sessionId, reason) => {
    set((s) => ({
      tabs: s.tabs.map((t) =>
        t.sessionId === sessionId && t.status !== 'error'
          ? { ...t, status: 'disconnected', statusMessage: reason }
          : t
      ),
    }));
  },

  updateTabComment: async (tabId, comment) => {
    const tab = get().tabs.find((t) => t.id === tabId);
    if (!tab) return;
    set((s) => ({
      tabs: s.tabs.map((t) => (t.id === tabId ? { ...t, comment } : t)),
      connections: tab.connectionId
        ? s.connections.map((c) => (c.id === tab.connectionId ? { ...c, comment } : c))
        : s.connections,
    }));
    if (tab.connectionId) {
      await backend.updateConnectionComment(tab.connectionId, comment);
    }
  },
}));
