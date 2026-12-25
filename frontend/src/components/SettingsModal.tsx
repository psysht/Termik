import React, { useEffect, useState } from 'react';
import {
  Archive,
  ArchiveRestore,
  CheckCircle2,
  Cloud,
  Database,
  Download,
  FileUp,
  FolderOpen,
  Info,
  KeyRound,
  Palette,
  Plus,
  RefreshCw,
  Server,
  Trash2,
  Unplug,
  Users,
  X,
} from 'lucide-react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';
import { UpdatesPanel } from './UpdatesPanel';
import { VaultItemPicker } from './VaultItemPicker';
import { RDPCertificateSettings } from './RDPCertificateSettings';
import licenseText from '../../../LICENSE.txt?raw';
import type { AppSettings, AuthType, BackupFileResult, CredentialProfile } from '../types/models';

type TabKey = 'general' | 'security' | 'profiles' | 'knownHosts' | 'bitwarden' | 'importExport' | 'updates' | 'about' | 'rdp';

export const SettingsModal: React.FC = () => {
  const {
    settingsOpen,
    settingsTab,
    setSettingsOpen,
    settings,
    updateSettings,
    appInfo,
    knownHosts,
    connections,
    profiles,
    bwStatus,
    bwItems,
    refreshKnownHosts,
    refreshData,
    refreshBitwarden,
    pushToast,
  } = useTermikStore();

  const [tab, setTab] = useState<TabKey>('general');
  const [draft, setDraft] = useState<AppSettings>(settings);

  // Master password change
  const [oldPass, setOldPass] = useState('');
  const [newPass, setNewPass] = useState('');
  const [confirmPass, setConfirmPass] = useState('');
  const [passMsg, setPassMsg] = useState('');

  // Profile editor state
  const [editingProfId, setEditingProfId] = useState<string | null>(null);
  const [profName, setProfName] = useState('');
  const [profSource, setProfSource] = useState<'local' | 'bitwarden'>('local');
  const [profUser, setProfUser] = useState('');
  const [profAuthType, setProfAuthType] = useState<AuthType>('password');
  const [profPass, setProfPass] = useState('');
  const [profKeyPath, setProfKeyPath] = useState('');
  const [profKeyText, setProfKeyText] = useState('');
  const [profPassphrase, setProfPassphrase] = useState('');
  const [profBwItemId, setProfBwItemId] = useState('');
  const [profComment, setProfComment] = useState('');
  const [profDirtySecret, setProfDirtySecret] = useState(true);

  // Bitwarden config form
  const [bwUrl, setBwUrl] = useState('');
  const [bwMode, setBwMode] = useState<'api_key' | 'password'>('api_key');
  const [bwEmail, setBwEmail] = useState('');
  const [bwClientId, setBwClientId] = useState('');
  const [bwClientSecret, setBwClientSecret] = useState('');
  const [bwMasterPass, setBwMasterPass] = useState('');
  const [bwTotp, setBwTotp] = useState('');
  const [bwSkipTls, setBwSkipTls] = useState(false);
  const [bwLoading, setBwLoading] = useState(false);
  const [bwError, setBwError] = useState('');

  // Full 1-file Backup / Restore
  const [embedDiskKeys, setEmbedDiskKeys] = useState(true);
  const [backupBusy, setBackupBusy] = useState(false);
  const [pendingRestore, setPendingRestore] = useState<BackupFileResult | null>(null);
  const [selectedExportIds, setSelectedExportIds] = useState<string[]>([]);

  useEffect(() => {
    if (settingsOpen) {
      setTab(settingsTab);
      setDraft(settings);
      setOldPass('');
      setNewPass('');
      setConfirmPass('');
      setPassMsg('');
      setBwUrl(bwStatus.serverUrl || '');
      setBwMode(bwStatus.mode === 'password' ? 'password' : 'api_key');
      setBwEmail(bwStatus.email || '');
      setBwSkipTls(Boolean(bwStatus.skipTlsVerify));
      setBwClientId('');
      setBwClientSecret('');
      setBwMasterPass('');
      setBwTotp('');
      setBwError('');
      void refreshKnownHosts();
    }
  }, [settingsOpen, settingsTab, settings, bwStatus, refreshKnownHosts]);

  if (!settingsOpen) return null;

  const handleSaveSettings = async () => {
    try {
      await updateSettings(draft);
      pushToast('Настройки сохранены', 'success');
    } catch (err) {
      pushToast(String(err), 'error');
    }
  };

  const handleChangePassword = async (e: React.FormEvent) => {
    e.preventDefault();
    setPassMsg('');
    if (newPass.length < 4) {
      setPassMsg('Новый пароль должен содержать минимум 4 символа');
      return;
    }
    if (newPass !== confirmPass) {
      setPassMsg('Новые пароли не совпадают');
      return;
    }
    try {
      await backend.changeMasterPassword(oldPass, newPass);
      setOldPass('');
      setNewPass('');
      setConfirmPass('');
      pushToast('Мастер-пароль успешно изменён', 'success');
    } catch (err) {
      setPassMsg(String(err));
    }
  };

  const handleDeleteKnownHost = async (hostPort: string) => {
    await backend.deleteKnownHost(hostPort);
    await refreshKnownHosts();
    pushToast(`Ключ хоста ${hostPort} удалён`, 'info');
  };

  // --- Profiles ---
  const resetProfileForm = () => {
    setEditingProfId(null);
    setProfName('');
    setProfSource('local');
    setProfUser('');
    setProfAuthType('password');
    setProfPass('');
    setProfKeyPath('');
    setProfKeyText('');
    setProfPassphrase('');
    setProfBwItemId('');
    setProfComment('');
    setProfDirtySecret(true);
  };

  const startEditProfile = (p: CredentialProfile) => {
    setEditingProfId(p.id);
    setProfName(p.name);
    setProfSource(p.sourceType);
    setProfUser(p.username);
    setProfAuthType(p.authType);
    setProfPass('');
    setProfKeyPath('');
    setProfKeyText('');
    setProfPassphrase('');
    setProfBwItemId(p.bitwardenItemId || '');
    setProfComment(p.comment || '');
    setProfDirtySecret(false);
  };

  const handleSaveProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!profName.trim()) {
      pushToast('Укажите название профиля', 'error');
      return;
    }
    try {
      await backend.saveCredentialProfile({
        profile: {
          id: editingProfId || '',
          name: profName.trim(),
          sourceType: profSource,
          username: profUser.trim(),
          authType: profAuthType,
          hasSecret: false,
          bitwardenItemId: profSource === 'bitwarden' ? profBwItemId : '',
          comment: profComment.trim(),
        },
        secret: {
          password: profPass,
          privateKey: profKeyText,
          privateKeyPath: profKeyPath,
          passphrase: profPassphrase,
        },
        updateSecret: !editingProfId || profDirtySecret,
      });
      await refreshData();
      resetProfileForm();
      pushToast('Профиль учётных данных сохранён', 'success');
    } catch (err) {
      pushToast(String(err), 'error');
    }
  };

  const handleDeleteProfile = async (p: CredentialProfile) => {
    if (!window.confirm(`Удалить профиль «${p.name}»?`)) return;
    await backend.deleteCredentialProfile(p.id);
    await refreshData();
    if (editingProfId === p.id) resetProfileForm();
    pushToast(`Профиль «${p.name}» удалён`, 'info');
  };

  // --- Bitwarden ---
  const handleConnectBW = async (e: React.FormEvent) => {
    e.preventDefault();
    setBwError('');
    setBwLoading(true);
    try {
      const st = await backend.connectBitwarden({
        serverUrl: bwUrl.trim(),
        mode: bwMode,
        email: bwEmail.trim(),
        clientId: bwClientId.trim(),
        clientSecret: bwClientSecret.trim(),
        masterPassword: bwMasterPass,
        twoFactorCode: bwTotp.trim(),
        skipTlsVerify: bwSkipTls,
      });
      await refreshBitwarden();
      setBwMasterPass('');
      setBwClientSecret('');
      setBwTotp('');
      pushToast(`Vaultwarden / Bitwarden синхронизирован: загружено записей — ${st.itemCount}`, 'success');
    } catch (err) {
      setBwError(String(err));
    } finally {
      setBwLoading(false);
    }
  };

  const handleSyncBW = async () => {
    setBwError('');
    setBwLoading(true);
    try {
      const st = await backend.syncBitwarden();
      await refreshBitwarden();
      pushToast(`Сейф Vaultwarden / Bitwarden обновлён (${st.itemCount} записей)`, 'success');
    } catch (err) {
      setBwError(String(err));
    } finally {
      setBwLoading(false);
    }
  };

  const handleDisconnectBW = async () => {
    if (!window.confirm('Отключить Vaultwarden / Bitwarden и удалить сохранённые настройки подключения?')) return;
    await backend.disconnectBitwarden();
    await refreshBitwarden();
    setBwUrl('');
    setBwEmail('');
    setBwClientId('');
    setBwClientSecret('');
    setBwMasterPass('');
    pushToast('Vaultwarden / Bitwarden отключён', 'info');
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
      <div className="w-full max-w-3xl h-[600px] flex flex-col rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
        <div className="px-5 py-3.5 flex items-center justify-between border-b border-slate-200 dark:border-slate-800">
          <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">Настройки Termik</h2>
          <button
            onClick={() => setSettingsOpen(false)}
            className="p-1 rounded-lg text-slate-400 hover:text-slate-200"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="flex-1 flex min-h-0">
          {/* Left nav */}
          <nav className="w-52 shrink-0 p-2.5 border-r border-slate-200 dark:border-slate-800 space-y-1 text-xs">
            {[
              { id: 'general' as TabKey, label: 'Интерфейс и терминал', icon: Palette },
              { id: 'security' as TabKey, label: 'Безопасность и база', icon: KeyRound },
              { id: 'rdp' as TabKey, label: 'RDP и сертификат', icon: Server },
              { id: 'profiles' as TabKey, label: 'Учётные профили', icon: Users },
              { id: 'bitwarden' as TabKey, label: 'Vaultwarden / Bitwarden', icon: Cloud },
              { id: 'knownHosts' as TabKey, label: 'Известные хосты', icon: Server },
              { id: 'importExport' as TabKey, label: 'Бэкап и импорт', icon: Archive },
              { id: 'updates' as TabKey, label: 'Обновления', icon: RefreshCw },
              { id: 'about' as TabKey, label: 'О программе', icon: Info },
            ].map((item) => {
              const Icon = item.icon;
              return (
                <button
                  key={item.id}
                  onClick={() => { setTab(item.id); setSettingsOpen(true, item.id); }}
                  className={`w-full flex items-center justify-between gap-2 px-3 py-2 rounded-xl text-left transition-colors ${
                    tab === item.id
                      ? 'bg-blue-600/20 text-blue-400 font-medium'
                      : 'text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-slate-200'
                  }`}
                >
                  <span className="flex items-center gap-2 min-w-0">
                    <Icon className="w-4 h-4 shrink-0" />
                    <span className="truncate">{item.label}</span>
                  </span>
                  {item.id === 'bitwarden' && bwStatus.connected && (
                    <span className="w-2 h-2 rounded-full bg-emerald-400 shrink-0" />
                  )}
                </button>
              );
            })}
          </nav>

          {/* Content */}
          <div className="flex-1 overflow-y-auto p-5 text-xs space-y-4">
            {tab === 'updates' && <UpdatesPanel />}
            {tab === 'rdp' && <RDPCertificateSettings />}
            {tab === 'about' && (
              <section className="space-y-4 text-slate-700 dark:text-slate-200">
                <div>
                  <h3 className="text-base font-semibold">Termik</h3>
                  <p className="mt-1 text-slate-500">Версия: {appInfo ? `v${appInfo.version}` : 'неизвестна'}</p>
                  <p className="mt-1">Автор и правообладатель: Киселев Никита Евгеньевич</p>
                </div>
                <div>
                  <h4 className="font-semibold mb-2">Условия использования</h4>
                  <div className="whitespace-pre-wrap rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-surface-900/80 p-3 leading-relaxed">{licenseText}</div>
                </div>
              </section>
            )}
            {tab === 'general' && (
              <>
                <div className="grid grid-cols-2 gap-3">
                  <div>
                    <label className="block font-medium text-slate-500 mb-1">Оформление (День / Ночь)</label>
                    <select
                      value={draft.theme}
                      onChange={(e) =>
                        setDraft({ ...draft, theme: e.target.value as AppSettings['theme'] })
                      }
                      className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                    >
                      <option value="system">Как в системе (Авто)</option>
                      <option value="light">Светлое (День)</option>
                      <option value="dark">Тёмное (Ночь)</option>
                    </select>
                  </div>

                  <div>
                    <label className="block font-medium text-slate-500 mb-1">Цветовая схема терминала</label>
                    <select
                      value={draft.terminalTheme}
                      onChange={(e) =>
                        setDraft({
                          ...draft,
                          terminalTheme: e.target.value as AppSettings['terminalTheme'],
                        })
                      }
                      className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                    >
                      <option value="auto">Авто (под тему интерфейса)</option>
                      <option value="oneDark">One Dark</option>
                      <option value="dracula">Dracula</option>
                      <option value="nord">Nord</option>
                      <option value="light">Светлая</option>
                    </select>
                  </div>
                </div>

                <div className="grid grid-cols-3 gap-3">
                  <div className="col-span-2">
                    <label className="block font-medium text-slate-500 mb-1">Шрифт терминала</label>
                    <input
                      type="text"
                      value={draft.terminalFontFamily}
                      onChange={(e) => setDraft({ ...draft, terminalFontFamily: e.target.value })}
                      className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                    />
                  </div>
                  <div>
                    <label className="block font-medium text-slate-500 mb-1">Размер (px)</label>
                    <input
                      type="number"
                      min={10}
                      max={28}
                      value={draft.terminalFontSize}
                      onChange={(e) => setDraft({ ...draft, terminalFontSize: Number(e.target.value) })}
                      className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                    />
                  </div>
                </div>

                <div>
                  <label className="block font-medium text-slate-500 mb-1">SSH Keep-Alive (сек)</label>
                  <input
                    type="number"
                    min={5}
                    max={300}
                    value={draft.keepAliveSec}
                    onChange={(e) => setDraft({ ...draft, keepAliveSec: Number(e.target.value) })}
                    className="w-36 rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                  />
                </div>

                <div className="space-y-2 pt-1">
                  <label className="flex items-center gap-2 text-slate-700 dark:text-slate-300 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={draft.copyOnSelect}
                      onChange={(e) => setDraft({ ...draft, copyOnSelect: e.target.checked })}
                    />
                    <span>Копировать текст при выделении мышью (как в PuTTY / MobaXterm)</span>
                  </label>
                  <label className="flex items-center gap-2 text-slate-700 dark:text-slate-300 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={draft.rightClickPaste}
                      onChange={(e) => setDraft({ ...draft, rightClickPaste: e.target.checked })}
                    />
                    <span>Вставлять из буфера обмена по правому клику</span>
                  </label>
                  <label className="flex items-center gap-2 text-slate-700 dark:text-slate-300 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={draft.minimizeToTray}
                      onChange={(e) => setDraft({ ...draft, minimizeToTray: e.target.checked })}
                    />
                    <span>Сворачивать в системный трей при закрытии окна (туннели продолжают работать в фоне)</span>
                  </label>
                </div>

                <div className="pt-2">
                  <button
                    onClick={() => void handleSaveSettings()}
                    className="px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
                  >
                    Применить настройки
                  </button>
                </div>
              </>
            )}

            {tab === 'security' && (
              <>
                <div className="rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-3.5 space-y-1.5">
                  <div className="font-semibold text-slate-800 dark:text-slate-100 flex items-center gap-1.5">
                    <Database className="w-3.5 h-3.5 text-blue-400" />
                    <span>Расположение базы данных</span>
                  </div>
                  <div className="font-mono text-[11px] text-slate-400 break-all">
                    {appInfo?.dbPath}
                  </div>
                  <div className="text-[11px] text-emerald-400">
                    {appInfo?.isPortable
                      ? 'Режим Portable: данные хранятся в папке ./data рядом с программой.'
                      : 'Установленный режим: пользовательские данные и логи хранятся в AppData.'}
                  </div>
                </div>

                <div>
                  <label className="block font-medium text-slate-500 mb-1">
                    Автоблокировка сейфа при простое
                  </label>
                  <div className="flex items-center gap-2">
                    <select
                      value={draft.lockTimeoutMin}
                      onChange={(e) => setDraft({ ...draft, lockTimeoutMin: Number(e.target.value) })}
                      className="rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                    >
                      <option value={5}>5 минут</option>
                      <option value={15}>15 минут</option>
                      <option value={30}>30 минут</option>
                      <option value={60}>1 час</option>
                      <option value={0}>Отключена</option>
                    </select>
                    <button
                      onClick={() => void handleSaveSettings()}
                      className="px-3.5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
                    >
                      Сохранить
                    </button>
                  </div>
                </div>

                <form
                  onSubmit={handleChangePassword}
                  className="pt-3 border-t border-slate-200 dark:border-slate-800 space-y-2.5"
                >
                  <div className="font-semibold text-slate-800 dark:text-slate-100">
                    Смена мастер-пароля
                  </div>
                  <input
                    type="password"
                    value={oldPass}
                    onChange={(e) => setOldPass(e.target.value)}
                    placeholder="Текущий мастер-пароль"
                    className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                  />
                  <div className="grid grid-cols-2 gap-2">
                    <input
                      type="password"
                      value={newPass}
                      onChange={(e) => setNewPass(e.target.value)}
                      placeholder="Новый мастер-пароль"
                      className="rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                    />
                    <input
                      type="password"
                      value={confirmPass}
                      onChange={(e) => setConfirmPass(e.target.value)}
                      placeholder="Повторите новый"
                      className="rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                    />
                  </div>
                  {passMsg && <div className="text-red-400">{passMsg}</div>}
                  <button
                    type="submit"
                    className="px-4 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-100 font-medium"
                  >
                    Изменить мастер-пароль
                  </button>
                </form>
              </>
            )}

            {tab === 'profiles' && (
              <div className="space-y-4">
                <p className="text-slate-500">
                  Общие профили позволяют задать логин/пароль или SSH-ключ один раз и переиспользовать их в десятках подключений.
                </p>

                <form
                  onSubmit={handleSaveProfile}
                  className="rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-3.5 space-y-3"
                >
                  <div className="flex items-center justify-between">
                    <span className="font-semibold text-slate-800 dark:text-slate-100">
                      {editingProfId ? 'Редактирование профиля' : 'Новый профиль учётных данных'}
                    </span>
                    {editingProfId && (
                      <button
                        type="button"
                        onClick={resetProfileForm}
                        className="text-slate-400 hover:text-slate-200"
                      >
                        Сбросить
                      </button>
                    )}
                  </div>

                  <div className="grid grid-cols-2 gap-2.5">
                    <input
                      type="text"
                      value={profName}
                      onChange={(e) => setProfName(e.target.value)}
                      placeholder="Название профиля (напр. Админ Linux)"
                      className="rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-1.5 text-slate-900 dark:text-slate-100"
                    />
                    <select
                      value={profSource}
                      onChange={(e) => setProfSource(e.target.value as 'local' | 'bitwarden')}
                      className="rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100"
                    >
                      <option value="local">Локальный сейф</option>
                      <option value="bitwarden">Запись из Vaultwarden / Bitwarden</option>
                    </select>
                  </div>

                  {profSource === 'local' ? (
                    <>
                      <div className="grid grid-cols-2 gap-2.5">
                        <input
                          type="text"
                          value={profUser}
                          onChange={(e) => setProfUser(e.target.value)}
                          placeholder="Пользователь (напр. root)"
                          className="rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                        />
                        <select
                          value={profAuthType}
                          onChange={(e) => {
                            setProfAuthType(e.target.value as AuthType);
                            setProfDirtySecret(true);
                          }}
                          className="rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100"
                        >
                          <option value="password">Пароль</option>
                          <option value="key_file">Файл SSH-ключа</option>
                          <option value="key">Приватный ключ (текст)</option>
                        </select>
                      </div>

                      {profAuthType === 'password' && (
                        <input
                          type="password"
                          value={profPass}
                          onChange={(e) => {
                            setProfPass(e.target.value);
                            setProfDirtySecret(true);
                          }}
                          placeholder={editingProfId ? '•••••••• (оставьте пустым, чтобы не менять)' : 'Пароль'}
                          className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-1.5 text-slate-900 dark:text-slate-100"
                        />
                      )}

                      {profAuthType === 'key_file' && (
                        <div className="flex gap-2">
                          <input
                            type="text"
                            value={profKeyPath}
                            onChange={(e) => {
                              setProfKeyPath(e.target.value);
                              setProfDirtySecret(true);
                            }}
                            placeholder="Путь к файлу SSH-ключа"
                            className="flex-1 rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                          />
                          <button
                            type="button"
                            onClick={async () => {
                              const p = await backend.browsePrivateKeyFile();
                              if (p) {
                                setProfKeyPath(p);
                                setProfDirtySecret(true);
                              }
                            }}
                            className="px-2.5 py-1.5 rounded-lg bg-slate-200 dark:bg-slate-800 text-slate-200 flex items-center gap-1"
                          >
                            <FolderOpen className="w-3.5 h-3.5" />
                            <span>Обзор</span>
                          </button>
                        </div>
                      )}

                      {profAuthType === 'key' && (
                        <textarea
                          rows={3}
                          value={profKeyText}
                          onChange={(e) => {
                            setProfKeyText(e.target.value);
                            setProfDirtySecret(true);
                          }}
                          placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
                          className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-1.5 font-mono text-[11px] text-slate-900 dark:text-slate-100"
                        />
                      )}

                      {profAuthType !== 'password' && (
                        <input
                          type="password"
                          value={profPassphrase}
                          onChange={(e) => {
                            setProfPassphrase(e.target.value);
                            setProfDirtySecret(true);
                          }}
                          placeholder="Passphrase (если есть)"
                          className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-1.5 text-slate-900 dark:text-slate-100"
                        />
                      )}
                    </>
                  ) : (
                    <div className="space-y-2">
                      <VaultItemPicker items={bwItems} value={profBwItemId} onChange={setProfBwItemId} />
                      {!bwStatus.connected && <p className="text-slate-500">Сначала подключите и синхронизируйте сейф в настройках Vaultwarden / Bitwarden.</p>}
                    </div>
                  )}

                  <div className="flex items-center gap-2">
                    <input
                      type="text"
                      value={profComment}
                      onChange={(e) => setProfComment(e.target.value)}
                      placeholder="Комментарий (необязательно)"
                      className="flex-1 rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-1.5 text-slate-900 dark:text-slate-100"
                    />
                    <button
                      type="submit"
                      className="flex items-center gap-1 px-3.5 py-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-white font-medium"
                    >
                      <Plus className="w-3.5 h-3.5" />
                      <span>{editingProfId ? 'Обновить' : 'Добавить'}</span>
                    </button>
                  </div>
                </form>

                <div className="space-y-1.5">
                  {profiles.length === 0 ? (
                    <div className="py-6 text-center text-slate-500">Профилей пока нет</div>
                  ) : (
                    profiles.map((p) => (
                      <div
                        key={p.id}
                        className="flex items-center justify-between gap-2 rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 px-3 py-2"
                      >
                        <div className="min-w-0">
                          <div className="font-semibold text-slate-800 dark:text-slate-100 flex items-center gap-2">
                            <span>{p.name}</span>
                            <span className="text-[10px] px-1.5 py-0.5 rounded bg-slate-200 dark:bg-slate-800 text-slate-400">
                              {p.sourceType === 'bitwarden' ? 'Vaultwarden / Bitwarden' : p.authType}
                            </span>
                          </div>
                          <div className="text-[11px] text-slate-500 truncate">
                            {p.username ? `Пользователь: ${p.username}` : 'Пользователь из подключения / записи'}
                            {p.comment ? ` • ${p.comment}` : ''}
                          </div>
                        </div>
                        <div className="flex items-center gap-1 shrink-0">
                          <button
                            onClick={() => startEditProfile(p)}
                            className="px-2 py-1 rounded-lg text-blue-400 hover:bg-blue-500/15"
                          >
                            Изменить
                          </button>
                          <button
                            onClick={() => void handleDeleteProfile(p)}
                            className="p-1.5 rounded-lg text-slate-400 hover:text-red-400 hover:bg-red-500/15"
                          >
                            <Trash2 className="w-3.5 h-3.5" />
                          </button>
                        </div>
                      </div>
                    ))
                  )}
                </div>
              </div>
            )}

            {tab === 'bitwarden' && (
              <div className="space-y-4">
                {bwStatus.configured && (
                  <div
                    className={`rounded-xl border p-3.5 flex items-center justify-between gap-3 ${
                      bwStatus.connected
                        ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-300'
                        : 'bg-amber-500/10 border-amber-500/30 text-amber-300'
                    }`}
                  >
                    <div className="min-w-0">
                      <div className="font-semibold flex items-center gap-1.5">
                        <CheckCircle2 className="w-4 h-4 shrink-0" />
                        <span>
                          {bwStatus.connected
                            ? `Подключено • загружено записей: ${bwStatus.itemCount}`
                            : 'Настроено, но не синхронизировано'}
                        </span>
                      </div>
                      <div className="text-[11px] opacity-80 truncate mt-0.5">
                        {bwStatus.serverUrl} {bwStatus.email ? `(${bwStatus.email})` : ''}
                      </div>
                    </div>
                    <div className="flex items-center gap-1.5 shrink-0">
                      <button
                        type="button"
                        disabled={bwLoading}
                        onClick={() => void handleSyncBW()}
                        className="flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-100"
                      >
                        <RefreshCw className={`w-3.5 h-3.5 ${bwLoading ? 'animate-spin' : ''}`} />
                        <span>Обновить</span>
                      </button>
                      <button
                        type="button"
                        onClick={() => void handleDisconnectBW()}
                        className="p-1.5 rounded-lg bg-red-500/15 hover:bg-red-500/25 text-red-400"
                        title="Отключить Vaultwarden / Bitwarden"
                      >
                        <Unplug className="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>
                )}

                <form onSubmit={handleConnectBW} className="space-y-3">
                  <div>
                    <label className="block font-medium text-slate-500 mb-1">
                      URL сервера Vaultwarden / Bitwarden *
                    </label>
                    <input
                      type="url"
                      value={bwUrl}
                      onChange={(e) => setBwUrl(e.target.value)}
                      placeholder="https://vault.example.ru"
                      className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                    />
                  </div>

                  <div className="grid grid-cols-2 gap-3">
                    <div>
                      <label className="block font-medium text-slate-500 mb-1">Способ авторизации</label>
                      <select
                        value={bwMode}
                        onChange={(e) => setBwMode(e.target.value as 'api_key' | 'password')}
                        className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                      >
                        <option value="api_key">API-ключ (Client ID + Secret)</option>
                        <option value="password">Email + Мастер-пароль</option>
                      </select>
                    </div>
                    <div>
                      <label className="block font-medium text-slate-500 mb-1">Email аккаунта *</label>
                      <input
                        type="email"
                        value={bwEmail}
                        onChange={(e) => setBwEmail(e.target.value)}
                        placeholder="user@example.ru"
                        className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                      />
                    </div>
                  </div>

                  {bwMode === 'api_key' && (
                    <div className="grid grid-cols-2 gap-3">
                      <div>
                        <label className="block font-medium text-slate-500 mb-1">Client ID</label>
                        <input
                          type="text"
                          value={bwClientId}
                          onChange={(e) => setBwClientId(e.target.value)}
                          placeholder={bwStatus.configured ? 'user.xxxx (оставьте пустым, чтобы не менять)' : 'user.xxxxxxxx-xxxx-...'}
                          className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                        />
                      </div>
                      <div>
                        <label className="block font-medium text-slate-500 mb-1">Client Secret</label>
                        <input
                          type="password"
                          value={bwClientSecret}
                          onChange={(e) => setBwClientSecret(e.target.value)}
                          placeholder={bwStatus.configured ? '•••••••• (сохранено)' : 'Client Secret'}
                          className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                        />
                      </div>
                    </div>
                  )}

                  <div className="grid grid-cols-2 gap-3">
                    <div>
                      <label className="block font-medium text-slate-500 mb-1">
                        Мастер-пароль сейфа *
                      </label>
                      <input
                        type="password"
                        value={bwMasterPass}
                        onChange={(e) => setBwMasterPass(e.target.value)}
                        placeholder={bwStatus.configured ? '•••••••• (сохранено в сейфе Termik)' : 'Для локальной расшифровки сейфа'}
                        className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                      />
                    </div>
                    {bwMode === 'password' && (
                      <div>
                        <label className="block font-medium text-slate-500 mb-1">
                          Код 2FA TOTP (если включён)
                        </label>
                        <input
                          type="text"
                          value={bwTotp}
                          onChange={(e) => setBwTotp(e.target.value)}
                          placeholder="123456"
                          className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                        />
                      </div>
                    )}
                  </div>

                  <label className="flex items-center gap-2 text-slate-600 dark:text-slate-300 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={bwSkipTls}
                      onChange={(e) => setBwSkipTls(e.target.checked)}
                    />
                    <span>Разрешать самоподписанный TLS-сертификат сервера Vaultwarden / Bitwarden</span>
                  </label>

                  <div className="text-[11px] text-slate-500 leading-relaxed">
                    Сейф расшифровывается локально на вашем ПК (PBKDF2 / Argon2id + AES-256-CBC + HMAC-SHA256) и хранится только в оперативной памяти до блокировки Termik. Поддерживаются логины, пароли, SSH-ключи и кастомные поля (<code className="text-slate-400">ssh_key</code>, <code className="text-slate-400">passphrase</code>).
                  </div>

                  {bwError && (
                    <div className="rounded-xl bg-red-500/10 border border-red-500/30 px-3 py-2 text-red-400">
                      {bwError}
                    </div>
                  )}

                  <button
                    type="submit"
                    disabled={bwLoading}
                    className="px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white font-medium"
                  >
                    {bwLoading ? 'Синхронизация...' : 'Подключить и синхронизировать'}
                  </button>
                </form>
              </div>
            )}

            {tab === 'knownHosts' && (
              <div className="space-y-2">
                <p className="text-slate-500">
                  Сохранённые отпечатки ключей SSH-серверов. Если сервер был переустановлен, удалите старую запись.
                </p>
                {knownHosts.length === 0 ? (
                  <div className="py-10 text-center text-slate-500">
                    Список известных хостов пуст
                  </div>
                ) : (
                  knownHosts.map((kh) => (
                    <div
                      key={kh.hostPort}
                      className="flex items-center justify-between gap-3 rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 px-3 py-2.5"
                    >
                      <div className="min-w-0">
                        <div className="font-mono font-semibold text-slate-800 dark:text-slate-100">
                          {kh.hostPort}{' '}
                          <span className="text-[10px] font-normal text-slate-500">({kh.keyType})</span>
                        </div>
                        <div className="font-mono text-[10px] text-slate-400 truncate">
                          {kh.fingerprint}
                        </div>
                      </div>
                      <button
                        onClick={() => void handleDeleteKnownHost(kh.hostPort)}
                        className="p-1.5 rounded-lg text-slate-400 hover:text-red-400 hover:bg-red-500/15 shrink-0"
                        title="Удалить ключ хоста"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </div>
                  ))
                )}
              </div>
            )}

            {tab === 'importExport' && (
              <div className="space-y-4">
                {/* Full 1-file Encrypted Portable Backup */}
                <div className="rounded-xl bg-blue-500/10 border border-blue-500/30 p-4 space-y-3">
                  <div className="font-semibold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                    <Archive className="w-4 h-4 text-blue-400" />
                    <span>Полный перенос на другой ПК одним файлом (.tmkbackup)</span>
                  </div>
                  <p className="text-slate-600 dark:text-slate-400 leading-relaxed">
                    Сохраняет <b>всё</b> в один защищённый файл с проверкой целостности SHA-256: папки, подключения, комментарии, зашифрованные пароли, общие профили, SSH-туннели, сниппеты, настройки Vaultwarden / Bitwarden, известные хосты и оформление. Все секреты остаются зашифрованы вашим мастер-паролем.
                  </p>

                  <label className="flex items-center gap-2 text-slate-700 dark:text-slate-300 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={embedDiskKeys}
                      onChange={(e) => setEmbedDiskKeys(e.target.checked)}
                    />
                    <span>
                      Вшить файлы SSH-ключей с диска внутрь бэкапа (чтобы на новом ПК всё работало без копирования папки ~/.ssh)
                    </span>
                  </label>

                  <div className="flex flex-wrap items-center gap-2 pt-1">
                    <button
                      disabled={backupBusy}
                      onClick={async () => {
                        setBackupBusy(true);
                        try {
                          const res = await backend.createFullBackupDialog(embedDiskKeys);
                          if (res) {
                            const extra =
                              res.manifest.embeddedKeysCount > 0
                                ? `, вшито SSH-ключей: ${res.manifest.embeddedKeysCount}`
                                : '';
                            pushToast(
                              `Бэкап создан (${res.manifest.connectionsCount} подключений${extra}): ${res.filePath}`,
                              'success'
                            );
                          }
                        } catch (err) {
                          pushToast(`Ошибка создания бэкапа: ${err}`, 'error');
                        } finally {
                          setBackupBusy(false);
                        }
                      }}
                      className="flex items-center gap-1.5 px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white font-medium shadow-sm"
                    >
                      <Archive className="w-4 h-4" />
                      <span>Создать полный бэкап (.tmkbackup)</span>
                    </button>

                    <button
                      disabled={backupBusy}
                      onClick={async () => {
                        try {
                          const res = await backend.inspectBackupDialog();
                          if (res) setPendingRestore(res);
                        } catch (err) {
                          pushToast(`Ошибка проверки бэкапа: ${err}`, 'error');
                        }
                      }}
                      className="flex items-center gap-1.5 px-4 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-800 dark:text-slate-100 font-medium"
                    >
                      <ArchiveRestore className="w-4 h-4 text-blue-400" />
                      <span>Восстановить из бэкапа...</span>
                    </button>
                  </div>

                  {pendingRestore && (
                    <div className="rounded-xl bg-white dark:bg-surface-900 border border-amber-500/40 p-3.5 space-y-2">
                      <div className="font-semibold text-amber-400">
                        Подтверждение восстановления (SHA-256 проверен)
                      </div>
                      <div className="text-[11px] text-slate-500 dark:text-slate-400 space-y-0.5">
                        <div className="truncate font-mono">{pendingRestore.filePath}</div>
                        <div>
                          Создан: {new Date(pendingRestore.manifest.createdAt).toLocaleString('ru-RU')} (Termik v{pendingRestore.manifest.appVersion})
                        </div>
                        <div>
                          Подключений: <b>{pendingRestore.manifest.connectionsCount}</b> • Папок:{' '}
                          <b>{pendingRestore.manifest.foldersCount}</b> • Туннелей:{' '}
                          <b>{pendingRestore.manifest.tunnelsCount}</b> • Профилей:{' '}
                          <b>{pendingRestore.manifest.profilesCount}</b> • Сниппетов:{' '}
                          <b>{pendingRestore.manifest.snippetsCount}</b>
                          {pendingRestore.manifest.embeddedKeysCount > 0 && (
                            <>
                              {' '}
                              • Вшитых SSH-ключей: <b>{pendingRestore.manifest.embeddedKeysCount}</b>
                            </>
                          )}
                        </div>
                        <div className="text-amber-300/90 pt-1">
                          Текущая база будет сохранена в резервную копию <code>termik.db.before-restore</code>, активные сессии будут закрыты, и потребуется ввести мастер-пароль из бэкапа.
                        </div>
                      </div>
                      <div className="flex justify-end gap-2 pt-1">
                        <button
                          onClick={() => setPendingRestore(null)}
                          className="px-3 py-1.5 rounded-lg bg-slate-200 dark:bg-slate-800 text-slate-600 dark:text-slate-300"
                        >
                          Отмена
                        </button>
                        <button
                          disabled={backupBusy}
                          onClick={async () => {
                            setBackupBusy(true);
                            try {
                              await backend.restoreFullBackup(pendingRestore.filePath);
                              setPendingRestore(null);
                              setSettingsOpen(false);
                              pushToast(
                                'Бэкап восстановлен! Разблокируйте сейф мастер-паролем из бэкапа.',
                                'success'
                              );
                            } catch (err) {
                              pushToast(`Ошибка восстановления: ${err}`, 'error');
                            } finally {
                              setBackupBusy(false);
                            }
                          }}
                          className="px-4 py-1.5 rounded-lg bg-amber-600 hover:bg-amber-500 text-white font-medium"
                        >
                          Подтвердить восстановление
                        </button>
                      </div>
                    </div>
                  )}
                </div>

                <div className="rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-4 space-y-2.5">
                  <div className="font-semibold text-slate-800 dark:text-slate-100">
                    Импорт из OpenSSH (~/.ssh/config)
                  </div>
                  <p className="text-slate-500">
                    Переносит блоки Host, HostName, Port, User, пути к ключам IdentityFile и автоматически связывает ProxyJump.
                  </p>
                  <button
                    onClick={async () => {
                      try {
                        const res = await backend.importSSHConfigDialog();
                        if (res) {
                          await refreshData();
                          pushToast(
                            `Импортировано SSH-подключений: ${res.importedCount} (папок: ${res.foldersCount})`,
                            'success'
                          );
                        }
                      } catch (err) {
                        pushToast(`Ошибка импорта: ${err}`, 'error');
                      }
                    }}
                    className="flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
                  >
                    <FileUp className="w-4 h-4" />
                    <span>Выбрать файл ~/.ssh/config</span>
                  </button>
                </div>

                <div className="rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-4 space-y-2.5">
                  <div className="font-semibold text-slate-800 dark:text-slate-100">
                    Импорт из MobaXterm (.mxtsessions)
                  </div>
                  <p className="text-slate-500">
                    Экспортируйте сессии в MobaXterm (ПКМ по дереву сессий → Export sessions to file) и загрузите файл сюда. Поддерживаются SSH, SFTP, FTP, VNC, RDP, Serial и структура вложенных папок.
                  </p>
                  <button
                    onClick={async () => {
                      try {
                        const res = await backend.importMobaXtermDialog();
                        if (res) {
                          await refreshData();
                          pushToast(
                            `Импортировано из MobaXterm: ${res.importedCount} подключений, папок: ${res.foldersCount}`,
                            'success'
                          );
                        }
                      } catch (err) {
                        pushToast(`Ошибка импорта MobaXterm: ${err}`, 'error');
                      }
                    }}
                    className="flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
                  >
                    <FileUp className="w-4 h-4" />
                    <span>Выбрать файл .mxtsessions</span>
                  </button>
                </div>

                <div className="rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-4 space-y-3">
                  <div className="flex items-center justify-between gap-2">
                    <div className="font-semibold text-slate-800 dark:text-slate-100">
                      Экспорт и импорт отдельных подключений (JSON, без паролей)
                    </div>
                    {connections.length > 0 && (
                      <div className="flex items-center gap-2 text-[11px]">
                        <button
                          type="button"
                          onClick={() => setSelectedExportIds(connections.map((c) => c.id))}
                          className="text-blue-400 hover:text-blue-300"
                        >
                          Выбрать все
                        </button>
                        <button
                          type="button"
                          onClick={() => setSelectedExportIds([])}
                          className="text-slate-400 hover:text-slate-200"
                        >
                          Снять
                        </button>
                      </div>
                    )}
                  </div>
                  <p className="text-slate-500">
                    Удобно передать коллеге отдельные серверы или папку: пароли и ключи не включаются.
                  </p>

                  {connections.length > 0 && (
                    <div className="max-h-36 overflow-y-auto rounded-lg bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 p-2 space-y-1">
                      {connections.map((c) => {
                        const checked = selectedExportIds.includes(c.id);
                        return (
                          <label
                            key={c.id}
                            className="flex items-center justify-between gap-2 px-1.5 py-1 rounded hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
                          >
                            <span className="flex items-center gap-2 min-w-0">
                              <input
                                type="checkbox"
                                checked={checked}
                                onChange={() =>
                                  setSelectedExportIds((prev) =>
                                    checked ? prev.filter((x) => x !== c.id) : [...prev, c.id]
                                  )
                                }
                              />
                              <span className="font-medium text-slate-800 dark:text-slate-100 truncate">
                                {c.name}
                              </span>
                            </span>
                            <span className="font-mono text-[10px] text-slate-500 shrink-0">
                              {c.protocol.toUpperCase()} • {c.host}
                            </span>
                          </label>
                        );
                      })}
                    </div>
                  )}

                  <div className="flex flex-wrap items-center gap-2">
                    <button
                      disabled={selectedExportIds.length === 0}
                      onClick={async () => {
                        try {
                          const p = await backend.exportSelectedConnectionsDialog(selectedExportIds);
                          if (p) {
                            pushToast(
                              `Экспортировано подключений (${selectedExportIds.length}): ${p}`,
                              'success'
                            );
                          }
                        } catch (err) {
                          pushToast(`Ошибка экспорта: ${err}`, 'error');
                        }
                      }}
                      className="flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-40 text-white font-medium"
                    >
                      <Download className="w-4 h-4" />
                      <span>Экспортировать выбранные ({selectedExportIds.length})</span>
                    </button>

                    <button
                      onClick={async () => {
                        try {
                          const p = await backend.exportStructureDialog();
                          if (p) {
                            pushToast(`Полная структура экспортирована: ${p}`, 'success');
                          }
                        } catch (err) {
                          pushToast(`Ошибка экспорта: ${err}`, 'error');
                        }
                      }}
                      className="flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-800 dark:text-slate-100 font-medium"
                    >
                      <Download className="w-4 h-4" />
                      <span>Экспорт всей структуры</span>
                    </button>

                    <button
                      onClick={async () => {
                        try {
                          const res = await backend.importTermikJSONDialog();
                          if (res) {
                            await refreshData();
                            pushToast(
                              `Импортировано из JSON: ${res.importedCount} подключений, папок: ${res.foldersCount}`,
                              'success'
                            );
                          }
                        } catch (err) {
                          pushToast(`Ошибка импорта JSON: ${err}`, 'error');
                        }
                      }}
                      className="flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-800 dark:text-slate-100 font-medium"
                    >
                      <FileUp className="w-4 h-4" />
                      <span>Импорт Termik JSON</span>
                    </button>
                  </div>
                </div>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};
