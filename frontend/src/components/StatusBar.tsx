import React from 'react';
import { Cloud, Database, Lock, Network, ShieldCheck, Terminal } from 'lucide-react';
import { backend } from '../api/backend';
import { ru } from '../i18n/ru';
import { useTermikStore } from '../store/useTermikStore';

export const StatusBar: React.FC = () => {
  const {
    appInfo,
    vaultStatus,
    vwStatus,
    tabs,
    activeTabId,
    tunnelStates,
    setTunnelsViewOpen,
    setSettingsOpen,
  } = useTermikStore();
  const activeTab = tabs.find((t) => t.id === activeTabId) || null;
  const activeCount = tabs.filter((t) => t.status === 'connected').length;
  const activeTunnels = Object.values(tunnelStates).filter((s) => s.status === 'active').length;

  return (
    <footer className="h-7 shrink-0 px-3 flex items-center justify-between bg-slate-100 dark:bg-surface-950 border-t border-slate-200 dark:border-slate-800 text-[11px] text-slate-500 dark:text-slate-400 select-none">
      <div className="flex items-center gap-3 min-w-0">
        <button
          onClick={() => void backend.lockVault()}
          className="flex items-center gap-1 text-emerald-500 hover:text-emerald-400 transition-colors"
          title="Нажмите, чтобы заблокировать сейф (Ctrl+L)"
        >
          {vaultStatus.unlocked ? (
            <ShieldCheck className="w-3.5 h-3.5" />
          ) : (
            <Lock className="w-3.5 h-3.5 text-amber-400" />
          )}
          <span>{vaultStatus.unlocked ? ru.vault.unlocked : ru.vault.locked}</span>
        </button>

        {appInfo && (
          <div className="hidden md:flex items-center gap-1 truncate" title={appInfo.dbPath}>
            <Database className="w-3 h-3 shrink-0" />
            <span>{appInfo.isPortable ? 'Portable (./data)' : 'AppData'}</span>
          </div>
        )}

        <div className="flex items-center gap-1">
          <Terminal className="w-3 h-3" />
          <span>Сессий: {activeCount}</span>
        </div>

        <button
          onClick={() => setTunnelsViewOpen(true)}
          className={`flex items-center gap-1 hover:text-blue-400 transition-colors ${
            activeTunnels > 0 ? 'text-emerald-400' : ''
          }`}
          title="Открыть менеджер SSH-туннелей"
        >
          <Network className="w-3 h-3" />
          <span>Туннелей: {activeTunnels}</span>
        </button>

        {vwStatus.configured && (
          <button
            onClick={() => setSettingsOpen(true, 'vaultwarden')}
            className={`flex items-center gap-1 hover:text-blue-400 transition-colors ${
              vwStatus.connected ? 'text-emerald-400' : 'text-amber-400'
            }`}
            title="Настройки Vaultwarden / Bitwarden"
          >
            <Cloud className="w-3 h-3" />
            <span>
              Vaultwarden / Bitwarden{vwStatus.connected ? `: ${vwStatus.itemCount}` : ' (не синхр.)'}
            </span>
          </button>
        )}
      </div>

      <div className="flex items-center gap-3 min-w-0">
        {activeTab && (
          <span className="truncate font-mono text-[11px] text-slate-400">
            {activeTab.protocol.toUpperCase()} • {activeTab.username}@{activeTab.host}:{activeTab.port}
          </span>
        )}
        {appInfo && <span className="shrink-0">v{appInfo.version}</span>}
      </div>
    </footer>
  );
};
