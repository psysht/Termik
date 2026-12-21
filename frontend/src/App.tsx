import React, { useEffect } from 'react';
import { Plus, Search, Terminal, Zap } from 'lucide-react';
import { backend } from './api/backend';
import { CommandPalette } from './components/CommandPalette';
import { ConnectionModal } from './components/ConnectionModal';
import { FileManagerPane } from './components/FileManagerPane';
import { FolderModal } from './components/FolderModal';
import { HostKeyModal } from './components/HostKeyModal';
import { NotesDrawer } from './components/NotesDrawer';
import { PasswordPromptModal } from './components/PasswordPromptModal';
import { QuickConnectModal } from './components/QuickConnectModal';
import { SettingsModal } from './components/SettingsModal';
import { Sidebar } from './components/Sidebar';
import { StatusBar } from './components/StatusBar';
import { TabBar } from './components/TabBar';
import { TerminalPane } from './components/TerminalPane';
import { TunnelModal } from './components/TunnelModal';
import { TunnelsView } from './components/TunnelsView';
import { VaultGate } from './components/VaultGate';
import { VNCPane } from './components/VNCPane';
import { ru } from './i18n/ru';
import { useTermikStore } from './store/useTermikStore';
import type {
  HostKeyPrompt,
  TerminalClosedEvent,
  TransferProgress,
  TunnelRuntimeState,
  VaultwardenStatus,
} from './types/models';

export const App: React.FC = () => {
  const {
    initialized,
    vaultStatus,
    tabs,
    activeTabId,
    tunnelsViewOpen,
    toasts,
    bootstrap,
    syncSystemTheme,
    setVaultStatus,
    markSessionClosed,
    setHostKeyPrompt,
    setTunnelState,
    setActiveTransfer,
    setVaultwardenStatus,
    setSearchOpen,
    openConnectionModal,
    setSidebarCollapsed,
    setQuickConnectOpen,
    closeTab,
    switchTabByOffset,
    switchTabByIndex,
    dismissToast,
  } = useTermikStore();

  useEffect(() => {
    void bootstrap();
  }, [bootstrap]);

  // Listen for OS Dark/Light mode changes live
  useEffect(() => {
    const mq = window.matchMedia('(prefers-color-scheme: dark)');
    const onChange = () => syncSystemTheme();
    mq.addEventListener('change', onChange);
    return () => mq.removeEventListener('change', onChange);
  }, [syncSystemTheme]);

  // Global backend events
  useEffect(() => {
    const offLocked = backend.onEvent<boolean>('vault:locked', () => {
      setVaultStatus({ ...useTermikStore.getState().vaultStatus, unlocked: false });
    });
    const offClosed = backend.onEvent<TerminalClosedEvent>('terminal:closed', (ev) => {
      markSessionClosed(ev.sessionId, ev.reason);
    });
    const offHostKey = backend.onEvent<HostKeyPrompt>('ssh:hostkey', (prompt) => {
      setHostKeyPrompt(prompt);
    });
    const offTunnel = backend.onEvent<TunnelRuntimeState>('tunnel:status', (st) => {
      setTunnelState(st);
    });
    const offTransfer = backend.onEvent<TransferProgress>('transfer:progress', (p) => {
      setActiveTransfer(p.status === 'running' ? p : null);
    });
    const offVW = backend.onEvent<VaultwardenStatus>('vaultwarden:status', (st) => {
      setVaultwardenStatus(st);
    });
    return () => {
      offLocked();
      offClosed();
      offHostKey();
      offTunnel();
      offTransfer();
      offVW();
    };
  }, [setVaultStatus, markSessionClosed, setHostKeyPrompt, setTunnelState, setActiveTransfer, setVaultwardenStatus]);

  // Global keyboard shortcuts
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (!useTermikStore.getState().vaultStatus.unlocked) return;

      if (e.ctrlKey && !e.shiftKey && e.code === 'KeyK') {
        e.preventDefault();
        setSearchOpen(true);
      } else if (e.ctrlKey && !e.shiftKey && e.code === 'KeyN') {
        e.preventDefault();
        openConnectionModal(null, '');
      } else if (e.ctrlKey && !e.shiftKey && e.code === 'KeyB') {
        e.preventDefault();
        const cur = useTermikStore.getState().sidebarCollapsed;
        setSidebarCollapsed(!cur);
      } else if (e.ctrlKey && !e.shiftKey && e.code === 'KeyL') {
        e.preventDefault();
        void backend.lockVault();
      } else if (e.ctrlKey && !e.shiftKey && e.code === 'KeyW') {
        const curTab = useTermikStore.getState().activeTabId;
        if (curTab) {
          e.preventDefault();
          void closeTab(curTab);
        }
      } else if (e.ctrlKey && e.code === 'Tab') {
        e.preventDefault();
        switchTabByOffset(e.shiftKey ? -1 : 1);
      } else if (e.ctrlKey && !e.shiftKey && !e.altKey && e.code.startsWith('Digit')) {
        const num = Number(e.code.replace('Digit', ''));
        if (num >= 1 && num <= 9) {
          e.preventDefault();
          switchTabByIndex(num - 1);
        }
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [setSearchOpen, openConnectionModal, setSidebarCollapsed, closeTab, switchTabByOffset, switchTabByIndex]);

  if (!initialized) {
    return (
      <div className="h-full w-full flex items-center justify-center bg-surface-950 text-slate-400 text-sm">
        Загрузка Termik...
      </div>
    );
  }

  if (!vaultStatus.initialized || !vaultStatus.unlocked) {
    return <VaultGate />;
  }

  return (
    <div className="h-full w-full flex flex-col bg-white dark:bg-surface-900 text-slate-900 dark:text-slate-100">
      <div className="flex-1 flex min-h-0">
        <Sidebar />

        <div className="flex-1 flex flex-col min-w-0">
          <TabBar />

          <div className="flex-1 flex min-h-0 relative">
            <main className="flex-1 relative min-w-0 bg-slate-50 dark:bg-surface-900">
              {tunnelsViewOpen ? (
                <TunnelsView />
              ) : tabs.length === 0 ? (
                <div className="h-full w-full flex flex-col items-center justify-center p-8 text-center select-none">
                  <div className="w-16 h-16 rounded-2xl bg-blue-600/10 border border-blue-500/20 flex items-center justify-center text-blue-500 mb-5">
                    <Terminal className="w-8 h-8" />
                  </div>
                  <h2 className="text-lg font-semibold text-slate-800 dark:text-slate-100">
                    {ru.tabs.emptyTitle}
                  </h2>
                  <p className="text-xs text-slate-500 dark:text-slate-400 max-w-md mt-1.5 leading-relaxed">
                    {ru.tabs.emptySubtitle}
                  </p>
                  <div className="mt-6 flex flex-wrap items-center justify-center gap-2.5 text-xs">
                    <button
                      onClick={() => openConnectionModal(null, '')}
                      className="flex items-center gap-1.5 px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium shadow-sm shadow-blue-600/20 transition-colors"
                    >
                      <Plus className="w-4 h-4" />
                      <span>Новое подключение</span>
                    </button>
                    <button
                      onClick={() => setQuickConnectOpen(true)}
                      className="flex items-center gap-1.5 px-4 py-2 rounded-xl bg-slate-200 dark:bg-surface-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-800 dark:text-slate-100 font-medium transition-colors"
                    >
                      <Zap className="w-4 h-4 text-amber-400" />
                      <span>Быстрый SSH</span>
                    </button>
                    <button
                      onClick={() => setSearchOpen(true)}
                      className="flex items-center gap-1.5 px-4 py-2 rounded-xl bg-slate-200 dark:bg-surface-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-800 dark:text-slate-100 font-medium transition-colors"
                    >
                      <Search className="w-4 h-4 text-slate-400" />
                      <span>Поиск (Ctrl+K)</span>
                    </button>
                  </div>
                </div>
              ) : (
                tabs.map((tab) => {
                  const active = tab.id === activeTabId && !tunnelsViewOpen;
                  if (tab.protocol === 'sftp' || tab.protocol === 'ftp') {
                    return (
                      <div key={tab.id} className={`h-full w-full ${active ? 'flex flex-col' : 'hidden'}`}>
                        {tab.status !== 'connected' ? (
                          <div className="h-full w-full flex items-center justify-center text-xs text-slate-400">
                            {tab.statusMessage || 'Подключение...'}
                          </div>
                        ) : (
                          <FileManagerPane
                            sftpSessionId={tab.sessionId}
                            protocol={tab.protocol}
                            isActive={active}
                          />
                        )}
                      </div>
                    );
                  }
                  if (tab.protocol === 'vnc') {
                    return <VNCPane key={tab.id} tab={tab} isActive={active} />;
                  }
                  return <TerminalPane key={tab.id} tab={tab} isActive={active} />;
                })
              )}
            </main>

            {!tunnelsViewOpen && <NotesDrawer />}
          </div>
        </div>
      </div>

      <StatusBar />

      {/* Modals */}
      <ConnectionModal />
      <FolderModal />
      <TunnelModal />
      <QuickConnectModal />
      <CommandPalette />
      <SettingsModal />
      <HostKeyModal />
      <PasswordPromptModal />

      {/* Toasts */}
      <div className="fixed bottom-10 right-4 z-50 flex flex-col gap-2 max-w-sm">
        {toasts.map((t) => (
          <div
            key={t.id}
            onClick={() => dismissToast(t.id)}
            className={`cursor-pointer rounded-xl px-3.5 py-2.5 text-xs shadow-xl border backdrop-blur-md transition-all ${
              t.kind === 'error'
                ? 'bg-red-950/90 border-red-500/40 text-red-200'
                : t.kind === 'success'
                ? 'bg-emerald-950/90 border-emerald-500/40 text-emerald-200'
                : 'bg-surface-850/95 border-slate-700 text-slate-200'
            }`}
          >
            {t.text}
          </div>
        ))}
      </div>
    </div>
  );
};

export default App;
