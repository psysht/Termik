import React, { useEffect, useState } from 'react';
import { Eye, EyeOff, FolderOpen, KeyRound, RefreshCw, Star, X } from 'lucide-react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';
import {
  AuthType,
  Connection,
  CredentialMode,
  FTPConfig,
  Protocol,
  PROTOCOL_META,
  RDPConfig,
  SerialConfig,
  SerialPortInfo,
} from '../types/models';

const COLOR_SWATCHES = ['', '#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#ec4899', '#06b6d4'];

export const ConnectionModal: React.FC = () => {
  const {
    connectionModalOpen,
    editingConnection,
    prefillConnection,
    defaultFolderId,
    folders,
    connections,
    tunnels,
    profiles,
    vwStatus,
    vwItems,
    closeConnectionModal,
    setSettingsOpen,
    refreshData,
    refreshVaultwarden,
    pushToast,
  } = useTermikStore();

  const [name, setName] = useState('');
  const [protocol, setProtocol] = useState<Protocol>('ssh');
  const [folderId, setFolderId] = useState('');
  const [host, setHost] = useState('');
  const [port, setPort] = useState(22);
  const [username, setUsername] = useState('root');
  const [credentialMode, setCredentialMode] = useState<CredentialMode>('local');
  const [credentialProfileId, setCredentialProfileId] = useState('');
  const [vaultwardenItemId, setVaultwardenItemId] = useState('');
  const [vwSearch, setVwSearch] = useState('');
  const [authType, setAuthType] = useState<AuthType>('password');
  const [password, setPassword] = useState('');
  const [privateKey, setPrivateKey] = useState('');
  const [privateKeyPath, setPrivateKeyPath] = useState('');
  const [passphrase, setPassphrase] = useState('');
  const [secretLoaded, setSecretLoaded] = useState(false);
  const [secretDirty, setSecretDirty] = useState(false);
  const [showPass, setShowPass] = useState(false);

  const [jumpConnectionId, setJumpConnectionId] = useState('');
  const [comment, setComment] = useState('');
  const [tagsText, setTagsText] = useState('');
  const [color, setColor] = useState('');
  const [isFavorite, setIsFavorite] = useState(false);
  const [error, setError] = useState('');
  const [saving, setSaving] = useState(false);

  // Serial (COM) specific settings
  const [serialPorts, setSerialPorts] = useState<SerialPortInfo[]>([]);
  const [scanningPorts, setScanningPorts] = useState(false);
  const [serialCfg, setSerialCfg] = useState<SerialConfig>({
    baudRate: 115200,
    dataBits: 8,
    parity: 'none',
    stopBits: '1',
    localEcho: false,
    lineEnding: 'crlf',
  });

  // FTP / FTPS settings
  const [ftpCfg, setFtpCfg] = useState<FTPConfig>({
    tlsMode: 'none',
    skipTlsVerify: true,
  });

  // RDP settings
  const [rdpCfg, setRdpCfg] = useState<RDPConfig>({
    domain: '',
    fullScreen: true,
    width: 1600,
    height: 900,
    useAllMonitors: false,
    redirectClipboard: true,
    redirectDrives: false,
    redirectSmartCards: true,
    redirectUsb: false,
    ignoreCertWarning: true,
    audioMode: 0,
    enableNla: true,
    gatewayHost: '',
  });

  // WEB settings
  const [webTunnelId, setWebTunnelId] = useState('');

  const scanSerialPorts = async () => {
    setScanningPorts(true);
    try {
      const list = await backend.listSerialPorts();
      setSerialPorts(list || []);
    } catch {
      setSerialPorts([]);
    } finally {
      setScanningPorts(false);
    }
  };

  useEffect(() => {
    if (!connectionModalOpen) return;
    setError('');
    setShowPass(false);

    if (editingConnection) {
      setName(editingConnection.name);
      setProtocol(editingConnection.protocol);
      setFolderId(editingConnection.folderId);
      setHost(editingConnection.host);
      setPort(editingConnection.port || PROTOCOL_META[editingConnection.protocol]?.defaultPort || 22);
      setUsername(editingConnection.username);
      setCredentialMode(editingConnection.credentialMode || 'local');
      setCredentialProfileId(editingConnection.credentialProfileId || '');
      setVaultwardenItemId(editingConnection.vaultwardenItemId || '');
      setVwSearch('');
      setAuthType(editingConnection.authType || 'password');
      setJumpConnectionId(editingConnection.jumpConnectionId || '');
      setComment(editingConnection.comment || '');
      setTagsText((editingConnection.tags || []).join(', '));
      setColor(editingConnection.color || '');
      setIsFavorite(Boolean(editingConnection.isFavorite));
      setPassword('');
      setPrivateKey('');
      setPrivateKeyPath('');
      setPassphrase('');
      setSecretLoaded(false);
      setSecretDirty(false);
      try {
        const parsed = JSON.parse(editingConnection.configJson || '{}');
        setSerialCfg({
          baudRate: parsed.baudRate || editingConnection.port || 115200,
          dataBits: parsed.dataBits || 8,
          parity: parsed.parity || 'none',
          stopBits: parsed.stopBits || '1',
          localEcho: Boolean(parsed.localEcho),
          lineEnding: parsed.lineEnding || 'crlf',
        });
        setFtpCfg({
          tlsMode: parsed.tlsMode || 'none',
          skipTlsVerify: parsed.skipTlsVerify ?? true,
        });
        setRdpCfg({
          domain: parsed.domain || '',
          fullScreen: parsed.fullScreen ?? true,
          width: parsed.width || 1600,
          height: parsed.height || 900,
          useAllMonitors: Boolean(parsed.useAllMonitors),
          redirectClipboard: parsed.redirectClipboard ?? true,
          redirectDrives: Boolean(parsed.redirectDrives),
          redirectSmartCards: parsed.redirectSmartCards ?? true,
          redirectUsb: Boolean(parsed.redirectUsb),
          ignoreCertWarning: parsed.ignoreCertWarning ?? true,
          audioMode: parsed.audioMode ?? 0,
          enableNla: parsed.enableNla ?? true,
          gatewayHost: parsed.gatewayHost || '',
        });
        setWebTunnelId(parsed.tunnelId || '');
      } catch {
        // use defaults
      }
      if (editingConnection.protocol === 'serial') {
        void scanSerialPorts();
      }
    } else {
      const pProto = prefillConnection?.protocol || 'ssh';
      setName(prefillConnection?.name || '');
      setProtocol(pProto);
      setFolderId(defaultFolderId || '');
      setHost(prefillConnection?.host || '');
      setPort(prefillConnection?.port ?? PROTOCOL_META[pProto].defaultPort);
      setUsername(pProto === 'rdp' ? 'Administrator' : pProto === 'web' ? '' : 'root');
      setCredentialMode('local');
      setCredentialProfileId('');
      setVaultwardenItemId('');
      setVwSearch('');
      setAuthType('password');
      setJumpConnectionId('');
      setComment('');
      setTagsText('');
      setColor('');
      setIsFavorite(false);
      setPassword('');
      setPrivateKey('');
      setPrivateKeyPath('');
      setPassphrase('');
      setSecretLoaded(true);
      setSecretDirty(true);
      setWebTunnelId('');
    }
  }, [connectionModalOpen, editingConnection, prefillConnection, defaultFolderId]);

  if (!connectionModalOpen) return null;

  const sshCandidates = connections.filter(
    (c) => c.protocol === 'ssh' && c.id !== editingConnection?.id
  );

  const handleProtocolChange = (next: Protocol) => {
    const prevDefault = PROTOCOL_META[protocol]?.defaultPort;
    setProtocol(next);
    if (port === prevDefault || port === 0) {
      setPort(PROTOCOL_META[next].defaultPort);
    }
    if (next === 'serial') {
      void scanSerialPorts();
    }
  };

  const handleRevealSecret = async () => {
    if (!editingConnection) return;
    try {
      const sec = await backend.getConnectionSecret(editingConnection.id);
      setPassword(sec.password || '');
      setPrivateKey(sec.privateKey || '');
      setPrivateKeyPath(sec.privateKeyPath || '');
      setPassphrase(sec.passphrase || '');
      setSecretLoaded(true);
      setShowPass(true);
    } catch (err) {
      setError(`Не удалось загрузить секрет: ${err}`);
    }
  };

  const handleTogglePasswordVisibility = async () => {
    if (showPass) {
      setShowPass(false);
      return;
    }
    if (editingConnection?.hasSecret && !secretLoaded) {
      await handleRevealSecret();
      return;
    }
    setShowPass(true);
  };
  const handleBrowseKey = async () => {
    try {
      const p = await backend.browsePrivateKeyFile();
      if (p) {
        setPrivateKeyPath(p);
        setSecretDirty(true);
      }
    } catch (err) {
      pushToast(String(err), 'error');
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!name.trim()) {
      setError('Укажите название подключения');
      return;
    }
    if (protocol !== 'serial' && !host.trim()) {
      setError('Укажите хост или IP-адрес');
      return;
    }
    if (protocol === 'serial' && !host.trim()) {
      setError('Укажите COM-порт (например COM3)');
      return;
    }

    const tags = tagsText
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean);

    const nextConfigJson =
      protocol === 'serial'
        ? JSON.stringify({ ...serialCfg, baudRate: Number(serialCfg.baudRate) || 115200 })
        : protocol === 'ftp'
        ? JSON.stringify(ftpCfg)
        : protocol === 'rdp'
        ? JSON.stringify(rdpCfg)
        : protocol === 'web'
        ? JSON.stringify({ tunnelId: webTunnelId })
        : editingConnection?.configJson || '{}';

    const conn: Connection = {
      id: editingConnection?.id || '',
      folderId,
      name: name.trim(),
      protocol,
      host: host.trim(),
      port: protocol === 'serial' ? Number(serialCfg.baudRate) || 115200 : Number(port) || 0,
      configJson: nextConfigJson,
      credentialMode,
      credentialProfileId: credentialMode === 'profile' ? credentialProfileId : '',
      username: username.trim(),
      authType,
      hasSecret: editingConnection?.hasSecret || false,
      vaultwardenItemId: credentialMode === 'vaultwarden' ? vaultwardenItemId : '',
      jumpConnectionId,
      comment,
      tags,
      color,
      isFavorite,
      sortOrder: editingConnection?.sortOrder || 0,
    };

    setSaving(true);
    try {
      await backend.saveConnection({
        connection: conn,
        secret: {
          password,
          privateKey,
          privateKeyPath,
          passphrase,
        },
        updateSecret: !editingConnection || secretDirty,
      });
      await refreshData();
      closeConnectionModal();
      pushToast(
        editingConnection ? `Подключение «${conn.name}» обновлено` : `Подключение «${conn.name}» создано`,
        'success'
      );
    } catch (err) {
      setError(String(err));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-xs p-4">
      <div className="w-full max-w-2xl max-h-[90vh] flex flex-col rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
        {/* Header */}
        <div className="px-5 py-3.5 flex items-center justify-between border-b border-slate-200 dark:border-slate-800">
          <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
            {editingConnection ? 'Редактирование подключения' : 'Новое подключение'}
          </h2>
          <button
            onClick={closeConnectionModal}
            className="p-1 rounded-lg text-slate-400 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Body */}
        <form onSubmit={handleSubmit} className="flex-1 overflow-y-auto p-5 space-y-4 text-xs">
          {/* Protocol selector */}
          <div>
            <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1.5">
              Протокол
            </label>
            <div className="grid grid-cols-7 gap-1.5">
              {(Object.keys(PROTOCOL_META) as Protocol[]).map((p) => {
                const m = PROTOCOL_META[p];
                const active = protocol === p;
                return (
                  <button
                    key={p}
                    type="button"
                    onClick={() => handleProtocolChange(p)}
                    className={`py-2 px-1.5 rounded-xl border text-center font-medium transition-all ${
                      active
                        ? 'bg-blue-600/20 border-blue-500 text-blue-400 shadow-sm'
                        : 'bg-slate-50 dark:bg-surface-900 border-slate-200 dark:border-slate-800 text-slate-600 dark:text-slate-400 hover:border-slate-600'
                    }`}
                  >
                    <div>{m.short}</div>
                    {m.stageHint && (
                      <div className="text-[9px] text-slate-500 mt-0.5">{m.stageHint}</div>
                    )}
                  </button>
                );
              })}
            </div>
          </div>

          {/* Name & Folder */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                Название *
              </label>
              <input
                type="text"
                autoFocus
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Например: Prod Web-01"
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
              />
            </div>
            <div>
              <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                Папка
              </label>
              <select
                value={folderId}
                onChange={(e) => setFolderId(e.target.value)}
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
              >
                <option value="">Без папки (корень)</option>
                {folders.map((f) => (
                  <option key={f.id} value={f.id}>
                    {f.name}
                  </option>
                ))}
              </select>
            </div>
          </div>

          {/* Host / Port / Username OR Serial COM settings OR WEB settings */}
          {protocol === 'web' ? (
            <div className="space-y-3">
              <div className="grid grid-cols-12 gap-3">
                <div className="col-span-8">
                  <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                    URL веб-страницы / админки *
                  </label>
                  <input
                    type="text"
                    value={host}
                    onChange={(e) => setHost(e.target.value)}
                    placeholder="https://admin.example.ru или http://127.0.0.1:8080"
                    className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
                  />
                </div>
                <div className="col-span-4">
                  <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                    Логин (опционально)
                  </label>
                  <input
                    type="text"
                    value={username}
                    onChange={(e) => setUsername(e.target.value)}
                    placeholder="admin"
                    className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
                  />
                </div>
              </div>

              <div className="rounded-xl bg-slate-50 dark:bg-surface-900/80 border border-slate-200 dark:border-slate-800 p-3.5 space-y-2">
                <label className="block font-semibold text-slate-700 dark:text-slate-200">
                  Автозапуск SSH-туннеля перед открытием (опционально)
                </label>
                <select
                  value={webTunnelId}
                  onChange={(e) => setWebTunnelId(e.target.value)}
                  className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-2 text-slate-900 dark:text-slate-100"
                >
                  <option value="">Без туннеля (открыть URL напрямую)</option>
                  {tunnels.map((t) => (
                    <option key={t.id} value={t.id}>
                      {t.name} ({t.localHost}:{t.localPort})
                    </option>
                  ))}
                </select>
                <p className="text-[11px] text-slate-500">
                  При клике на подключение Termik сам запустит выбранный SSH-туннель (если он ещё не запущен) и откроет страницу в браузере. Логин и пароль можно скопировать в 1 клик прямо из списка.
                </p>
              </div>
            </div>
          ) : protocol === 'serial' ? (
            <div className="rounded-xl bg-slate-50 dark:bg-surface-900/80 border border-slate-200 dark:border-slate-800 p-3.5 space-y-3">
              <div className="flex items-center justify-between">
                <span className="font-semibold text-slate-700 dark:text-slate-200">
                  Параметры последовательного порта (COM)
                </span>
                <button
                  type="button"
                  onClick={() => void scanSerialPorts()}
                  className="flex items-center gap-1 text-blue-400 hover:text-blue-300 font-medium"
                >
                  <RefreshCw className={`w-3 h-3 ${scanningPorts ? 'animate-spin' : ''}`} />
                  <span>Сканировать порты</span>
                </button>
              </div>

              <div className="grid grid-cols-12 gap-2.5">
                <div className="col-span-6">
                  <label className="block text-slate-500 mb-1">COM-порт *</label>
                  <div className="flex gap-1.5">
                    <input
                      type="text"
                      list="termik-com-ports"
                      value={host}
                      onChange={(e) => setHost(e.target.value)}
                      placeholder="COM3"
                      className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                    />
                    <datalist id="termik-com-ports">
                      {serialPorts.map((p) => (
                        <option key={p.name} value={p.name}>
                          {p.description}
                        </option>
                      ))}
                    </datalist>
                  </div>
                  {serialPorts.length > 0 && (
                    <div className="flex flex-wrap gap-1 mt-1.5">
                      {serialPorts.map((p) => (
                        <button
                          key={p.name}
                          type="button"
                          onClick={() => setHost(p.name)}
                          className={`px-2 py-0.5 rounded text-[10px] font-mono border ${
                            host === p.name
                              ? 'bg-blue-600/20 border-blue-500 text-blue-400'
                              : 'border-slate-700 text-slate-400 hover:text-slate-200'
                          }`}
                          title={p.description}
                        >
                          {p.name}
                        </button>
                      ))}
                    </div>
                  )}
                </div>

                <div className="col-span-3">
                  <label className="block text-slate-500 mb-1">Скорость (бод)</label>
                  <select
                    value={serialCfg.baudRate}
                    onChange={(e) =>
                      setSerialCfg({ ...serialCfg, baudRate: Number(e.target.value) })
                    }
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                  >
                    {[9600, 19200, 38400, 57600, 115200, 230400, 460800, 921600].map((b) => (
                      <option key={b} value={b}>
                        {b}
                      </option>
                    ))}
                  </select>
                </div>

                <div className="col-span-3">
                  <label className="block text-slate-500 mb-1">Биты данных</label>
                  <select
                    value={serialCfg.dataBits}
                    onChange={(e) =>
                      setSerialCfg({ ...serialCfg, dataBits: Number(e.target.value) })
                    }
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                  >
                    {[8, 7, 6, 5].map((d) => (
                      <option key={d} value={d}>
                        {d}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              <div className="grid grid-cols-3 gap-2.5">
                <div>
                  <label className="block text-slate-500 mb-1">Чётность</label>
                  <select
                    value={serialCfg.parity}
                    onChange={(e) =>
                      setSerialCfg({
                        ...serialCfg,
                        parity: e.target.value as SerialConfig['parity'],
                      })
                    }
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2 py-1.5 text-slate-900 dark:text-slate-100"
                  >
                    <option value="none">Нет (None)</option>
                    <option value="odd">Нечёт (Odd)</option>
                    <option value="even">Чёт (Even)</option>
                    <option value="mark">Mark</option>
                    <option value="space">Space</option>
                  </select>
                </div>

                <div>
                  <label className="block text-slate-500 mb-1">Стоп-биты</label>
                  <select
                    value={serialCfg.stopBits}
                    onChange={(e) =>
                      setSerialCfg({
                        ...serialCfg,
                        stopBits: e.target.value as SerialConfig['stopBits'],
                      })
                    }
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2 py-1.5 text-slate-900 dark:text-slate-100"
                  >
                    <option value="1">1</option>
                    <option value="1.5">1.5</option>
                    <option value="2">2</option>
                  </select>
                </div>

                <div>
                  <label className="block text-slate-500 mb-1">Окончание строки</label>
                  <select
                    value={serialCfg.lineEnding}
                    onChange={(e) =>
                      setSerialCfg({
                        ...serialCfg,
                        lineEnding: e.target.value as SerialConfig['lineEnding'],
                      })
                    }
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2 py-1.5 text-slate-900 dark:text-slate-100"
                  >
                    <option value="crlf">CRLF (\r\n)</option>
                    <option value="lf">LF (\n)</option>
                    <option value="cr">CR (\r)</option>
                  </select>
                </div>
              </div>

              <label className="flex items-center gap-2 text-slate-600 dark:text-slate-300 cursor-pointer">
                <input
                  type="checkbox"
                  checked={serialCfg.localEcho}
                  onChange={(e) =>
                    setSerialCfg({ ...serialCfg, localEcho: e.target.checked })
                  }
                />
                <span>Локальное эхо (отображать вводимые символы в терминале)</span>
              </label>
            </div>
          ) : (
            <div className="grid grid-cols-12 gap-3">
              <div className="col-span-6">
                <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                  Хост / IP-адрес *
                </label>
                <input
                  type="text"
                  value={host}
                  onChange={(e) => setHost(e.target.value)}
                  placeholder="192.168.1.10 или srv.example.ru"
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
                />
              </div>
              <div className="col-span-2">
                <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                  Порт
                </label>
                <input
                  type="number"
                  value={port}
                  onChange={(e) => setPort(Number(e.target.value))}
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
                />
              </div>
              <div className="col-span-4">
                <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                  Пользователь
                </label>
                <input
                  type="text"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  placeholder="root"
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
                />
              </div>
            </div>
          )}

          {/* Credentials */}
          {protocol !== 'serial' && (
            <div className="rounded-xl bg-slate-50 dark:bg-surface-900/80 border border-slate-200 dark:border-slate-800 p-3.5 space-y-3">
              <div className="flex items-center justify-between">
                <span className="font-semibold text-slate-700 dark:text-slate-200 flex items-center gap-1.5">
                  <KeyRound className="w-3.5 h-3.5 text-blue-400" />
                  Аутентификация
                </span>
                {editingConnection?.hasSecret && !secretLoaded && authType !== 'password' && (
                  <button
                    type="button"
                    onClick={() => void handleRevealSecret()}
                    className="text-blue-400 hover:text-blue-300 font-medium"
                  >
                    Загрузить сохранённый ключ
                  </button>
                )}
              </div>

              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-slate-500 mb-1">Источник учётных данных</label>
                  <select
                    value={credentialMode}
                    onChange={(e) => setCredentialMode(e.target.value as CredentialMode)}
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100"
                  >
                    <option value="local">Локальный сейф Termik</option>
                    <option value="profile">Общий профиль учётных данных</option>
                    <option value="vaultwarden">Vaultwarden API</option>
                    <option value="ask">Спрашивать при подключении</option>
                  </select>
                </div>

                {credentialMode === 'local' && (
                  <div>
                    <label className="block text-slate-500 mb-1">Способ входа</label>
                    <select
                      value={authType}
                      onChange={(e) => {
                        setAuthType(e.target.value as AuthType);
                        setSecretDirty(true);
                      }}
                      className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100"
                    >
                      <option value="password">Пароль</option>
                      <option value="key_file">Файл SSH-ключа на диске</option>
                      <option value="key">Приватный SSH-ключ (в сейфе)</option>
                    </select>
                  </div>
                )}
              </div>

              {credentialMode === 'profile' && (
                <div className="space-y-2">
                  <div className="flex items-center justify-between">
                    <label className="text-slate-500">Выберите общий профиль</label>
                    <button
                      type="button"
                      onClick={() => {
                        closeConnectionModal();
                        setSettingsOpen(true, 'profiles');
                      }}
                      className="text-blue-400 hover:text-blue-300 font-medium"
                    >
                      Управление профилями →
                    </button>
                  </div>
                  <select
                    value={credentialProfileId}
                    onChange={(e) => setCredentialProfileId(e.target.value)}
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-2 text-slate-900 dark:text-slate-100"
                  >
                    <option value="">Выберите профиль...</option>
                    {profiles.map((p) => (
                      <option key={p.id} value={p.id}>
                        {p.name} {p.username ? `(${p.username})` : ''}
                      </option>
                    ))}
                  </select>
                </div>
              )}

              {credentialMode === 'vaultwarden' && (
                <div className="space-y-2">
                  <div className="flex items-center justify-between">
                    <label className="text-slate-500">
                      Запись Vaultwarden ({vwItems.length} доступно)
                    </label>
                    <div className="flex items-center gap-2">
                      {vwStatus.configured && (
                        <button
                          type="button"
                          onClick={async () => {
                            try {
                              await backend.syncVaultwarden();
                              await refreshVaultwarden();
                              pushToast('Vaultwarden синхронизирован', 'success');
                            } catch (err) {
                              pushToast(String(err), 'error');
                            }
                          }}
                          className="text-emerald-400 hover:text-emerald-300 font-medium"
                        >
                          Синхронизировать
                        </button>
                      )}
                      <button
                        type="button"
                        onClick={() => {
                          closeConnectionModal();
                          setSettingsOpen(true, 'vaultwarden');
                        }}
                        className="text-blue-400 hover:text-blue-300 font-medium"
                      >
                        Настроить Vaultwarden →
                      </button>
                    </div>
                  </div>

                  {!vwStatus.configured ? (
                    <div className="rounded-lg bg-amber-500/10 border border-amber-500/30 p-2.5 text-amber-300">
                      Сначала подключите сервер Vaultwarden в Настройках → Vaultwarden API.
                    </div>
                  ) : (
                    <>
                      <input
                        type="text"
                        value={vwSearch}
                        onChange={(e) => setVwSearch(e.target.value)}
                        placeholder="Фильтр записей Vaultwarden..."
                        className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100"
                      />
                      <select
                        value={vaultwardenItemId}
                        onChange={(e) => {
                          const id = e.target.value;
                          setVaultwardenItemId(id);
                          const chosen = vwItems.find((i) => i.id === id);
                          if (chosen && chosen.username && (!username || username === 'root')) {
                            setUsername(chosen.username);
                          }
                        }}
                        className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-2 text-slate-900 dark:text-slate-100"
                      >
                        <option value="">Выберите запись Vaultwarden...</option>
                        {vwItems
                          .filter((it) => {
                            const q = vwSearch.trim().toLowerCase();
                            if (!q) return true;
                            return (
                              it.name.toLowerCase().includes(q) ||
                              it.username.toLowerCase().includes(q) ||
                              it.uri.toLowerCase().includes(q)
                            );
                          })
                          .map((it) => (
                            <option key={it.id} value={it.id}>
                              {it.name}
                              {it.username ? ` (${it.username})` : ''}
                              {it.hasSshKey ? ' [SSH-ключ]' : it.hasPassword ? ' [Пароль]' : ''}
                            </option>
                          ))}
                      </select>
                    </>
                  )}
                </div>
              )}

              {credentialMode === 'local' && (
                <>
                  {authType === 'password' && (
                    <div className="relative">
                      <input
                        type={showPass ? 'text' : 'password'}
                        value={password}
                        onChange={(e) => {
                          setPassword(e.target.value);
                          setSecretDirty(true);
                        }}
                        placeholder={
                          editingConnection?.hasSecret && !secretLoaded
                            ? '•••••••• (оставьте пустым, чтобы не менять)'
                            : 'Введите пароль'
                        }
                        className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-2 pr-9 text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
                      />
                      <button
                        type="button"
                        onClick={() => void handleTogglePasswordVisibility()}
                        className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-200"
                        title={showPass ? 'Скрыть пароль' : 'Показать сохранённый пароль'}
                      >
                        {showPass ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                      </button>
                    </div>
                  )}

                  {authType === 'key_file' && (
                    <div className="space-y-2">
                      <div className="flex gap-2">
                        <input
                          type="text"
                          value={privateKeyPath}
                          onChange={(e) => {
                            setPrivateKeyPath(e.target.value);
                            setSecretDirty(true);
                          }}
                          placeholder="C:\Users\...\id_ed25519"
                          className="flex-1 rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                        />
                        <button
                          type="button"
                          onClick={() => void handleBrowseKey()}
                          className="px-3 py-2 rounded-lg bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 flex items-center gap-1.5"
                        >
                          <FolderOpen className="w-3.5 h-3.5" />
                          <span>Обзор</span>
                        </button>
                      </div>
                      <input
                        type="password"
                        value={passphrase}
                        onChange={(e) => {
                          setPassphrase(e.target.value);
                          setSecretDirty(true);
                        }}
                        placeholder="Кодовая фраза (passphrase), если ключ зашифрован"
                        className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                      />
                    </div>
                  )}

                  {authType === 'key' && (
                    <div className="space-y-2">
                      <textarea
                        rows={4}
                        value={privateKey}
                        onChange={(e) => {
                          setPrivateKey(e.target.value);
                          setSecretDirty(true);
                        }}
                        placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
                        className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-[11px] text-slate-900 dark:text-slate-100"
                      />
                      <input
                        type="password"
                        value={passphrase}
                        onChange={(e) => {
                          setPassphrase(e.target.value);
                          setSecretDirty(true);
                        }}
                        placeholder="Кодовая фраза (passphrase), если есть"
                        className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                      />
                    </div>
                  )}
                </>
              )}
            </div>
          )}

          {/* FTP / FTPS Options */}
          {protocol === 'ftp' && (
            <div className="rounded-xl bg-slate-50 dark:bg-surface-900/80 border border-slate-200 dark:border-slate-800 p-3.5 space-y-2.5">
              <div className="font-semibold text-slate-700 dark:text-slate-200">
                Параметры FTP / FTPS
              </div>
              <div className="grid grid-cols-2 gap-3 items-center">
                <div>
                  <label className="block text-slate-500 mb-1">Шифрование (TLS)</label>
                  <select
                    value={ftpCfg.tlsMode}
                    onChange={(e) => {
                      const mode = e.target.value as FTPConfig['tlsMode'];
                      setFtpCfg({ ...ftpCfg, tlsMode: mode });
                      if (mode === 'implicit' && port === 21) setPort(990);
                      if (mode !== 'implicit' && port === 990) setPort(21);
                    }}
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100"
                  >
                    <option value="none">Обычный FTP (без TLS)</option>
                    <option value="explicit">FTPS Explicit TLS (STARTTLS)</option>
                    <option value="implicit">FTPS Implicit TLS (порт 990)</option>
                  </select>
                </div>
                {ftpCfg.tlsMode !== 'none' && (
                  <label className="flex items-center gap-2 text-slate-600 dark:text-slate-300 cursor-pointer pt-4">
                    <input
                      type="checkbox"
                      checked={ftpCfg.skipTlsVerify}
                      onChange={(e) =>
                        setFtpCfg({ ...ftpCfg, skipTlsVerify: e.target.checked })
                      }
                    />
                    <span>Разрешать самоподписанный сертификат</span>
                  </label>
                )}
              </div>
            </div>
          )}

          {/* RDP Options */}
          {protocol === 'rdp' && (
            <div className="rounded-xl bg-slate-50 dark:bg-surface-900/80 border border-slate-200 dark:border-slate-800 p-3.5 space-y-3">
              <div className="font-semibold text-slate-700 dark:text-slate-200">
                Параметры RDP (mstsc.exe)
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-slate-500 mb-1">Домен (необязательно)</label>
                  <input
                    type="text"
                    value={rdpCfg.domain}
                    onChange={(e) => setRdpCfg({ ...rdpCfg, domain: e.target.value })}
                    placeholder="CORP"
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                  />
                </div>
                <div>
                  <label className="block text-slate-500 mb-1">RD Gateway (необязательно)</label>
                  <input
                    type="text"
                    value={rdpCfg.gatewayHost}
                    onChange={(e) => setRdpCfg({ ...rdpCfg, gatewayHost: e.target.value })}
                    placeholder="rdgw.example.ru"
                    className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                  />
                </div>
              </div>

              <div className="grid grid-cols-3 gap-2.5 items-end">
                <label className="flex items-center gap-2 text-slate-600 dark:text-slate-300 cursor-pointer pb-1.5">
                  <input
                    type="checkbox"
                    checked={rdpCfg.fullScreen}
                    onChange={(e) => setRdpCfg({ ...rdpCfg, fullScreen: e.target.checked })}
                  />
                  <span>Полный экран</span>
                </label>
                {!rdpCfg.fullScreen && (
                  <>
                    <div>
                      <label className="block text-slate-500 mb-1">Ширина</label>
                      <input
                        type="number"
                        value={rdpCfg.width}
                        onChange={(e) => setRdpCfg({ ...rdpCfg, width: Number(e.target.value) })}
                        className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                      />
                    </div>
                    <div>
                      <label className="block text-slate-500 mb-1">Высота</label>
                      <input
                        type="number"
                        value={rdpCfg.height}
                        onChange={(e) => setRdpCfg({ ...rdpCfg, height: Number(e.target.value) })}
                        className="w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                      />
                    </div>
                  </>
                )}
              </div>

              <div className="grid grid-cols-2 gap-2 text-slate-600 dark:text-slate-300">
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={rdpCfg.redirectClipboard}
                    onChange={(e) =>
                      setRdpCfg({ ...rdpCfg, redirectClipboard: e.target.checked })
                    }
                  />
                  <span>Общий буфер обмена</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={rdpCfg.redirectDrives}
                    onChange={(e) =>
                      setRdpCfg({ ...rdpCfg, redirectDrives: e.target.checked })
                    }
                  />
                  <span>Проброс локальных дисков</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={rdpCfg.redirectSmartCards}
                    onChange={(e) =>
                      setRdpCfg({ ...rdpCfg, redirectSmartCards: e.target.checked })
                    }
                  />
                  <span>Проброс смарт-карт / USB-токенов (Рутокен, JaCarta, ЭЦП)</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={rdpCfg.redirectUsb}
                    onChange={(e) => setRdpCfg({ ...rdpCfg, redirectUsb: e.target.checked })}
                  />
                  <span>Проброс USB-устройств (RemoteFX)</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={rdpCfg.useAllMonitors}
                    onChange={(e) =>
                      setRdpCfg({ ...rdpCfg, useAllMonitors: e.target.checked })
                    }
                  />
                  <span>Все мониторы</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={rdpCfg.enableNla}
                    onChange={(e) => setRdpCfg({ ...rdpCfg, enableNla: e.target.checked })}
                  />
                  <span>Проверка на уровне сети (NLA)</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer col-span-2">
                  <input
                    type="checkbox"
                    checked={rdpCfg.ignoreCertWarning}
                    onChange={(e) =>
                      setRdpCfg({ ...rdpCfg, ignoreCertWarning: e.target.checked })
                    }
                  />
                  <span>Не предупреждать о сертификате удалённого компьютера</span>
                </label>
              </div>
            </div>
          )}

          {/* ProxyJump / SSH Tunnel for SSH, SFTP, VNC, RDP */}
          {(protocol === 'ssh' || protocol === 'sftp' || protocol === 'vnc' || protocol === 'rdp') &&
            sshCandidates.length > 0 && (
              <div>
                <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                  {protocol === 'ssh' || protocol === 'sftp'
                    ? 'Jump-хост (ProxyJump / Bastion)'
                    : 'Подключаться через SSH-туннель (опционально)'}
                </label>
                <select
                  value={jumpConnectionId}
                  onChange={(e) => setJumpConnectionId(e.target.value)}
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
                >
                  <option value="">Прямое подключение</option>
                  {sshCandidates.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name} ({c.username}@{c.host}:{c.port})
                    </option>
                  ))}
                </select>
              </div>
            )}

          {/* Comment / Notes */}
          <div>
            <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
              Комментарий и заметки
            </label>
            <textarea
              rows={4}
              value={comment}
              onChange={(e) => setComment(e.target.value)}
              placeholder="Описание сервера, важные пути, команды перезапуска, контакты и т.д. (доступно для поиска Ctrl+K и в панели заметок сессии)"
              className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-xs text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
            />
          </div>

          {/* Tags, Color, Favorite */}
          <div className="grid grid-cols-12 gap-3 items-end">
            <div className="col-span-6">
              <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                Теги (через запятую)
              </label>
              <input
                type="text"
                value={tagsText}
                onChange={(e) => setTagsText(e.target.value)}
                placeholder="prod, bitrix, db"
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
              />
            </div>

            <div className="col-span-4">
              <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
                Цвет метки
              </label>
              <div className="flex items-center gap-1.5 py-1">
                {COLOR_SWATCHES.map((sw) => (
                  <button
                    key={sw || 'none'}
                    type="button"
                    onClick={() => setColor(sw)}
                    className={`w-5 h-5 rounded-full border transition-transform ${
                      color === sw ? 'scale-110 ring-2 ring-blue-400' : 'border-slate-600'
                    }`}
                    style={{ backgroundColor: sw || 'transparent' }}
                    title={sw ? sw : 'Без цвета'}
                  />
                ))}
              </div>
            </div>

            <div className="col-span-2 flex justify-end">
              <button
                type="button"
                onClick={() => setIsFavorite((v) => !v)}
                className={`flex items-center gap-1 px-2.5 py-2 rounded-xl border transition-colors ${
                  isFavorite
                    ? 'bg-amber-500/15 border-amber-500/40 text-amber-400'
                    : 'border-slate-300 dark:border-slate-700 text-slate-400 hover:text-amber-400'
                }`}
                title="В избранное"
              >
                <Star className={`w-4 h-4 ${isFavorite ? 'fill-amber-400' : ''}`} />
              </button>
            </div>
          </div>

          {error && (
            <div className="rounded-xl bg-red-500/10 border border-red-500/30 px-3 py-2 text-red-400">
              {error}
            </div>
          )}

          {/* Footer actions */}
          <div className="pt-2 flex items-center justify-end gap-2 border-t border-slate-200 dark:border-slate-800">
            <button
              type="button"
              onClick={closeConnectionModal}
              className="px-4 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 font-medium"
            >
              Отмена
            </button>
            <button
              type="submit"
              disabled={saving}
              className="px-5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white font-medium shadow-sm shadow-blue-600/20"
            >
              {saving ? 'Сохранение...' : 'Сохранить'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
