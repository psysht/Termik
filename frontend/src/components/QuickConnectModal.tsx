import React, { useState } from 'react';
import { X, Zap } from 'lucide-react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';

export const QuickConnectModal: React.FC = () => {
  const { quickConnectOpen, setQuickConnectOpen, openQuickSSH, refreshData, pushToast } =
    useTermikStore();

  const [host, setHost] = useState('');
  const [port, setPort] = useState(22);
  const [username, setUsername] = useState('root');
  const [password, setPassword] = useState('');
  const [saveAlso, setSaveAlso] = useState(false);
  const [comment, setComment] = useState('');

  if (!quickConnectOpen) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!host.trim() || !username.trim()) return;

    if (saveAlso) {
      try {
        await backend.saveConnection({
          connection: {
            id: '',
            folderId: '',
            name: `${username.trim()}@${host.trim()}`,
            protocol: 'ssh',
            host: host.trim(),
            port: Number(port) || 22,
            configJson: '{}',
            credentialMode: 'local',
            credentialProfileId: '',
            username: username.trim(),
            authType: 'password',
            hasSecret: true,
            vaultwardenItemId: '',
            jumpConnectionId: '',
            comment,
            tags: [],
            color: '',
            isFavorite: false,
            sortOrder: 0,
          },
          secret: { password },
          updateSecret: true,
        });
        await refreshData();
        pushToast('Подключение сохранено в список', 'success');
      } catch (err) {
        pushToast(`Не удалось сохранить: ${err}`, 'error');
      }
    }

    setQuickConnectOpen(false);
    void openQuickSSH({
      host: host.trim(),
      port: Number(port) || 22,
      username: username.trim(),
      authType: 'password',
      password,
      cols: 110,
      rows: 32,
    });
    setPassword('');
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
      <div className="w-full max-w-md rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
        <div className="px-5 py-3.5 flex items-center justify-between border-b border-slate-200 dark:border-slate-800">
          <div className="flex items-center gap-2 text-sm font-semibold text-slate-900 dark:text-slate-100">
            <Zap className="w-4 h-4 text-amber-400" />
            <span>Быстрое SSH-подключение</span>
          </div>
          <button
            onClick={() => setQuickConnectOpen(false)}
            className="p-1 rounded-lg text-slate-400 hover:text-slate-200"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-5 space-y-3.5 text-xs">
          <div className="grid grid-cols-12 gap-2.5">
            <div className="col-span-9">
              <label className="block font-medium text-slate-500 mb-1">Хост / IP</label>
              <input
                type="text"
                autoFocus
                value={host}
                onChange={(e) => setHost(e.target.value)}
                placeholder="192.168.1.10"
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
              />
            </div>
            <div className="col-span-3">
              <label className="block font-medium text-slate-500 mb-1">Порт</label>
              <input
                type="number"
                value={port}
                onChange={(e) => setPort(Number(e.target.value))}
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-2.5">
            <div>
              <label className="block font-medium text-slate-500 mb-1">Пользователь</label>
              <input
                type="text"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
              />
            </div>
            <div>
              <label className="block font-medium text-slate-500 mb-1">Пароль</label>
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
              />
            </div>
          </div>

          <label className="flex items-center gap-2 text-slate-600 dark:text-slate-300 cursor-pointer pt-1">
            <input
              type="checkbox"
              checked={saveAlso}
              onChange={(e) => setSaveAlso(e.target.checked)}
              className="rounded border-slate-600 text-blue-600"
            />
            <span>Сохранить подключение в списке</span>
          </label>

          {saveAlso && (
            <textarea
              rows={2}
              value={comment}
              onChange={(e) => setComment(e.target.value)}
              placeholder="Комментарий (необязательно)"
              className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
            />
          )}

          <div className="pt-2 flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setQuickConnectOpen(false)}
              className="px-4 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-medium"
            >
              Отмена
            </button>
            <button
              type="submit"
              className="px-5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
            >
              Подключиться
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
