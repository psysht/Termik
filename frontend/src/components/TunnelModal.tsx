import React, { useEffect, useState } from 'react';
import { X } from 'lucide-react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';
import type { TunnelType } from '../types/models';

export const TunnelModal: React.FC = () => {
  const {
    tunnelModalOpen,
    editingTunnel,
    connections,
    closeTunnelModal,
    refreshData,
    pushToast,
  } = useTermikStore();

  const sshConns = connections.filter((c) => c.protocol === 'ssh');

  const [name, setName] = useState('');
  const [sshConnectionId, setSshConnectionId] = useState('');
  const [tunnelType, setTunnelType] = useState<TunnelType>('local');
  const [localHost, setLocalHost] = useState('127.0.0.1');
  const [localPort, setLocalPort] = useState(5432);
  const [remoteHost, setRemoteHost] = useState('127.0.0.1');
  const [remotePort, setRemotePort] = useState(5432);
  const [autoStart, setAutoStart] = useState(false);
  const [comment, setComment] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    if (!tunnelModalOpen) return;
    setError('');
    if (editingTunnel) {
      setName(editingTunnel.name);
      setSshConnectionId(editingTunnel.sshConnectionId);
      setTunnelType(editingTunnel.tunnelType);
      setLocalHost(editingTunnel.localHost || '127.0.0.1');
      setLocalPort(editingTunnel.localPort);
      setRemoteHost(editingTunnel.remoteHost || '127.0.0.1');
      setRemotePort(editingTunnel.remotePort);
      setAutoStart(editingTunnel.autoStart);
      setComment(editingTunnel.comment || '');
    } else {
      setName('');
      setSshConnectionId(sshConns[0]?.id || '');
      setTunnelType('local');
      setLocalHost('127.0.0.1');
      setLocalPort(5432);
      setRemoteHost('127.0.0.1');
      setRemotePort(5432);
      setAutoStart(false);
      setComment('');
    }
  }, [tunnelModalOpen, editingTunnel]);

  if (!tunnelModalOpen) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!name.trim()) {
      setError('Укажите название туннеля');
      return;
    }
    if (!sshConnectionId) {
      setError('Сначала создайте хотя бы одно SSH-подключение');
      return;
    }

    try {
      await backend.saveTunnel({
        id: editingTunnel?.id || '',
        name: name.trim(),
        sshConnectionId,
        tunnelType,
        localHost: localHost.trim() || '127.0.0.1',
        localPort: Number(localPort) || 0,
        remoteHost: tunnelType === 'dynamic' ? '' : remoteHost.trim() || '127.0.0.1',
        remotePort: tunnelType === 'dynamic' ? 0 : Number(remotePort) || 0,
        autoStart,
        comment,
      });
      await refreshData();
      closeTunnelModal();
      pushToast(editingTunnel ? 'Туннель обновлён' : 'Туннель создан', 'success');
    } catch (err) {
      setError(String(err));
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
      <div className="w-full max-w-lg rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
        <div className="px-5 py-3.5 flex items-center justify-between border-b border-slate-200 dark:border-slate-800">
          <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
            {editingTunnel ? 'Редактирование SSH-туннеля' : 'Новый SSH-туннель'}
          </h2>
          <button
            onClick={closeTunnelModal}
            className="p-1 text-slate-400 hover:text-slate-200"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-5 space-y-4 text-xs">
          <div>
            <label className="block font-medium text-slate-500 mb-1.5">Тип туннеля</label>
            <div className="grid grid-cols-3 gap-2">
              {[
                { id: 'local' as TunnelType, label: 'Local (-L)', desc: 'Локальный → Удалённый' },
                { id: 'remote' as TunnelType, label: 'Remote (-R)', desc: 'Удалённый → Локальный' },
                { id: 'dynamic' as TunnelType, label: 'Dynamic (-D)', desc: 'SOCKS5-прокси' },
              ].map((opt) => (
                <button
                  key={opt.id}
                  type="button"
                  onClick={() => {
                    setTunnelType(opt.id);
                    if (opt.id === 'dynamic' && localPort === 5432) setLocalPort(1080);
                  }}
                  className={`p-2.5 rounded-xl border text-left transition-all ${
                    tunnelType === opt.id
                      ? 'bg-blue-600/20 border-blue-500 text-blue-400'
                      : 'bg-slate-50 dark:bg-surface-900 border-slate-200 dark:border-slate-800 text-slate-400'
                  }`}
                >
                  <div className="font-semibold">{opt.label}</div>
                  <div className="text-[10px] opacity-80 mt-0.5">{opt.desc}</div>
                </button>
              ))}
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block font-medium text-slate-500 mb-1">Название *</label>
              <input
                type="text"
                autoFocus
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Например: Prod Postgres"
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
              />
            </div>
            <div>
              <label className="block font-medium text-slate-500 mb-1">SSH-сервер *</label>
              <select
                value={sshConnectionId}
                onChange={(e) => setSshConnectionId(e.target.value)}
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
              >
                <option value="">Выберите SSH-хост...</option>
                {sshConns.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name} ({c.host})
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div className="space-y-1">
            <div className="grid grid-cols-12 gap-2.5">
              <div className="col-span-8">
                <label className="block font-medium text-slate-500 mb-1">Локальный адрес</label>
                <input
                  type="text"
                  value={localHost}
                  onChange={(e) => setLocalHost(e.target.value)}
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                />
              </div>
              <div className="col-span-4">
                <label className="block font-medium text-slate-500 mb-1">Локальный порт</label>
                <input
                  type="number"
                  value={localPort}
                  onChange={(e) => setLocalPort(Number(e.target.value))}
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                />
              </div>
            </div>
            {tunnelType !== 'remote' && (
              <p className="text-[11px] text-slate-500">
                При <code className="text-slate-400">127.0.0.1</code> порт автоматически слушается и на <code className="text-slate-400">localhost</code> (IPv4 + IPv6).
              </p>
            )}
          </div>

          {tunnelType !== 'dynamic' && (
            <div className="space-y-1">
              <div className="grid grid-cols-12 gap-2.5">
                <div className="col-span-8">
                  <label className="block font-medium text-slate-500 mb-1">Удалённый хост</label>
                  <input
                    type="text"
                    value={remoteHost}
                    onChange={(e) => setRemoteHost(e.target.value)}
                    className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                  />
                </div>
                <div className="col-span-4">
                  <label className="block font-medium text-slate-500 mb-1">Удалённый порт</label>
                  <input
                    type="number"
                    value={remotePort}
                    onChange={(e) => setRemotePort(Number(e.target.value))}
                    className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                  />
                </div>
              </div>
              <p className="text-[11px] text-slate-500">
                {tunnelType === 'local'
                  ? 'Адрес с точки зрения SSH-сервера. Если сервис работает на самом SSH-сервере — оставьте 127.0.0.1.'
                  : 'Интерфейс привязки на SSH-сервере (обычно 127.0.0.1 или 0.0.0.0).'}
              </p>
            </div>
          )}

          <label className="flex items-center gap-2 text-slate-600 dark:text-slate-300 cursor-pointer">
            <input
              type="checkbox"
              checked={autoStart}
              onChange={(e) => setAutoStart(e.target.checked)}
            />
            <span>Автоматически запускать туннель после разблокировки сейфа</span>
          </label>

          <div>
            <label className="block font-medium text-slate-500 mb-1">Комментарий</label>
            <input
              type="text"
              value={comment}
              onChange={(e) => setComment(e.target.value)}
              placeholder="Например: доступ к БД для DataGrip"
              className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
            />
          </div>

          {error && (
            <div className="rounded-xl bg-red-500/10 border border-red-500/30 px-3 py-2 text-red-400">
              {error}
            </div>
          )}

          <div className="pt-2 flex justify-end gap-2 border-t border-slate-200 dark:border-slate-800">
            <button
              type="button"
              onClick={closeTunnelModal}
              className="px-4 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-medium"
            >
              Отмена
            </button>
            <button
              type="submit"
              className="px-5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
            >
              Сохранить
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
