import React from 'react';
import {
  ArrowRight,
  Copy,
  Network,
  Pencil,
  Play,
  Plus,
  Square,
  Trash2,
} from 'lucide-react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';
import type { Tunnel } from '../types/models';

function formatBytes(n: number): string {
  if (!n) return '0 Б';
  if (n < 1024) return `${n} Б`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} КБ`;
  return `${(n / (1024 * 1024)).toFixed(2)} МБ`;
}

const TYPE_LABELS: Record<Tunnel['tunnelType'], { badge: string; cls: string }> = {
  local: {
    badge: 'Local (-L)',
    cls: 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30',
  },
  remote: {
    badge: 'Remote (-R)',
    cls: 'bg-violet-500/15 text-violet-400 border-violet-500/30',
  },
  dynamic: {
    badge: 'SOCKS5 (-D)',
    cls: 'bg-amber-500/15 text-amber-400 border-amber-500/30',
  },
};

export const TunnelsView: React.FC = () => {
  const {
    tunnels,
    tunnelStates,
    connections,
    openTunnelModal,
    refreshData,
    pushToast,
  } = useTermikStore();

  const connMap = new Map(connections.map((c) => [c.id, c]));

  const handleStart = async (t: Tunnel) => {
    try {
      await backend.startTunnel(t.id);
      pushToast(`Туннель «${t.name}» запущен`, 'success');
    } catch (err) {
      pushToast(`Ошибка запуска «${t.name}»: ${err}`, 'error');
    }
  };

  const handleStop = async (t: Tunnel) => {
    await backend.stopTunnel(t.id);
    pushToast(`Туннель «${t.name}» остановлен`, 'info');
  };

  const handleDelete = async (t: Tunnel) => {
    if (!window.confirm(`Удалить SSH-туннель «${t.name}»?`)) return;
    await backend.deleteTunnel(t.id);
    await refreshData();
    pushToast(`Туннель «${t.name}» удалён`, 'info');
  };

  return (
    <div className="h-full w-full flex flex-col bg-slate-50 dark:bg-surface-900 overflow-hidden">
      <div className="px-6 py-4 flex items-center justify-between border-b border-slate-200 dark:border-slate-800">
        <div className="flex items-center gap-2.5">
          <div className="w-9 h-9 rounded-xl bg-blue-600/15 border border-blue-500/30 flex items-center justify-center text-blue-400">
            <Network className="w-5 h-5" />
          </div>
          <div>
            <h1 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
              Менеджер SSH-туннелей
            </h1>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              Локальный проброс портов (-L), обратный проброс (-R) и динамический SOCKS5-прокси (-D)
            </p>
          </div>
        </div>
        <button
          onClick={() => openTunnelModal(null)}
          className="flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-xs font-medium shadow-sm shadow-blue-600/20"
        >
          <Plus className="w-4 h-4" />
          <span>Новый туннель</span>
        </button>
      </div>

      <div className="flex-1 overflow-y-auto p-6">
        {tunnels.length === 0 ? (
          <div className="h-full flex flex-col items-center justify-center text-center max-w-md mx-auto">
            <Network className="w-10 h-10 text-slate-600 mb-3" />
            <div className="text-sm font-medium text-slate-700 dark:text-slate-200">
              Пока нет настроенных SSH-туннелей
            </div>
            <p className="text-xs text-slate-500 mt-1.5">
              Создайте проброс портов к базе данных, веб-панели или поднимите SOCKS5-прокси через любой сохранённый SSH-сервер.
            </p>
            <button
              onClick={() => openTunnelModal(null)}
              className="mt-4 px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-xs font-medium"
            >
              Создать первый туннель
            </button>
          </div>
        ) : (
          <div className="grid grid-cols-1 xl:grid-cols-2 gap-3.5">
            {tunnels.map((t) => {
              const st = tunnelStates[t.id];
              const status = st?.status || 'stopped';
              const sshConn = connMap.get(t.sshConnectionId);
              const meta = TYPE_LABELS[t.tunnelType] || TYPE_LABELS.local;
              const isRunning = status === 'active' || status === 'connecting';

              return (
                <div
                  key={t.id}
                  className="rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 p-4 flex flex-col gap-3 shadow-sm"
                >
                  <div className="flex items-start justify-between gap-2">
                    <div className="min-w-0">
                      <div className="flex items-center gap-2">
                        <span
                          className={`w-2.5 h-2.5 rounded-full shrink-0 ${
                            status === 'active'
                              ? 'bg-emerald-400'
                              : status === 'connecting'
                              ? 'bg-amber-400 animate-pulse'
                              : status === 'error'
                              ? 'bg-red-500'
                              : 'bg-slate-600'
                          }`}
                        />
                        <span className="text-sm font-semibold text-slate-900 dark:text-slate-100 truncate">
                          {t.name}
                        </span>
                        <span
                          className={`text-[10px] font-semibold px-1.5 py-0.5 rounded border ${meta.cls}`}
                        >
                          {meta.badge}
                        </span>
                        {t.autoStart && (
                          <span className="text-[10px] px-1.5 py-0.5 rounded bg-blue-500/15 text-blue-400">
                            Автостарт
                          </span>
                        )}
                      </div>
                      {t.comment && (
                        <p className="text-xs text-slate-500 dark:text-slate-400 mt-1">
                          {t.comment}
                        </p>
                      )}
                    </div>

                    <div className="flex items-center gap-1 shrink-0">
                      {isRunning ? (
                        <button
                          onClick={() => void handleStop(t)}
                          className="flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-red-500/15 hover:bg-red-500/25 text-red-400 text-xs font-medium"
                        >
                          <Square className="w-3 h-3 fill-current" />
                          <span>Стоп</span>
                        </button>
                      ) : (
                        <button
                          onClick={() => void handleStart(t)}
                          className="flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-emerald-500/15 hover:bg-emerald-500/25 text-emerald-400 text-xs font-medium"
                        >
                          <Play className="w-3 h-3 fill-current" />
                          <span>Старт</span>
                        </button>
                      )}
                      <button
                        onClick={() => openTunnelModal(t)}
                        className="p-1.5 rounded-lg text-slate-400 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800"
                        title="Редактировать"
                      >
                        <Pencil className="w-3.5 h-3.5" />
                      </button>
                      <button
                        onClick={() => void handleDelete(t)}
                        className="p-1.5 rounded-lg text-slate-400 hover:text-red-400 hover:bg-red-500/15"
                        title="Удалить"
                      >
                        <Trash2 className="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>

                  {/* Route visualization */}
                  <div className="rounded-xl bg-slate-100 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 px-3 py-2 text-[11px] font-mono flex items-center justify-between gap-2 text-slate-700 dark:text-slate-300">
                    <div className="flex items-center flex-wrap gap-1.5 min-w-0">
                      {t.tunnelType === 'local' && (
                        <>
                          <span className="text-emerald-500 dark:text-emerald-400">
                            {t.localHost}:{t.localPort}
                          </span>
                          <ArrowRight className="w-3.5 h-3.5 text-slate-500" />
                          <span className="text-blue-500 dark:text-blue-400">
                            {sshConn ? sshConn.name : 'SSH не найден'}
                          </span>
                          <ArrowRight className="w-3.5 h-3.5 text-slate-500" />
                          <span>
                            {t.remoteHost}:{t.remotePort}
                          </span>
                        </>
                      )}
                      {t.tunnelType === 'remote' && (
                        <>
                          <span className="text-violet-500 dark:text-violet-400">
                            {t.remoteHost || '127.0.0.1'}:{t.remotePort}
                          </span>
                          <ArrowRight className="w-3.5 h-3.5 text-slate-500" />
                          <span className="text-blue-500 dark:text-blue-400">
                            {sshConn ? sshConn.name : 'SSH не найден'}
                          </span>
                          <ArrowRight className="w-3.5 h-3.5 text-slate-500" />
                          <span>
                            {t.localHost}:{t.localPort}
                          </span>
                        </>
                      )}
                      {t.tunnelType === 'dynamic' && (
                        <>
                          <span className="text-amber-500 dark:text-amber-400">
                            SOCKS5 {t.localHost}:{t.localPort}
                          </span>
                          <ArrowRight className="w-3.5 h-3.5 text-slate-500" />
                          <span className="text-blue-500 dark:text-blue-400">
                            {sshConn ? sshConn.name : 'SSH не найден'}
                          </span>
                          <ArrowRight className="w-3.5 h-3.5 text-slate-500" />
                          <span>Динамическая маршрутизация</span>
                        </>
                      )}
                    </div>
                    {t.tunnelType !== 'remote' && (
                      <button
                        onClick={async () => {
                          const addr = `${t.localHost}:${t.localPort}`;
                          await navigator.clipboard.writeText(addr);
                          pushToast(`Скопировано: ${addr}`, 'success');
                        }}
                        className="p-1 rounded text-slate-400 hover:text-blue-400 hover:bg-slate-200 dark:hover:bg-slate-800 shrink-0"
                        title="Скопировать локальный адрес"
                      >
                        <Copy className="w-3.5 h-3.5" />
                      </button>
                    )}
                  </div>

                  {st?.error && (
                    <div className="text-[11px] text-red-400 bg-red-500/10 border border-red-500/20 rounded-lg px-2.5 py-1.5">
                      {st.error}
                    </div>
                  )}

                  {status === 'active' && st && (
                    <div className="flex items-center gap-4 text-[11px] text-slate-400">
                      <span>Соединений: {st.activeConns}</span>
                      <span>↓ {formatBytes(st.bytesIn)}</span>
                      <span>↑ {formatBytes(st.bytesOut)}</span>
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
};
