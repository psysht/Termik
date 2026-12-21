import React, { useState } from 'react';
import { ArchiveRestore, Eye, EyeOff, Lock, ShieldCheck } from 'lucide-react';
import { backend } from '../api/backend';
import { ru } from '../i18n/ru';
import { useTermikStore } from '../store/useTermikStore';
import type { BackupFileResult } from '../types/models';

export const VaultGate: React.FC = () => {
  const { vaultStatus, setVaultStatus, refreshData, appInfo } = useTermikStore();
  const isSetup = !vaultStatus.initialized;

  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [lockTimeout, setLockTimeout] = useState(15);
  const [showPass, setShowPass] = useState(false);
  const [error, setError] = useState('');
  const [infoMsg, setInfoMsg] = useState('');
  const [loading, setLoading] = useState(false);
  const [pendingRestore, setPendingRestore] = useState<BackupFileResult | null>(null);

  const handlePickBackup = async () => {
    setError('');
    setInfoMsg('');
    try {
      const res = await backend.inspectBackupDialog();
      if (res) {
        setPendingRestore(res);
      }
    } catch (err) {
      setError(String(err));
    }
  };

  const handleConfirmRestore = async () => {
    if (!pendingRestore) return;
    setLoading(true);
    setError('');
    try {
      await backend.restoreFullBackup(pendingRestore.filePath);
      const nextStatus = await backend.getVaultStatus();
      setVaultStatus(nextStatus);
      setPendingRestore(null);
      setPassword('');
      setConfirm('');
      setInfoMsg('Бэкап успешно восстановлен! Введите мастер-пароль из восстановленной базы.');
    } catch (err) {
      setError(String(err));
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    if (password.length < 4) {
      setError(ru.vault.passwordShort);
      return;
    }
    if (isSetup && password !== confirm) {
      setError(ru.vault.passwordMismatch);
      return;
    }

    setLoading(true);
    try {
      if (isSetup) {
        await backend.setupVault(password, lockTimeout);
      } else {
        await backend.unlockVault(password);
      }
      const nextStatus = await backend.getVaultStatus();
      setVaultStatus(nextStatus);
      await refreshData();
      void backend.autoStartTunnels();
      const vw = await backend.getVaultwardenStatus();
      if (vw.configured && !vw.connected) {
        void backend.syncVaultwarden().catch(() => {});
      }
    } catch (err) {
      setError(String(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="h-full w-full flex items-center justify-center bg-slate-100 dark:bg-surface-950 p-6 select-none">
      <div className="w-full max-w-md rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 shadow-2xl p-7">
        <div className="flex flex-col items-center text-center mb-6">
          <img
            src="/icon.png"
            alt="Termik"
            className="w-16 h-16 rounded-2xl shadow-lg mb-4 select-none"
            draggable={false}
          />
          <div className="flex items-center gap-2 text-xs font-medium uppercase tracking-wider text-blue-500 mb-1">
            {isSetup ? <ShieldCheck className="w-3.5 h-3.5" /> : <Lock className="w-3.5 h-3.5" />}
            <span>{ru.appName}</span>
          </div>
          <h1 className="text-xl font-semibold text-slate-900 dark:text-slate-100">
            {isSetup ? ru.vault.setupTitle : ru.vault.unlockTitle}
          </h1>
          <p className="text-sm text-slate-500 dark:text-slate-400 mt-1.5">
            {isSetup ? ru.vault.setupSubtitle : ru.vault.unlockSubtitle}
          </p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-xs font-medium text-slate-600 dark:text-slate-400 mb-1.5">
              {ru.vault.masterPassword}
            </label>
            <div className="relative">
              <input
                type={showPass ? 'text' : 'password'}
                autoFocus
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Введите мастер-пароль"
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3.5 py-2.5 pr-10 text-sm text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-blue-500/50 focus:border-blue-500"
              />
              <button
                type="button"
                tabIndex={-1}
                onClick={() => setShowPass((v) => !v)}
                className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-200 p-1"
              >
                {showPass ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
              </button>
            </div>
          </div>

          {isSetup && (
            <>
              <div>
                <label className="block text-xs font-medium text-slate-600 dark:text-slate-400 mb-1.5">
                  {ru.vault.confirmPassword}
                </label>
                <input
                  type={showPass ? 'text' : 'password'}
                  value={confirm}
                  onChange={(e) => setConfirm(e.target.value)}
                  placeholder="Повторите мастер-пароль"
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3.5 py-2.5 text-sm text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-blue-500/50 focus:border-blue-500"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-slate-600 dark:text-slate-400 mb-1.5">
                  {ru.vault.autoLock}
                </label>
                <select
                  value={lockTimeout}
                  onChange={(e) => setLockTimeout(Number(e.target.value))}
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3.5 py-2.5 text-sm text-slate-900 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-blue-500/50"
                >
                  <option value={5}>Через 5 минут</option>
                  <option value={15}>Через 15 минут</option>
                  <option value={30}>Через 30 минут</option>
                  <option value={60}>Через 1 час</option>
                  <option value={0}>Не блокировать автоматически</option>
                </select>
              </div>
            </>
          )}

          {infoMsg && (
            <div className="rounded-xl bg-emerald-500/10 border border-emerald-500/30 px-3.5 py-2.5 text-xs text-emerald-400">
              {infoMsg}
            </div>
          )}

          {error && (
            <div className="rounded-xl bg-red-500/10 border border-red-500/30 px-3.5 py-2.5 text-xs text-red-400">
              {error}
            </div>
          )}

          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white font-medium text-sm py-2.5 transition-colors shadow-lg shadow-blue-600/20"
          >
            {loading ? 'Проверка...' : isSetup ? ru.vault.createVault : ru.vault.unlock}
          </button>
        </form>

        {/* Restore from .tmkbackup right on first launch or unlock screen */}
        <div className="mt-4 pt-4 border-t border-slate-200 dark:border-slate-800">
          {!pendingRestore ? (
            <button
              type="button"
              onClick={() => void handlePickBackup()}
              className="w-full flex items-center justify-center gap-2 rounded-xl py-2 px-3 text-xs font-medium text-slate-600 dark:text-slate-300 hover:bg-slate-200/70 dark:hover:bg-slate-800 transition-colors"
            >
              <ArchiveRestore className="w-4 h-4 text-blue-400" />
              <span>Восстановить из бэкапа (.tmkbackup)</span>
            </button>
          ) : (
            <div className="rounded-xl bg-slate-100 dark:bg-surface-900 border border-blue-500/30 p-3 text-xs space-y-2">
              <div className="font-semibold text-slate-800 dark:text-slate-100">
                Бэкап проверен (SHA-256 OK)
              </div>
              <div className="text-[11px] text-slate-500 dark:text-slate-400 space-y-0.5">
                <div>Дата: {new Date(pendingRestore.manifest.createdAt).toLocaleString('ru-RU')}</div>
                <div>
                  Подключений: <b>{pendingRestore.manifest.connectionsCount}</b> • Папок:{' '}
                  <b>{pendingRestore.manifest.foldersCount}</b> • Туннелей:{' '}
                  <b>{pendingRestore.manifest.tunnelsCount}</b>
                </div>
                <div>
                  Профилей: <b>{pendingRestore.manifest.profilesCount}</b> • Сниппетов:{' '}
                  <b>{pendingRestore.manifest.snippetsCount}</b>
                  {pendingRestore.manifest.embeddedKeysCount > 0 && (
                    <>
                      {' '}
                      • Вшитых SSH-ключей: <b>{pendingRestore.manifest.embeddedKeysCount}</b>
                    </>
                  )}
                </div>
              </div>
              <div className="flex justify-end gap-2 pt-1">
                <button
                  type="button"
                  onClick={() => setPendingRestore(null)}
                  className="px-3 py-1.5 rounded-lg bg-slate-200 dark:bg-slate-800 text-slate-600 dark:text-slate-300"
                >
                  Отмена
                </button>
                <button
                  type="button"
                  disabled={loading}
                  onClick={() => void handleConfirmRestore()}
                  className="px-3.5 py-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-white font-medium"
                >
                  Восстановить базу
                </button>
              </div>
            </div>
          )}
        </div>

        {appInfo && (
          <div className="mt-4 pt-3 border-t border-slate-200 dark:border-slate-800 text-[11px] text-slate-500 flex items-center justify-between gap-2">
            <span className="truncate" title={appInfo.dbPath}>
              База: {appInfo.isPortable ? './data/termik.db' : appInfo.dbPath}
            </span>
            <span className="shrink-0">v{appInfo.version}</span>
          </div>
        )}
      </div>
    </div>
  );
};
