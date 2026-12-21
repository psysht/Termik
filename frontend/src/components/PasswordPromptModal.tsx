import React, { useState } from 'react';
import { KeyRound, X } from 'lucide-react';
import { useTermikStore } from '../store/useTermikStore';

export const PasswordPromptModal: React.FC = () => {
  const { passwordPromptConnection, setPasswordPromptConnection, openSavedConnection } =
    useTermikStore();
  const [password, setPassword] = useState('');

  if (!passwordPromptConnection) return null;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const conn = passwordPromptConnection;
    const pass = password;
    setPassword('');
    setPasswordPromptConnection(null);
    void openSavedConnection(conn, pass);
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
      <div className="w-full max-w-sm rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
        <div className="px-5 py-3.5 flex items-center justify-between border-b border-slate-200 dark:border-slate-800">
          <div className="flex items-center gap-2 text-sm font-semibold text-slate-900 dark:text-slate-100">
            <KeyRound className="w-4 h-4 text-blue-400" />
            <span>Введите пароль</span>
          </div>
          <button
            onClick={() => setPasswordPromptConnection(null)}
            className="p-1 text-slate-400 hover:text-slate-200"
          >
            <X className="w-4 h-4" />
          </button>
        </div>
        <form onSubmit={handleSubmit} className="p-5 space-y-4 text-xs">
          <div className="text-slate-500 dark:text-slate-400">
            Подключение:{' '}
            <span className="font-semibold text-slate-800 dark:text-slate-200">
              {passwordPromptConnection.name}
            </span>{' '}
            ({passwordPromptConnection.username}@{passwordPromptConnection.host})
          </div>
          <input
            type="password"
            autoFocus
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="Пароль для текущей сессии"
            className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
          />
          <div className="flex justify-end gap-2">
            <button
              type="button"
              onClick={() => setPasswordPromptConnection(null)}
              className="px-4 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 text-slate-700 dark:text-slate-200"
            >
              Отмена
            </button>
            <button
              type="submit"
              className="px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
            >
              Подключиться
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
