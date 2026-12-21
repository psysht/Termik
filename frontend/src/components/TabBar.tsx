import React, { useEffect, useRef, useState } from 'react';
import {
  ChevronDown,
  CircleDot,
  Columns2,
  CopyPlus,
  FolderKanban,
  LayoutGrid,
  MessageSquareText,
  PanelLeft,
  Pencil,
  Pin,
  PinOff,
  Radio,
  RefreshCw,
  Square,
  X,
  XCircle,
  Zap,
} from 'lucide-react';
import { ru } from '../i18n/ru';
import { useTermikStore } from '../store/useTermikStore';

interface ContextMenuState {
  tabId: string;
  x: number;
  y: number;
}

export const TabBar: React.FC = () => {
  const {
    tabs,
    activeTabId,
    splitLayout,
    multiExecEnabled,
    multiExecTabIds,
    sidebarCollapsed,
    notesOpen,
    setSidebarCollapsed,
    setActiveTab,
    setSplitLayout,
    toggleMultiExec,
    closeTab,
    disconnectTab,
    reconnectTab,
    duplicateTab,
    renameTab,
    togglePinTab,
    reorderTabs,
    closeOtherTabs,
    closeTabsToRight,
    closeAllTabs,
    toggleTabSFTP,
    toggleTabLogging,
    toggleNotes,
    setQuickConnectOpen,
    tunnelsViewOpen,
    toolsViewOpen,
  } = useTermikStore();

  const [dragTabId, setDragTabId] = useState<string | null>(null);
  const [dragOverTabId, setDragOverTabId] = useState<string | null>(null);
  const [ctxMenu, setCtxMenu] = useState<ContextMenuState | null>(null);
  const [tabsMenuOpen, setTabsMenuOpen] = useState(false);

  const menuRef = useRef<HTMLDivElement | null>(null);
  const tabsMenuRef = useRef<HTMLDivElement | null>(null);

  const activeTab =
    !tunnelsViewOpen && !toolsViewOpen
      ? tabs.find((t) => t.id === activeTabId) || null
      : null;
  const ctxTab = ctxMenu ? tabs.find((t) => t.id === ctxMenu.tabId) || null : null;

  // Close menus on outside click or Escape
  useEffect(() => {
    const onDocClick = (e: MouseEvent) => {
      if (ctxMenu && menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setCtxMenu(null);
      }
      if (tabsMenuOpen && tabsMenuRef.current && !tabsMenuRef.current.contains(e.target as Node)) {
        setTabsMenuOpen(false);
      }
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setCtxMenu(null);
        setTabsMenuOpen(false);
      }
    };
    window.addEventListener('mousedown', onDocClick);
    window.addEventListener('keydown', onKey);
    return () => {
      window.removeEventListener('mousedown', onDocClick);
      window.removeEventListener('keydown', onKey);
    };
  }, [ctxMenu, tabsMenuOpen]);

  const handleRename = (tabId: string, currentTitle: string) => {
    setCtxMenu(null);
    const next = window.prompt('Название вкладки:', currentTitle);
    if (next && next.trim()) {
      renameTab(tabId, next);
    }
  };

  return (
    <div className="relative h-10 shrink-0 flex items-center justify-between bg-slate-100 dark:bg-surface-900 border-b border-slate-200 dark:border-slate-800 px-2 select-none">
      <div className="flex items-center gap-1 min-w-0 flex-1 overflow-x-auto no-scrollbar">
        <button
          onClick={() => setSidebarCollapsed(!sidebarCollapsed)}
          className="p-1.5 rounded-lg text-slate-500 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800 transition-colors shrink-0 mr-1"
          title="Показать / скрыть панель подключений (Ctrl+B)"
        >
          <PanelLeft className="w-4 h-4" />
        </button>

        {tabs.map((tab) => {
          const isActive = tab.id === activeTabId && !tunnelsViewOpen && !toolsViewOpen;
          const isDropTarget = dragOverTabId === tab.id && dragTabId !== tab.id;
          const dotColor =
            tab.status === 'connected'
              ? 'bg-emerald-400'
              : tab.status === 'connecting'
              ? 'bg-amber-400 animate-pulse'
              : tab.status === 'error'
              ? 'bg-red-500'
              : 'bg-slate-500';

          return (
            <div
              key={tab.id}
              draggable
              onDragStart={() => setDragTabId(tab.id)}
              onDragOver={(e) => {
                e.preventDefault();
                setDragOverTabId(tab.id);
              }}
              onDragLeave={() => setDragOverTabId(null)}
              onDrop={(e) => {
                e.preventDefault();
                if (dragTabId) reorderTabs(dragTabId, tab.id);
                setDragTabId(null);
                setDragOverTabId(null);
              }}
              onDragEnd={() => {
                setDragTabId(null);
                setDragOverTabId(null);
              }}
              onClick={() => setActiveTab(tab.id)}
              onAuxClick={(e) => {
                if (e.button === 1) {
                  e.preventDefault();
                  void closeTab(tab.id);
                }
              }}
              onContextMenu={(e) => {
                e.preventDefault();
                setCtxMenu({ tabId: tab.id, x: e.clientX, y: e.clientY });
              }}
              title={`${tab.title} (${tab.host}) — ПКМ для управления вкладкой`}
              className={`group flex items-center gap-2 max-w-[220px] px-3 py-1.5 rounded-t-lg text-xs cursor-pointer border-b-2 transition-colors shrink-0 ${
                isDropTarget ? 'ring-1 ring-blue-500/70' : ''
              } ${
                isActive
                  ? 'bg-white dark:bg-surface-800 text-slate-900 dark:text-slate-100 border-blue-500 font-medium'
                  : 'text-slate-500 dark:text-slate-400 border-transparent hover:bg-slate-200/60 dark:hover:bg-surface-850 hover:text-slate-200'
              }`}
            >
              <span className={`w-2 h-2 rounded-full shrink-0 ${dotColor}`} />
              <span className="truncate">{tab.title}</span>
              {tab.pinned ? (
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    togglePinTab(tab.id);
                  }}
                  className="p-0.5 rounded text-blue-400 hover:bg-slate-300 dark:hover:bg-slate-700"
                  title="Открепить вкладку"
                >
                  <Pin className="w-3 h-3" />
                </button>
              ) : (
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    void closeTab(tab.id);
                  }}
                  className="p-0.5 rounded opacity-60 group-hover:opacity-100 hover:bg-slate-300 dark:hover:bg-slate-700"
                  title={ru.tabs.close}
                >
                  <X className="w-3 h-3" />
                </button>
              )}
            </div>
          );
        })}

        <button
          onClick={() => setQuickConnectOpen(true)}
          className="p-1.5 rounded-lg text-slate-400 hover:text-amber-400 hover:bg-slate-200 dark:hover:bg-slate-800 transition-colors shrink-0"
          title="Быстрое SSH-подключение"
        >
          <Zap className="w-3.5 h-3.5" />
        </button>
      </div>

      {/* Right toolbar: Split + Multi-Exec + active session tools + tabs dropdown */}
      <div className="flex items-center gap-1 pl-2 shrink-0">
        {tabs.length >= 2 && !tunnelsViewOpen && !toolsViewOpen && (
          <>
            <div
              className="flex items-center bg-slate-200/80 dark:bg-surface-850 rounded-lg p-0.5 border border-slate-300/60 dark:border-slate-800 mr-1"
              title="Режим отображения вкладок (1 / 2 рядом / сетка 2×2)"
            >
              <button
                onClick={() => setSplitLayout('1')}
                className={`px-1.5 py-0.5 rounded text-[11px] font-medium transition-colors ${
                  splitLayout === '1'
                    ? 'bg-white dark:bg-surface-800 text-blue-400 shadow-xs'
                    : 'text-slate-500 hover:text-slate-300'
                }`}
                title="Одна вкладка"
              >
                1
              </button>
              <button
                onClick={() => setSplitLayout('2')}
                className={`p-1 rounded transition-colors ${
                  splitLayout === '2'
                    ? 'bg-white dark:bg-surface-800 text-blue-400 shadow-xs'
                    : 'text-slate-500 hover:text-slate-300'
                }`}
                title="Сплит: 2 панели рядом"
              >
                <Columns2 className="w-3.5 h-3.5" />
              </button>
              <button
                onClick={() => setSplitLayout('4')}
                className={`p-1 rounded transition-colors ${
                  splitLayout === '4'
                    ? 'bg-white dark:bg-surface-800 text-blue-400 shadow-xs'
                    : 'text-slate-500 hover:text-slate-300'
                }`}
                title="Сетка: до 4 панелей (2×2)"
              >
                <LayoutGrid className="w-3.5 h-3.5" />
              </button>
            </div>

            <button
              onClick={toggleMultiExec}
              className={`flex items-center gap-1 px-2 py-1 rounded-lg text-xs font-medium transition-colors mr-1 ${
                multiExecEnabled
                  ? 'bg-amber-500/20 text-amber-400 border border-amber-500/40'
                  : 'text-slate-500 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800'
              }`}
              title="Multi-Exec: отправка команд одновременно во все выбранные терминалы"
            >
              <Radio className={`w-3.5 h-3.5 ${multiExecEnabled ? 'animate-pulse' : ''}`} />
              <span className="hidden lg:inline">
                Multi-Exec{multiExecEnabled ? ` (${multiExecTabIds.length})` : ''}
              </span>
            </button>
          </>
        )}

        {activeTab && (
          <>
            {activeTab.protocol === 'ssh' && activeTab.status === 'connected' && (
              <button
                onClick={() => void toggleTabSFTP(activeTab.id)}
                className={`flex items-center gap-1 px-2 py-1 rounded-lg text-xs transition-colors ${
                  activeTab.sftpOpen
                    ? 'bg-sky-500/20 text-sky-400 border border-sky-500/30'
                    : 'text-slate-500 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800'
                }`}
                title="Открыть / скрыть боковую панель SFTP"
              >
                <FolderKanban className="w-3.5 h-3.5" />
                <span className="hidden sm:inline">SFTP</span>
              </button>
            )}
            {(activeTab.protocol === 'ssh' || activeTab.protocol === 'serial') &&
              activeTab.status === 'connected' && (
                <button
                  onClick={() => void toggleTabLogging(activeTab.id)}
                  className={`flex items-center gap-1 px-2 py-1 rounded-lg text-xs transition-colors ${
                    activeTab.isLogging
                      ? 'bg-red-500/20 text-red-400 border border-red-500/30'
                      : 'text-slate-500 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800'
                  }`}
                  title={activeTab.isLogging ? 'Остановить запись лога' : 'Записывать вывод терминала в файл'}
                >
                  <CircleDot className={`w-3.5 h-3.5 ${activeTab.isLogging ? 'animate-pulse' : ''}`} />
                  <span className="hidden sm:inline">{activeTab.isLogging ? 'Запись' : 'Лог'}</span>
                </button>
              )}
            {activeTab.status === 'connected' ? (
              <button
                onClick={() => void disconnectTab(activeTab.id)}
                className="flex items-center gap-1 px-2 py-1 rounded-lg text-xs text-red-400 hover:bg-red-500/15 transition-colors"
                title="Остановить текущую сессию"
              >
                <Square className="w-3 h-3 fill-current" />
                <span className="hidden md:inline">Стоп</span>
              </button>
            ) : (
              <button
                onClick={() => void reconnectTab(activeTab.id)}
                className="flex items-center gap-1 px-2 py-1 rounded-lg text-xs text-slate-500 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800 transition-colors"
                title={ru.tabs.reconnect}
              >
                <RefreshCw className="w-3.5 h-3.5" />
                <span className="hidden sm:inline">{ru.tabs.reconnect}</span>
              </button>
            )}
            <button
              onClick={toggleNotes}
              className={`flex items-center gap-1 px-2 py-1 rounded-lg text-xs transition-colors ${
                notesOpen
                  ? 'bg-blue-600/20 text-blue-400 border border-blue-500/30'
                  : 'text-slate-500 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800'
              }`}
              title={ru.tabs.notes}
            >
              <MessageSquareText className="w-3.5 h-3.5" />
              <span className="hidden sm:inline">{ru.tabs.notes}</span>
              {activeTab.comment && (
                <span className="w-1.5 h-1.5 rounded-full bg-blue-400" />
              )}
            </button>
          </>
        )}

        {/* All tabs dropdown */}
        {tabs.length > 0 && (
          <div className="relative" ref={tabsMenuRef}>
            <button
              onClick={() => setTabsMenuOpen((v) => !v)}
              className="flex items-center gap-1 px-1.5 py-1 rounded-lg text-xs text-slate-400 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800 transition-colors"
              title="Список и управление вкладками"
            >
              <span className="text-[11px] font-mono">{tabs.length}</span>
              <ChevronDown className="w-3.5 h-3.5" />
            </button>

            {tabsMenuOpen && (
              <div className="absolute right-0 top-9 z-50 w-64 rounded-xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-700 shadow-2xl p-1.5 text-xs">
                <div className="px-2 py-1 text-[10px] font-semibold uppercase tracking-wider text-slate-400">
                  Открытые вкладки ({tabs.length})
                </div>
                <div className="max-h-60 overflow-y-auto space-y-0.5 my-1">
                  {tabs.map((t, idx) => (
                    <div
                      key={t.id}
                      onClick={() => {
                        setActiveTab(t.id);
                        setTabsMenuOpen(false);
                      }}
                      className={`flex items-center justify-between gap-2 px-2 py-1.5 rounded-lg cursor-pointer ${
                        t.id === activeTabId
                          ? 'bg-blue-600/20 text-blue-400 font-medium'
                          : 'text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800'
                      }`}
                    >
                      <div className="flex items-center gap-2 min-w-0">
                        <span className="text-[10px] font-mono text-slate-500 w-3">
                          {idx < 9 ? idx + 1 : '•'}
                        </span>
                        <span className="truncate">{t.title}</span>
                      </div>
                      <button
                        onClick={(e) => {
                          e.stopPropagation();
                          void closeTab(t.id, true);
                        }}
                        className="p-0.5 rounded text-slate-400 hover:text-red-400"
                      >
                        <X className="w-3 h-3" />
                      </button>
                    </div>
                  ))}
                </div>
                <div className="border-t border-slate-200 dark:border-slate-800 pt-1 mt-1">
                  <button
                    onClick={() => {
                      setTabsMenuOpen(false);
                      void closeAllTabs();
                    }}
                    className="w-full flex items-center gap-2 px-2 py-1.5 rounded-lg text-red-400 hover:bg-red-500/15"
                  >
                    <XCircle className="w-3.5 h-3.5" />
                    <span>Закрыть все вкладки</span>
                  </button>
                </div>
              </div>
            )}
          </div>
        )}
      </div>

      {/* Tab right-click context menu */}
      {ctxMenu && ctxTab && (
        <div
          ref={menuRef}
          style={{ left: Math.min(ctxMenu.x, window.innerWidth - 220), top: ctxMenu.y }}
          className="fixed z-50 w-52 rounded-xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-700 shadow-2xl p-1.5 text-xs space-y-0.5"
        >
          <button
            onClick={() => {
              setCtxMenu(null);
              void reconnectTab(ctxTab.id);
            }}
            className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            <RefreshCw className="w-3.5 h-3.5 text-slate-400" />
            <span>Переподключить</span>
          </button>

          {ctxTab.status === 'connected' && (
            <button
              onClick={() => {
                setCtxMenu(null);
                void disconnectTab(ctxTab.id);
              }}
              className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-red-400 hover:bg-red-500/15"
            >
              <Square className="w-3.5 h-3.5 fill-current" />
              <span>Остановить сессию</span>
            </button>
          )}

          <button
            onClick={() => {
              setCtxMenu(null);
              void duplicateTab(ctxTab.id);
            }}
            className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            <CopyPlus className="w-3.5 h-3.5 text-slate-400" />
            <span>Дублировать вкладку</span>
          </button>

          <button
            onClick={() => handleRename(ctxTab.id, ctxTab.title)}
            className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            <Pencil className="w-3.5 h-3.5 text-slate-400" />
            <span>Переименовать вкладку</span>
          </button>

          <button
            onClick={() => {
              setCtxMenu(null);
              togglePinTab(ctxTab.id);
            }}
            className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            {ctxTab.pinned ? (
              <>
                <PinOff className="w-3.5 h-3.5 text-blue-400" />
                <span>Открепить вкладку</span>
              </>
            ) : (
              <>
                <Pin className="w-3.5 h-3.5 text-slate-400" />
                <span>Закрепить вкладку</span>
              </>
            )}
          </button>

          <div className="border-t border-slate-200 dark:border-slate-800 my-1" />

          {!ctxTab.pinned && (
            <button
              onClick={() => {
                setCtxMenu(null);
                void closeTab(ctxTab.id);
              }}
              className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
            >
              <X className="w-3.5 h-3.5 text-slate-400" />
              <span>Закрыть вкладку</span>
            </button>
          )}

          <button
            onClick={() => {
              setCtxMenu(null);
              void closeOtherTabs(ctxTab.id);
            }}
            className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            <X className="w-3.5 h-3.5 text-slate-400" />
            <span>Закрыть остальные</span>
          </button>

          <button
            onClick={() => {
              setCtxMenu(null);
              void closeTabsToRight(ctxTab.id);
            }}
            className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
          >
            <X className="w-3.5 h-3.5 text-slate-400" />
            <span>Закрыть вкладки справа</span>
          </button>

          <button
            onClick={() => {
              setCtxMenu(null);
              void closeAllTabs();
            }}
            className="w-full flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-red-400 hover:bg-red-500/15"
          >
            <XCircle className="w-3.5 h-3.5" />
            <span>Закрыть все вкладки</span>
          </button>
        </div>
      )}
    </div>
  );
};
