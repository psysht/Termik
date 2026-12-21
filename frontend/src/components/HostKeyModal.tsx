import React from 'react';
import { ShieldAlert } from 'lucide-react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';

export const HostKeyModal: React.FC = () => {
  const { hostKeyPrompt, setHostKeyPrompt } = useTermikStore();

  if (!hostKeyPrompt) return null;

  const respond = async (trust: boolean) => {
    const reqId = hostKeyPrompt.requestId;
    setHostKeyPrompt(null);
    await backend.respondHostKey(reqId, trust);
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4">
      <div className="w-full max-w-lg rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-700 shadow-2xl p-6 space-y-4">
        <div className="flex items-start gap-3">
          <div className="w-10 h-10 rounded-xl bg-amber-500/15 border border-amber-500/30 flex items-center justify-center text-amber-400 shrink-0">
            <ShieldAlert className="w-5 h-5" />
          </div>
          <div>
            <h3 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
              Подтверждение ключа SSH-хоста
            </h3>
            <p className="text-xs text-slate-500 dark:text-slate-400 mt-1">
              Вы подключаетесь к серверу впервые. Проверьте отпечаток публичного ключа:
            </p>
          </div>
        </div>

        <div className="rounded-xl bg-slate-100 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-3.5 text-xs font-mono space-y-1.5">
          <div>
            <span className="text-slate-500">Хост: </span>
            <span className="text-slate-900 dark:text-slate-100 font-semibold">
              {hostKeyPrompt.hostPort}
            </span>
          </div>
          <div>
            <span className="text-slate-500">Тип ключа: </span>
            <span className="text-slate-700 dark:text-slate-300">{hostKeyPrompt.keyType}</span>
          </div>
          <div className="break-all">
            <span className="text-slate-500">SHA256: </span>
            <span className="text-blue-400">{hostKeyPrompt.fingerprint}</span>
          </div>
        </div>

        <div className="flex justify-end gap-2 pt-1 text-xs">
          <button
            onClick={() => void respond(false)}
            className="px-4 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 font-medium"
          >
            Отмена
          </button>
          <button
            onClick={() => void respond(true)}
            className="px-5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
          >
            Доверять и сохранить
          </button>
        </div>
      </div>
    </div>
  );
};
