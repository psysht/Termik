import React, { useMemo, useState } from 'react';
import {
  Activity,
  ChevronDown,
  ChevronRight,
  Copy,
  ExternalLink,
  Folder as FolderIcon,
  FolderOpen,
  FolderPlus,
  KeyRound,
  Lock,
  MessageSquareText,
  Monitor,
  Moon,
  Network,
  Pencil,
  Play,
  Plus,
  Search,
  Settings,
  Square,
  Star,
  Sun,
  Terminal,
  Trash2,
  User,
  Wrench,
  Zap,
} from 'lucide-react';
import { backend } from '../api/backend';
import { ru } from '../i18n/ru';
import { useTermikStore } from '../store/useTermikStore';
import { Connection, Folder, Protocol, PROTOCOL_META } from '../types/models';

const PROTOCOL_FILTERS: Array<{ id: 'all' | Protocol; label: string }> = [
  { id: 'all', label: 'Все' },
  { id: 'ssh', label: 'SSH' },
  { id: 'sftp', label: 'SFTP' },
  { id: 'ftp', label: 'FTP' },
  { id: 'vnc', label: 'VNC' },
  { id: 'rdp', label: 'RDP' },
  { id: 'serial', label: 'COM' },
  { id: 'web', label: 'WEB' },
];

export const Sidebar: React.FC = () => {
  const {
    folders,
    connections,
    tabs,
    settings,
    tunnels,
    tunnelStates,
    tunnelsViewOpen,
    toolsViewOpen,
    tcpStatusMap,
    checkingTcp,
    setTunnelsViewOpen,
    setToolsViewOpen,
    checkAvailability,
    setActiveTab,
    closeConnectionSessions,
    cycleTheme,
    sidebarCollapsed,
    openConnectionModal,
    openFolderModal,
    openSavedConnection,
    setSearchOpen,
    setSettingsOpen,
    setQuickConnectOpen,
    refreshData,
    pushToast,
  } = useTermikStore();

  const [filterProto, setFilterProto] = useState<'all' | 'fav' | Protocol>('all');
  const [inlineQuery, setInlineQuery] = useState('');
  const [dragConnId, setDragConnId] = useState<string | null>(null);
  const [dragOverFolderId, setDragOverFolderId] = useState<string | null>(null);

  const filteredConnections = useMemo(() => {
    const q = inlineQuery.trim().toLowerCase();
    return connections.filter((c) => {
      if (filterProto === 'fav') {
        if (!c.isFavorite) return false;
      } else if (filterProto !== 'all' && c.protocol !== filterProto) {
        return false;
      }
      if (!q) return true;
      return (
        c.name.toLowerCase().includes(q) ||
        c.host.toLowerCase().includes(q) ||
        c.username.toLowerCase().includes(q) ||
        c.comment.toLowerCase().includes(q) ||
        c.tags.some((t) => t.toLowerCase().includes(q))
      );
    });
  }, [connections, filterProto, inlineQuery]);

  const favorites = useMemo(
    () => filteredConnections.filter((c) => c.isFavorite),
    [filteredConnections]
  );

  const toggleFolder = async (folder: Folder) => {
    await backend.setFolderExpanded(folder.id, !folder.isExpanded);
    await refreshData();
  };

  const handleDeleteFolder = async (folder: Folder) => {
    if (!window.confirm(`Удалить папку «${folder.name}»? Подключения внутри будут перенесены на уровень выше.`)) {
      return;
    }
    await backend.deleteFolder(folder.id);
    await refreshData();
    pushToast(`Папка «${folder.name}» удалена`, 'info');
  };

  const handleDeleteConnection = async (conn: Connection) => {
    if (!window.confirm(`Удалить подключение «${conn.name}»?`)) {
      return;
    }
    await backend.deleteConnection(conn.id);
    await refreshData();
    pushToast(`Подключение «${conn.name}» удалено`, 'info');
  };

  const handleDuplicate = async (conn: Connection) => {
    await backend.duplicateConnection(conn.id);
    await refreshData();
    pushToast(`Создана копия «${conn.name}»`, 'success');
  };

  const handleDropToFolder = async (targetFolderId: string) => {
    if (!dragConnId) return;
    const conn = connections.find((c) => c.id === dragConnId);
    setDragConnId(null);
    setDragOverFolderId(null);
    if (!conn || conn.folderId === targetFolderId) return;
    await backend.moveConnection(conn.id, targetFolderId);
    await refreshData();
  };

  const renderConnectionRow = (conn: Connection, depth: number) => {
    const meta = PROTOCOL_META[conn.protocol] || PROTOCOL_META.ssh;
    const tcpState = tcpStatusMap[conn.id];
    const openTabs = tabs.filter(
      (t) =>
        t.connectionId === conn.id &&
        (t.status === 'connected' || t.status === 'connecting')
    );
    const isConnected = openTabs.length > 0;
    const isConnecting = isConnected && openTabs.every((t) => t.status === 'connecting');

    const handlePrimaryClick = () => {
      if (isConnected) {
        setActiveTab(openTabs[0].id);
      } else {
        void openSavedConnection(conn);
      }
    };

    return (
      <div
        key={conn.id}
        draggable
        onDragStart={() => setDragConnId(conn.id)}
        onDragEnd={() => {
          setDragConnId(null);
          setDragOverFolderId(null);
        }}
        onDoubleClick={() => void openSavedConnection(conn)}
        style={{ paddingLeft: `${10 + depth * 14}px` }}
        className="group flex items-center justify-between gap-1.5 pr-2 py-1.5 rounded-lg cursor-pointer hover:bg-slate-200/70 dark:hover:bg-slate-800/70 transition-colors"
        title={
          conn.comment
            ? `${conn.name} (${conn.host}:${conn.port})\n\nКомментарий:\n${conn.comment}`
            : `${conn.name} (${conn.host}:${conn.port})`
        }
      >
        <div
          className="flex items-center gap-2 min-w-0 flex-1"
          onClick={handlePrimaryClick}
        >
          {conn.color ? (
            <span
              className="w-1.5 h-4 rounded-full shrink-0"
              style={{ backgroundColor: conn.color }}
            />
          ) : null}
          <span
            className={`text-[10px] font-semibold px-1.5 py-0.5 rounded border shrink-0 ${meta.badgeClass}`}
          >
            {meta.short}
          </span>
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-1.5">
              {isConnected && (
                <span
                  className={`w-2 h-2 rounded-full shrink-0 ${
                    isConnecting ? 'bg-amber-400 animate-pulse' : 'bg-emerald-400'
                  }`}
                  title={`Активных вкладок: ${openTabs.length}`}
                />
              )}
              <span className="text-[13px] font-medium text-slate-800 dark:text-slate-100 truncate">
                {conn.name}
              </span>
              {openTabs.length > 1 && (
                <span className="text-[10px] px-1 rounded bg-emerald-500/20 text-emerald-400 font-mono shrink-0">
                  ×{openTabs.length}
                </span>
              )}
              {conn.comment && (
                <MessageSquareText className="w-3 h-3 text-blue-400 shrink-0" />
              )}
              {conn.isFavorite && (
                <Star className="w-3 h-3 text-amber-400 fill-amber-400 shrink-0" />
              )}
            </div>
            <div className="text-[11px] text-slate-500 dark:text-slate-400 truncate">
              {conn.username ? `${conn.username}@` : ''}
              {conn.host}
              {conn.port && conn.port !== meta.defaultPort ? `:${conn.port}` : ''}
            </div>
          </div>
        </div>

        {/* TCP availability indicator (hidden on hover so action icons show cleanly) */}
        {tcpState && (
          <span
            className={`group-hover:hidden text-[10px] font-mono shrink-0 ${
              tcpState.status === 'online'
                ? 'text-emerald-500 dark:text-emerald-400'
                : tcpState.status === 'jump'
                ? 'text-slate-400'
                : 'text-red-400'
            }`}
            title={
              tcpState.status === 'online'
                ? `Порт доступен (${tcpState.latencyMs} мс)`
                : tcpState.status === 'jump'
                ? 'Подключение через Jump-хост'
                : tcpState.error || 'Порт недоступен'
            }
          >
            {tcpState.status === 'online'
              ? `${tcpState.latencyMs} мс`
              : tcpState.status === 'jump'
              ? 'jump'
              : 'offline'}
          </span>
        )}

        <div className="hidden group-hover:flex items-center gap-0.5 shrink-0">
          {isConnected ? (
            <>
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  void closeConnectionSessions(conn.id);
                }}
                className="p-1 rounded hover:bg-red-500/20 text-red-400 hover:text-red-300"
                title="Остановить подключение (закрыть активные вкладки)"
              >
                <Square className="w-3.5 h-3.5 fill-current" />
              </button>
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  void openSavedConnection(conn);
                }}
                className="p-1 rounded hover:bg-blue-500/20 text-slate-400 hover:text-blue-400"
                title="Открыть ещё одну вкладку"
              >
                <Plus className="w-3.5 h-3.5" />
              </button>
            </>
          ) : conn.protocol === 'web' ? (
            <>
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  void openSavedConnection(conn);
                }}
                className="p-1 rounded hover:bg-pink-500/20 text-slate-400 hover:text-pink-400"
                title="Открыть в браузере"
              >
                <ExternalLink className="w-3.5 h-3.5" />
              </button>
              <button
                onClick={async (e) => {
                  e.stopPropagation();
                  try {
                    const creds = await backend.getWebCredentials(conn.id);
                    if (!creds.username) {
                      pushToast('Логин не задан', 'info');
                      return;
                    }
                    await navigator.clipboard.writeText(creds.username);
                    pushToast('Логин скопирован в буфер обмена', 'success');
                  } catch (err) {
                    pushToast(String(err), 'error');
                  }
                }}
                className="p-1 rounded hover:bg-slate-300/60 dark:hover:bg-slate-700 text-slate-400 hover:text-slate-200"
                title="Копировать логин"
              >
                <User className="w-3.5 h-3.5" />
              </button>
              <button
                onClick={async (e) => {
                  e.stopPropagation();
                  try {
                    const creds = await backend.getWebCredentials(conn.id);
                    if (!creds.password) {
                      pushToast('Пароль не задан', 'info');
                      return;
                    }
                    await navigator.clipboard.writeText(creds.password);
                    pushToast('Пароль скопирован в буфер обмена', 'success');
                  } catch (err) {
                    pushToast(String(err), 'error');
                  }
                }}
                className="p-1 rounded hover:bg-amber-500/20 text-slate-400 hover:text-amber-400"
                title="Копировать пароль"
              >
                <KeyRound className="w-3.5 h-3.5" />
              </button>
            </>
          ) : (
            <button
              onClick={(e) => {
                e.stopPropagation();
                void openSavedConnection(conn);
              }}
              className="p-1 rounded hover:bg-blue-500/20 text-slate-400 hover:text-blue-400"
              title="Подключиться"
            >
              <Play className="w-3.5 h-3.5" />
            </button>
          )}
          <button
            onClick={(e) => {
              e.stopPropagation();
              openConnectionModal(conn);
            }}
            className="p-1 rounded hover:bg-slate-300/60 dark:hover:bg-slate-700 text-slate-400 hover:text-slate-200"
            title="Редактировать"
          >
            <Pencil className="w-3.5 h-3.5" />
          </button>
          {!isConnected && (
            <button
              onClick={(e) => {
                e.stopPropagation();
                void handleDuplicate(conn);
              }}
              className="p-1 rounded hover:bg-slate-300/60 dark:hover:bg-slate-700 text-slate-400 hover:text-slate-200"
              title="Дублировать"
            >
              <Copy className="w-3.5 h-3.5" />
            </button>
          )}
          <button
            onClick={(e) => {
              e.stopPropagation();
              void handleDeleteConnection(conn);
            }}
            className="p-1 rounded hover:bg-red-500/20 text-slate-400 hover:text-red-400"
            title="Удалить"
          >
            <Trash2 className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    );
  };

  const renderFolderTree = (parentId: string, depth: number) => {
    const childFolders = folders.filter((f) => f.parentId === parentId);
    const childConns = filteredConnections.filter((c) => c.folderId === parentId);

    return (
      <>
        {childFolders.map((folder) => {
          const isDropTarget = dragOverFolderId === folder.id;
          return (
            <div key={folder.id}>
              <div
                onDragOver={(e) => {
                  e.preventDefault();
                  setDragOverFolderId(folder.id);
                }}
                onDragLeave={() => setDragOverFolderId(null)}
                onDrop={(e) => {
                  e.preventDefault();
                  void handleDropToFolder(folder.id);
                }}
                onClick={() => void toggleFolder(folder)}
                style={{ paddingLeft: `${8 + depth * 14}px` }}
                className={`group flex items-center justify-between pr-2 py-1.5 rounded-lg cursor-pointer transition-colors ${
                  isDropTarget
                    ? 'bg-blue-500/20 ring-1 ring-blue-500/60'
                    : 'hover:bg-slate-200/60 dark:hover:bg-slate-800/60'
                }`}
              >
                <div className="flex items-center gap-1.5 min-w-0">
                  {folder.isExpanded ? (
                    <ChevronDown className="w-3.5 h-3.5 text-slate-400 shrink-0" />
                  ) : (
                    <ChevronRight className="w-3.5 h-3.5 text-slate-400 shrink-0" />
                  )}
                  {folder.isExpanded ? (
                    <FolderOpen
                      className="w-4 h-4 shrink-0 text-blue-400"
                      style={folder.color ? { color: folder.color } : undefined}
                    />
                  ) : (
                    <FolderIcon
                      className="w-4 h-4 shrink-0 text-blue-400"
                      style={folder.color ? { color: folder.color } : undefined}
                    />
                  )}
                  <span className="text-[13px] font-medium text-slate-700 dark:text-slate-200 truncate">
                    {folder.name}
                  </span>
                </div>

                <div className="hidden group-hover:flex items-center gap-0.5 shrink-0">
                  <button
                    onClick={(e) => {
                      e.stopPropagation();
                      void checkAvailability(folder.id);
                    }}
                    className="p-1 rounded hover:bg-emerald-500/20 text-slate-400 hover:text-emerald-400"
                    title="Проверить доступность серверов в папке (TCP)"
                  >
                    <Activity className="w-3.5 h-3.5" />
                  </button>
                  <button
                    onClick={(e) => {
                      e.stopPropagation();
                      openConnectionModal(null, folder.id);
                    }}
                    className="p-1 rounded hover:bg-slate-300/60 dark:hover:bg-slate-700 text-slate-400 hover:text-blue-400"
                    title="Добавить подключение в папку"
                  >
                    <Plus className="w-3.5 h-3.5" />
                  </button>
                  <button
                    onClick={(e) => {
                      e.stopPropagation();
                      openFolderModal(folder);
                    }}
                    className="p-1 rounded hover:bg-slate-300/60 dark:hover:bg-slate-700 text-slate-400 hover:text-slate-200"
                    title="Изменить папку"
                  >
                    <Pencil className="w-3.5 h-3.5" />
                  </button>
                  <button
                    onClick={(e) => {
                      e.stopPropagation();
                      void handleDeleteFolder(folder);
                    }}
                    className="p-1 rounded hover:bg-red-500/20 text-slate-400 hover:text-red-400"
                    title="Удалить папку"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
              {folder.isExpanded && renderFolderTree(folder.id, depth + 1)}
            </div>
          );
        })}

        {childConns.map((conn) => renderConnectionRow(conn, depth))}
      </>
    );
  };

  const activeTunnelsCount = Object.values(tunnelStates).filter(
    (s) => s.status === 'active'
  ).length;

  if (sidebarCollapsed) {
    return null;
  }

  return (
    <aside className="w-[292px] shrink-0 h-full flex flex-col bg-slate-50 dark:bg-surface-850 border-r border-slate-200 dark:border-slate-800 select-none">
      {/* Header */}
      <div className="px-3.5 pt-3.5 pb-2.5 flex items-center justify-between border-b border-slate-200 dark:border-slate-800/80">
        <div className="flex items-center gap-2">
          <img
            src="/icon.png"
            alt="Termik"
            className="w-7 h-7 rounded-lg shadow-sm select-none"
            draggable={false}
          />
          <span className="font-semibold text-sm tracking-tight text-slate-900 dark:text-slate-100">
            {ru.appName}
          </span>
        </div>
        <div className="flex items-center gap-1">
          <button
            onClick={() => void cycleTheme()}
            className="p-1.5 rounded-lg text-slate-500 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-200 dark:hover:bg-slate-800 transition-colors"
            title={
              settings.theme === 'system'
                ? 'Оформление: как в системе (нажмите для смены)'
                : settings.theme === 'light'
                ? 'Оформление: светлое / день (нажмите для смены)'
                : 'Оформление: тёмное / ночь (нажмите для смены)'
            }
          >
            {settings.theme === 'system' ? (
              <Monitor className="w-4 h-4" />
            ) : settings.theme === 'light' ? (
              <Sun className="w-4 h-4 text-amber-500" />
            ) : (
              <Moon className="w-4 h-4 text-blue-400" />
            )}
          </button>
          <button
            onClick={() => void backend.lockVault()}
            className="p-1.5 rounded-lg text-slate-500 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-200 dark:hover:bg-slate-800 transition-colors"
            title="Заблокировать сейф (Ctrl+L)"
          >
            <Lock className="w-4 h-4" />
          </button>
          <button
            onClick={() => setSettingsOpen(true)}
            className="p-1.5 rounded-lg text-slate-500 hover:text-slate-900 dark:hover:text-slate-100 hover:bg-slate-200 dark:hover:bg-slate-800 transition-colors"
            title={ru.sidebar.settings}
          >
            <Settings className="w-4 h-4" />
          </button>
        </div>
      </div>

      {/* Action buttons */}
      <div className="p-2.5 space-y-2 border-b border-slate-200 dark:border-slate-800/80">
        <div className="flex items-center gap-1.5">
          <button
            onClick={() => openConnectionModal(null, '')}
            className="flex-1 flex items-center justify-center gap-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-white text-xs font-medium py-1.5 px-2.5 transition-colors"
            title="Новое подключение (Ctrl+N)"
          >
            <Plus className="w-3.5 h-3.5" />
            <span>{ru.sidebar.newConnection}</span>
          </button>
          <button
            onClick={() => openFolderModal(null)}
            className="p-1.5 rounded-lg bg-slate-200/80 dark:bg-surface-800 hover:bg-slate-300/70 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 transition-colors"
            title="Новая папка"
          >
            <FolderPlus className="w-4 h-4" />
          </button>
          <button
            onClick={() => setQuickConnectOpen(true)}
            className="p-1.5 rounded-lg bg-slate-200/80 dark:bg-surface-800 hover:bg-slate-300/70 dark:hover:bg-slate-700 text-amber-500 transition-colors"
            title="Быстрое SSH-подключение"
          >
            <Zap className="w-4 h-4" />
          </button>
        </div>

        {/* Inline search */}
        <div className="relative">
          <Search className="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
          <input
            type="text"
            value={inlineQuery}
            onChange={(e) => setInlineQuery(e.target.value)}
            placeholder={ru.sidebar.searchPlaceholder}
            className="w-full rounded-lg bg-white dark:bg-surface-900 border border-slate-200 dark:border-slate-800 pl-8 pr-12 py-1.5 text-xs text-slate-800 dark:text-slate-100 placeholder:text-slate-400 focus:outline-none focus:border-blue-500"
          />
          <button
            onClick={() => setSearchOpen(true)}
            className="absolute right-1.5 top-1/2 -translate-y-1/2 text-[10px] px-1.5 py-0.5 rounded bg-slate-200/80 dark:bg-slate-800 text-slate-500 hover:text-slate-300"
          >
            Ctrl+K
          </button>
        </div>

        {/* Protocol filter grid (3x3, zero horizontal scroll, zero shift) */}
        <div className="grid grid-cols-3 gap-1">
          {PROTOCOL_FILTERS.map((p) => (
            <button
              key={p.id}
              onClick={() => setFilterProto(p.id)}
              className={`py-1 rounded-md text-[11px] font-medium text-center border transition-colors ${
                filterProto === p.id
                  ? 'bg-blue-600/20 text-blue-400 border-blue-500/40'
                  : 'border-transparent text-slate-500 hover:text-slate-300 hover:bg-slate-200/60 dark:hover:bg-slate-800/60'
              }`}
            >
              {p.label}
            </button>
          ))}
          <button
            onClick={() => setFilterProto(filterProto === 'fav' ? 'all' : 'fav')}
            className={`py-1 rounded-md text-[11px] font-medium flex items-center justify-center gap-1 border transition-colors ${
              filterProto === 'fav'
                ? 'bg-amber-500/20 text-amber-400 border-amber-500/40'
                : 'border-transparent text-slate-500 hover:text-amber-400 hover:bg-slate-200/60 dark:hover:bg-slate-800/60'
            }`}
            title="Только избранные"
          >
            <Star className={`w-3 h-3 ${filterProto === 'fav' ? 'fill-amber-400' : ''}`} />
          </button>
        </div>
      </div>

      {/* Tree area */}
      <div
        className="flex-1 overflow-y-auto p-2 space-y-3"
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          if (e.target === e.currentTarget) {
            void handleDropToFolder('');
          }
        }}
      >
        {favorites.length > 0 && (
          <div>
            <div className="px-2 mb-1 text-[10px] font-semibold uppercase tracking-wider text-slate-400 flex items-center gap-1">
              <Star className="w-3 h-3 text-amber-400" />
              <span>{ru.sidebar.favorites}</span>
            </div>
            <div className="space-y-0.5">
              {favorites.map((c) => renderConnectionRow(c, 0))}
            </div>
          </div>
        )}

        <div>
          <div className="px-2 mb-1 flex items-center justify-between text-[10px] font-semibold uppercase tracking-wider text-slate-400">
            <span>
              {ru.sidebar.allConnections} ({filteredConnections.length})
            </span>
            <button
              onClick={() => void checkAvailability('')}
              disabled={checkingTcp}
              className="p-0.5 rounded hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-400 hover:text-emerald-400 transition-colors"
              title="Проверить доступность всех серверов (TCP)"
            >
              <Activity className={`w-3.5 h-3.5 ${checkingTcp ? 'animate-pulse text-blue-400' : ''}`} />
            </button>
          </div>
          {folders.length === 0 && filteredConnections.length === 0 ? (
            <div className="px-3 py-8 text-center">
              <p className="text-xs font-medium text-slate-500 dark:text-slate-400">
                {ru.sidebar.empty}
              </p>
              <p className="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
                {ru.sidebar.emptyHint}
              </p>
            </div>
          ) : (
            <div className="space-y-0.5">{renderFolderTree('', 0)}</div>
          )}
        </div>
      </div>

      {/* Bottom Tunnels & Tools bar */}
      <div className="p-2 border-t border-slate-200 dark:border-slate-800 grid grid-cols-2 gap-1.5">
        <button
          onClick={() => setTunnelsViewOpen(!tunnelsViewOpen)}
          className={`flex items-center justify-between px-2.5 py-2 rounded-xl text-xs font-medium transition-colors ${
            tunnelsViewOpen
              ? 'bg-blue-600/20 text-blue-400 border border-blue-500/40'
              : 'bg-slate-200/60 dark:bg-surface-800 hover:bg-slate-300/70 dark:hover:bg-slate-700/70 text-slate-700 dark:text-slate-200'
          }`}
        >
          <span className="flex items-center gap-1.5 min-w-0">
            <Network className="w-3.5 h-3.5 text-blue-400 shrink-0" />
            <span className="truncate">Туннели</span>
          </span>
          <span className="text-[10px] shrink-0">
            {activeTunnelsCount > 0 ? (
              <span className="px-1.5 py-0.5 rounded-full bg-emerald-500/20 text-emerald-400 font-semibold">
                {activeTunnelsCount}
              </span>
            ) : (
              <span className="text-slate-400">{tunnels.length}</span>
            )}
          </span>
        </button>

        <button
          onClick={() => setToolsViewOpen(!toolsViewOpen)}
          className={`flex items-center justify-center gap-1.5 px-2.5 py-2 rounded-xl text-xs font-medium transition-colors ${
            toolsViewOpen
              ? 'bg-blue-600/20 text-blue-400 border border-blue-500/40'
              : 'bg-slate-200/60 dark:bg-surface-800 hover:bg-slate-300/70 dark:hover:bg-slate-700/70 text-slate-700 dark:text-slate-200'
          }`}
        >
          <Wrench className="w-3.5 h-3.5 text-blue-400 shrink-0" />
          <span className="truncate">Инструменты</span>
        </button>
      </div>
    </aside>
  );
};
