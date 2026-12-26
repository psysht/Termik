import React, { useEffect, useRef, useState } from 'react';
import {
  Activity,
  Globe,
  Pause,
  Play,
  Plus,
  Power,
  Radar,
  RotateCcw,
  Router,
  Search,
  Square,
  Trash2,
  Wrench,
} from 'lucide-react';
import { backend } from '../api/backend';
import { DHCPDiscovery } from './DHCPDiscovery';
import { useTermikStore } from '../store/useTermikStore';
import type { DHCPLease, DNSResult, Protocol, ScanHost, ScanProgress } from '../types/models';

type ToolTab = 'ping' | 'scanner' | 'wol' | 'dns' | 'dhcp';

interface MonitoredHost {
  id: string;
  label: string;
  host: string;
  mode: 'icmp' | 'tcp';
  port: number;
  sent: number;
  ok: number;
  lastAlive: boolean | null;
  lastMs: number;
  totalMs: number;
  lastErr: string;
  history: Array<boolean>; // last 20 samples
}

function guessProtocolFromPorts(ports: number[]): { protocol: Protocol; port: number } {
  if (ports.includes(22)) return { protocol: 'ssh', port: 22 };
  if (ports.includes(3389)) return { protocol: 'rdp', port: 3389 };
  if (ports.includes(5900)) return { protocol: 'vnc', port: 5900 };
  if (ports.includes(443)) return { protocol: 'web', port: 443 };
  if (ports.includes(80)) return { protocol: 'web', port: 80 };
  if (ports.includes(21)) return { protocol: 'ftp', port: 21 };
  return { protocol: 'ssh', port: ports[0] || 22 };
}

export const ToolsView: React.FC = () => {
  const { connections, folders, openConnectionModal, pushToast } = useTermikStore();
  const [activeTab, setActiveTab] = useState<ToolTab>('ping');

  // --- Multi-Ping state ---
  const [hosts, setHosts] = useState<MonitoredHost[]>([]);
  const [newHost, setNewHost] = useState('');
  const [newMode, setNewMode] = useState<'icmp' | 'tcp'>('icmp');
  const [newPort, setNewPort] = useState(22);
  const [intervalSec, setIntervalSec] = useState(2);
  const [pingRunning, setPingRunning] = useState(false);
  const [connectionPickerOpen, setConnectionPickerOpen] = useState(false);
  const [connectionSearch, setConnectionSearch] = useState('');
  const [connectionFolder, setConnectionFolder] = useState('');
  const [selectedConnections, setSelectedConnections] = useState<Set<string>>(new Set());
  const hostsRef = useRef<MonitoredHost[]>([]);
  hostsRef.current = hosts;

  // --- Subnet Scanner state ---
  const [scanSpec, setScanSpec] = useState('192.168.1.0/24');
  const [scanPortsText, setScanPortsText] = useState('22, 80, 443, 3389, 5900, 21');
  const [scanning, setScanning] = useState(false);
  const [scanProgress, setScanProgress] = useState<ScanProgress | null>(null);
  const [scanResults, setScanResults] = useState<ScanHost[]>([]);

  // --- WOL & DNS state ---
  const [wolMac, setWolMac] = useState('');
  const [wolBroadcast, setWolBroadcast] = useState('255.255.255.255');
  const [wolPort, setWolPort] = useState(9);
  const [dnsQuery, setDnsQuery] = useState('');
  const [dnsLoading, setDnsLoading] = useState(false);
  const [dnsResult, setDnsResult] = useState<DNSResult | null>(null);
  const [dhcpLeases, setDhcpLeases] = useState<DHCPLease[] | null>(null);
  const [dhcpLoading, setDhcpLoading] = useState(false);

  // Multi-Ping loop
  useEffect(() => {
    if (!pingRunning) return;
    let cancelled = false;
    let timerId: number | undefined;

    const runRound = async () => {
      const current = hostsRef.current;
      if (cancelled || current.length === 0) return;

      const results = await backend
        .pingTargetsBatch(
          current.map((h) => ({ id: h.id, host: h.host, mode: h.mode, port: h.port }))
        )
        .catch(() => []);

      if (cancelled) return;
      const byId = new Map(results.map((r) => [r.id, r]));
      setHosts((prev) =>
        prev.map((h) => {
          const r = byId.get(h.id);
          if (!r) return h;
          const nextHistory = [...h.history, r.alive].slice(-20);
          return {
            ...h,
            sent: h.sent + 1,
            ok: h.ok + (r.alive ? 1 : 0),
            lastAlive: r.alive,
            lastMs: r.alive ? r.latencyMs : 0,
            totalMs: h.totalMs + (r.alive ? r.latencyMs : 0),
            lastErr: r.error || '',
            history: nextHistory,
          };
        })
      );

      if (!cancelled) {
        timerId = window.setTimeout(() => void runRound(), intervalSec * 1000);
      }
    };

    void runRound();
    return () => {
      cancelled = true;
      window.clearTimeout(timerId);
    };
  }, [pingRunning, intervalSec]);

  // Subnet scan events
  useEffect(() => {
    const offHost = backend.onEvent<ScanHost>('netscan:host', (h) => {
      setScanResults((prev) => {
        if (prev.some((x) => x.ip === h.ip)) return prev;
        return [...prev, h];
      });
    });
    const offProg = backend.onEvent<ScanProgress>('netscan:progress', (p) => {
      setScanProgress(p);
      if (p.done) setScanning(false);
    });
    return () => {
      offHost();
      offProg();
    };
  }, []);

  const addPingHost = (e: React.FormEvent) => {
    e.preventDefault();
    const h = newHost.trim();
    if (!h) return;
    setHosts((prev) => [
      ...prev,
      {
        id: `p-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
        label: h,
        host: h,
        mode: newMode,
        port: Number(newPort) || 22,
        sent: 0,
        ok: 0,
        lastAlive: null,
        lastMs: 0,
        totalMs: 0,
        lastErr: '',
        history: [],
      },
    ]);
    setNewHost('');
  };

  const visibleConnections = connections.filter((c) => {
    const folder = folders.find((f) => f.id === c.folderId)?.name || '';
    const q = connectionSearch.trim().toLocaleLowerCase();
    return c.protocol !== 'serial' && Boolean(c.host.trim()) && (!connectionFolder || c.folderId === connectionFolder) &&
      [c.name, c.host, folder].some((value) => value.toLocaleLowerCase().includes(q));
  });

  const importConnectionsToPing = () => {
    const filtered = connections.filter((c) => selectedConnections.has(c.id) && c.protocol !== 'serial' && c.host.trim());
    if (filtered.length === 0) {
      pushToast('В выбранном источнике нет сетевых подключений', 'info');
      return;
    }
    const existingKeys = new Set(hosts.map((h) => `${h.host}:${h.port}:${h.mode}`));
    const toAdd: MonitoredHost[] = [];
    for (const c of filtered) {
      let port = c.port || ({ rdp: 3389, web: 443, vnc: 5900, ftp: 21, ssh: 22, sftp: 22 } as Partial<Record<Protocol, number>>)[c.protocol] || 22;
      if (c.host.includes('://')) {
        try {
          const url = new URL(c.host);
          port = Number(url.port) || (url.protocol === 'https:' ? 443 : url.protocol === 'http:' ? 80 : port);
        } catch { /* The backend reports invalid addresses during the check. */ }
      }
      const key = `${c.host}:${port}:tcp`;
      if (existingKeys.has(key)) continue;
      existingKeys.add(key);
      toAdd.push({
        id: `p-${c.id}-${Date.now()}`,
        label: c.name,
        host: c.host,
        mode: 'tcp',
        port,
        sent: 0,
        ok: 0,
        lastAlive: null,
        lastMs: 0,
        totalMs: 0,
        lastErr: '',
        history: [],
      });
    }
    if (toAdd.length > 0) {
      setHosts((prev) => [...prev, ...toAdd]);
      pushToast(`Добавлено хостов в монитор: ${toAdd.length}`, 'success');
    } else {
      pushToast('Выбранные подключения уже добавлены', 'info');
    }
    setConnectionPickerOpen(false);
    setSelectedConnections(new Set());
  };

  const resetPingStats = () => {
    setHosts((prev) =>
      prev.map((h) => ({
        ...h,
        sent: 0,
        ok: 0,
        lastAlive: null,
        lastMs: 0,
        totalMs: 0,
        lastErr: '',
        history: [],
      }))
    );
  };

  const handleStartScan = async (e: React.FormEvent) => {
    e.preventDefault();
    const tokens = scanPortsText.trim() ? scanPortsText.trim().split(/[,\s]+/) : [];
    const ports = tokens.map(Number);
    if (ports.some((n) => !Number.isInteger(n) || n < 1 || n > 65535)) {
      pushToast('Укажите TCP-порты числами от 1 до 65535 через запятую', 'error');
      return;
    }
    setScanResults([]);
    setScanProgress(null);
    setScanning(true);
    try {
      await backend.startSubnetScan(scanSpec.trim(), ports);
    } catch (err) {
      setScanning(false);
      pushToast(String(err), 'error');
    }
  };

  const handleStopScan = async () => {
    await backend.cancelSubnetScan();
    setScanning(false);
  };

  const handleSendWOL = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await backend.sendWOL(wolMac, wolBroadcast, Number(wolPort) || 9);
      pushToast(`Magic Packet отправлен на ${wolMac}`, 'success');
    } catch (err) {
      pushToast(String(err), 'error');
    }
  };

  const handleLookupDNS = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!dnsQuery.trim()) return;
    setDnsResult(null);
    setDnsLoading(true);
    try {
      const res = await backend.lookupDNS(dnsQuery.trim());
      setDnsResult(res);
    } catch (err) {
      pushToast(String(err), 'error');
    } finally {
      setDnsLoading(false);
    }
  };

  const loadDHCPLeases = async () => {
    setDhcpLoading(true);
    try { setDhcpLeases(await backend.localDHCPLeases()); }
    catch (err) { pushToast(String(err), 'error'); }
    finally { setDhcpLoading(false); }
  };

  const scanPct =
    scanProgress && scanProgress.total > 0
      ? Math.min(100, Math.round((scanProgress.scanned / scanProgress.total) * 100))
      : 0;

  return (
    <div className="h-full w-full flex flex-col bg-slate-50 dark:bg-surface-900 overflow-hidden">
      {/* Header + Sub-tabs */}
      <div className="px-6 py-4 flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 dark:border-slate-800">
        <div className="flex items-center gap-2.5">
          <div className="w-9 h-9 rounded-xl bg-blue-600/15 border border-blue-500/30 flex items-center justify-center text-blue-400">
            <Wrench className="w-5 h-5" />
          </div>
          <div>
            <h1 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
              Сетевые инструменты
            </h1>
            <p className="text-xs text-slate-500 dark:text-slate-400">
              Мульти-пинг, сканер IP-адресов и портов, Wake-on-LAN и DNS-проверка
            </p>
          </div>
        </div>

        <div className="flex items-center gap-1 bg-slate-200/70 dark:bg-surface-850 p-1 rounded-xl border border-slate-300/60 dark:border-slate-800 text-xs">
          {[
            { id: 'ping' as ToolTab, label: 'Мульти-пинг', icon: Activity },
            { id: 'scanner' as ToolTab, label: 'Сканер IP и портов', icon: Radar },
            { id: 'wol' as ToolTab, label: 'Wake-on-LAN', icon: Power },
            { id: 'dns' as ToolTab, label: 'DNS', icon: Globe },
            { id: 'dhcp' as ToolTab, label: 'DHCP', icon: Router },
          ].map((t) => {
            const Icon = t.icon;
            return (
              <button
                key={t.id}
                onClick={() => setActiveTab(t.id)}
                className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg font-medium transition-colors ${
                  activeTab === t.id
                    ? 'bg-white dark:bg-surface-800 text-blue-500 dark:text-blue-400 shadow-xs'
                    : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'
                }`}
              >
                <Icon className="w-3.5 h-3.5" />
                <span>{t.label}</span>
              </button>
            );
          })}
        </div>
      </div>

      {/* Tab 1: Multi-Ping */}
      {activeTab === 'ping' && (
        <div className="flex-1 flex flex-col min-h-0 p-6 space-y-4 text-xs">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <form onSubmit={addPingHost} className="flex flex-wrap items-center gap-2">
              <input
                type="text"
                value={newHost}
                onChange={(e) => setNewHost(e.target.value)}
                placeholder="IP или домен (напр. 8.8.8.8)"
                className="w-52 rounded-xl bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-1.5 font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
              />
              <select
                value={newMode}
                onChange={(e) => setNewMode(e.target.value as 'icmp' | 'tcp')}
                className="rounded-xl bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100"
              >
                <option value="icmp">ICMP Ping</option>
                <option value="tcp">TCP порт</option>
              </select>
              {newMode === 'tcp' && (
                <input
                  type="number"
                  value={newPort}
                  onChange={(e) => setNewPort(Number(e.target.value))}
                  className="w-20 rounded-xl bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 font-mono text-slate-900 dark:text-slate-100"
                  placeholder="22"
                />
              )}
              <button
                type="submit"
                className="flex items-center gap-1 px-3 py-1.5 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
              >
                <Plus className="w-3.5 h-3.5" />
                <span>Добавить</span>
              </button>
            </form>

            <div className="flex flex-wrap items-center gap-2">
              <button type="button" onClick={() => setConnectionPickerOpen(true)} className="rounded-xl bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-700 dark:text-slate-200">Выбрать из подключений</button>

              <select
                value={intervalSec}
                onChange={(e) => setIntervalSec(Number(e.target.value))}
                className="rounded-xl bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-700 dark:text-slate-200"
                title="Интервал опроса"
              >
                <option value={1}>Каждую 1 с</option>
                <option value={2}>Каждые 2 с</option>
                <option value={5}>Каждые 5 с</option>
                <option value={10}>Каждые 10 с</option>
              </select>

              <button
                onClick={() => setPingRunning((v) => !v)}
                disabled={hosts.length === 0}
                className={`flex items-center gap-1.5 px-3.5 py-1.5 rounded-xl font-medium disabled:opacity-40 ${
                  pingRunning
                    ? 'bg-amber-500/20 text-amber-400 border border-amber-500/40'
                    : 'bg-emerald-600 hover:bg-emerald-500 text-white'
                }`}
              >
                {pingRunning ? (
                  <>
                    <Pause className="w-3.5 h-3.5" />
                    <span>Пауза</span>
                  </>
                ) : (
                  <>
                    <Play className="w-3.5 h-3.5 fill-current" />
                    <span>Старт</span>
                  </>
                )}
              </button>

              <button
                onClick={resetPingStats}
                className="p-1.5 rounded-xl bg-slate-200 dark:bg-slate-800 text-slate-500 hover:text-slate-200"
                title="Сбросить статистику"
              >
                <RotateCcw className="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          <div className="flex-1 overflow-y-auto rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800">
            {hosts.length === 0 ? (
              <div className="h-full flex flex-col items-center justify-center p-8 text-center text-slate-500">
                <Activity className="w-8 h-8 mb-2 opacity-40" />
                <div>Добавьте хосты вручную или выберите их из подключений, затем нажмите «Старт».</div>
              </div>
            ) : (
              <table className="w-full text-left border-collapse">
                <thead>
                  <tr className="border-b border-slate-200 dark:border-slate-800 text-[10px] uppercase tracking-wider text-slate-500">
                    <th className="py-2.5 px-4">Хост</th>
                    <th className="py-2.5 px-3">Режим</th>
                    <th className="py-2.5 px-3">Статус</th>
                    <th className="py-2.5 px-3 text-right">Текущий</th>
                    <th className="py-2.5 px-3 text-right">Средний</th>
                    <th className="py-2.5 px-3 text-right">Потери</th>
                    <th className="py-2.5 px-3">История (20)</th>
                    <th className="py-2.5 px-3 text-right"></th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-200/70 dark:divide-slate-800/70">
                  {hosts.map((h) => {
                    const avg = h.ok > 0 ? Math.round(h.totalMs / h.ok) : 0;
                    const loss = h.sent > 0 ? Math.round(((h.sent - h.ok) / h.sent) * 100) : 0;
                    return (
                      <tr key={h.id} className="hover:bg-slate-100/60 dark:hover:bg-slate-800/40">
                        <td className="py-2.5 px-4">
                          <div className="font-semibold text-slate-800 dark:text-slate-100">
                            {h.label}
                          </div>
                          {h.label !== h.host && (
                            <div className="text-[10px] font-mono text-slate-500">{h.host}</div>
                          )}
                        </td>
                        <td className="py-2.5 px-3 font-mono text-[11px] text-slate-400">
                          {h.mode === 'icmp' ? 'ICMP' : `TCP:${h.port}`}
                        </td>
                        <td className="py-2.5 px-3">
                          {h.lastAlive === null ? (
                            <span className="text-slate-500">—</span>
                          ) : h.lastAlive ? (
                            <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-400 font-medium text-[11px]">
                              <span className="w-1.5 h-1.5 rounded-full bg-emerald-400" />
                              Онлайн
                            </span>
                          ) : (
                            <span
                              className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-red-500/15 text-red-400 font-medium text-[11px]"
                              title={h.lastErr}
                            >
                              <span className="w-1.5 h-1.5 rounded-full bg-red-400" />
                              Нет ответа
                            </span>
                          )}
                        </td>
                        <td className="py-2.5 px-3 text-right font-mono text-slate-700 dark:text-slate-200">
                          {h.lastAlive ? `${h.lastMs} мс` : '—'}
                        </td>
                        <td className="py-2.5 px-3 text-right font-mono text-slate-500">
                          {avg > 0 ? `${avg} мс` : '—'}
                        </td>
                        <td
                          className={`py-2.5 px-3 text-right font-mono ${
                            loss > 0 ? 'text-red-400' : 'text-emerald-400'
                          }`}
                        >
                          {h.sent > 0 ? `${loss}%` : '—'}
                        </td>
                        <td className="py-2.5 px-3">
                          <div className="flex items-center gap-0.5">
                            {h.history.map((ok, i) => (
                              <span
                                key={i}
                                className={`w-1.5 h-4 rounded-xs ${
                                  ok ? 'bg-emerald-500/80' : 'bg-red-500/80'
                                }`}
                              />
                            ))}
                          </div>
                        </td>
                        <td className="py-2.5 px-3 text-right">
                          <button
                            onClick={() => setHosts((prev) => prev.filter((x) => x.id !== h.id))}
                            className="p-1 rounded text-slate-400 hover:text-red-400 hover:bg-red-500/15"
                          >
                            <Trash2 className="w-3.5 h-3.5" />
                          </button>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            )}
          </div>
        </div>
      )}

      {/* Tab 2: Subnet IP & Port Scanner */}
      {activeTab === 'scanner' && (
        <div className="flex-1 flex flex-col min-h-0 p-6 space-y-4 text-xs">
          <form onSubmit={handleStartScan} className="flex flex-wrap items-end gap-3">
            <div>
              <label className="block font-medium text-slate-500 mb-1">
                Подсеть CIDR или диапазон IP (до 1024 адресов)
              </label>
              <input
                type="text"
                value={scanSpec}
                onChange={(e) => setScanSpec(e.target.value)}
                placeholder="192.168.1.0/24 или 192.168.1.1-50"
                className="w-64 rounded-xl bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
              />
            </div>

            <div className="flex-1 min-w-[220px]">
              <label className="block font-medium text-slate-500 mb-1">
                Проверяемые TCP-порты (через запятую)
              </label>
              <input
                type="text"
                value={scanPortsText}
                onChange={(e) => setScanPortsText(e.target.value)}
                className="w-full rounded-xl bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
              />
            </div>

            {scanning ? (
              <button
                type="button"
                onClick={() => void handleStopScan()}
                className="flex items-center gap-1.5 px-4 py-2 rounded-xl bg-red-500/20 hover:bg-red-500/30 text-red-400 border border-red-500/40 font-medium"
              >
                <Square className="w-3.5 h-3.5 fill-current" />
                <span>Остановить</span>
              </button>
            ) : (
              <button
                type="submit"
                className="flex items-center gap-1.5 px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
              >
                <Radar className="w-4 h-4" />
                <span>Сканировать</span>
              </button>
            )}
          </form>

          <p className="text-slate-500">Проверяются только указанные TCP-порты. Если поле пустое: 22, 80, 443, 3389, 5900, 21. Хосты без ответа на эти порты не отображаются.</p>

          {scanProgress && (
            <div className="space-y-1">
              <div className="flex items-center justify-between text-[11px] text-slate-400">
                <span>
                  Проверено: {scanProgress.scanned} / {scanProgress.total} • Найдено хостов:{' '}
                  <b className="text-emerald-400">{scanProgress.found}</b>
                </span>
                <span className="font-mono">{scanPct}%</span>
              </div>
              <div className="w-full h-1.5 rounded-full bg-slate-200 dark:bg-slate-800 overflow-hidden">
                <div
                  className="h-full bg-blue-500 transition-all"
                  style={{ width: `${scanPct}%` }}
                />
              </div>
            </div>
          )}

          <div className="flex-1 overflow-y-auto rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800">
            {scanResults.length === 0 ? (
              <div className="h-full flex flex-col items-center justify-center p-8 text-center text-slate-500">
                <Radar className={`w-8 h-8 mb-2 opacity-40 ${scanning ? 'animate-spin' : ''}`} />
                <div>
                  {scanning
                    ? 'Идёт сканирование сети...'
                    : 'Укажите подсеть и порты, чтобы найти хосты с отвечающими TCP-портами.'}
                </div>
              </div>
            ) : (
              <table className="w-full text-left border-collapse">
                <thead>
                  <tr className="border-b border-slate-200 dark:border-slate-800 text-[10px] uppercase tracking-wider text-slate-500">
                    <th className="py-2.5 px-4">IP-адрес</th>
                    <th className="py-2.5 px-3">Имя хоста (PTR)</th>
                    <th className="py-2.5 px-3">Открытые порты</th>
                    <th className="py-2.5 px-3 text-right">Отклик</th>
                    <th className="py-2.5 px-4 text-right">Действие</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-200/70 dark:divide-slate-800/70">
                  {scanResults.map((h) => {
                    const guessed = guessProtocolFromPorts(h.openPorts);
                    return (
                      <tr key={h.ip} className="hover:bg-slate-100/60 dark:hover:bg-slate-800/40">
                        <td className="py-2.5 px-4 font-mono font-semibold text-slate-900 dark:text-slate-100">
                          {h.ip}
                        </td>
                        <td className="py-2.5 px-3 text-slate-500 dark:text-slate-400">
                          {h.hostname || '—'}
                        </td>
                        <td className="py-2.5 px-3">
                          <div className="flex flex-wrap gap-1">
                            {h.openPorts.map((p) => (
                              <span
                                key={p}
                                className="px-1.5 py-0.5 rounded bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 font-mono text-[10px]"
                              >
                                {p}
                              </span>
                            ))}
                          </div>
                        </td>
                        <td className="py-2.5 px-3 text-right font-mono text-slate-500">
                          {h.latencyMs} мс
                        </td>
                        <td className="py-2.5 px-4 text-right">
                          <button
                            onClick={() =>
                              openConnectionModal(null, '', {
                                name: h.hostname || h.ip,
                                host:
                                  guessed.protocol === 'web'
                                    ? `${guessed.port === 443 ? 'https' : 'http'}://${h.ip}`
                                    : h.ip,
                                port: guessed.port,
                                protocol: guessed.protocol,
                              })
                            }
                            className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-blue-600/15 hover:bg-blue-600/25 text-blue-400 font-medium"
                          >
                            <Plus className="w-3 h-3" />
                            <span>В подключения</span>
                          </button>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            )}
          </div>
        </div>
      )}

      {activeTab === 'wol' && (
        <div className="flex-1 overflow-y-auto p-6 text-xs">
          {/* Wake-on-LAN */}
          <form
            onSubmit={handleSendWOL}
            className="max-w-2xl rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 p-5 space-y-3.5 h-fit"
          >
            <div className="flex items-center gap-2 font-semibold text-sm text-slate-900 dark:text-slate-100">
              <Power className="w-4 h-4 text-emerald-400" />
              <span>Wake-on-LAN (Magic Packet)</span>
            </div>
            <p className="text-slate-500">
              Отправляет широковещательный UDP-пакет пробуждения для удалённого включения ПК или сервера в локальной сети.
            </p>
            <div>
              <label className="block font-medium text-slate-500 mb-1">MAC-адрес *</label>
              <input
                type="text"
                value={wolMac}
                onChange={(e) => setWolMac(e.target.value)}
                placeholder="AA:BB:CC:DD:EE:FF"
                className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
              />
            </div>
            <div className="grid grid-cols-3 gap-2.5">
              <div className="col-span-2">
                <label className="block font-medium text-slate-500 mb-1">Broadcast IP</label>
                <input
                  type="text"
                  value={wolBroadcast}
                  onChange={(e) => setWolBroadcast(e.target.value)}
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                />
              </div>
              <div>
                <label className="block font-medium text-slate-500 mb-1">Порт</label>
                <input
                  type="number"
                  value={wolPort}
                  onChange={(e) => setWolPort(Number(e.target.value))}
                  className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
                />
              </div>
            </div>
            <button
              type="submit"
              className="px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-medium"
            >
              Отправить Magic Packet
            </button>
          </form>

        </div>
      )}

      {activeTab === 'dns' && (
        <div className="flex-1 overflow-y-auto p-6 text-xs">
          <div className="max-w-2xl rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 p-5 space-y-3.5 h-fit">
            <div className="flex items-center gap-2 font-semibold text-sm text-slate-900 dark:text-slate-100">
              <Globe className="w-4 h-4 text-blue-400" />
              <span>DNS-запрос</span>
            </div>
            <p className="text-slate-500">Показывает IP-адреса и DNS-записи домена, либо имя (PTR) по IP-адресу. Используются DNS-настройки этого компьютера.</p>
            <form onSubmit={handleLookupDNS} className="flex gap-2">
              <input
                type="text"
                value={dnsQuery}
                onChange={(e) => setDnsQuery(e.target.value)}
                placeholder="example.ru или 8.8.8.8"
                className="flex-1 rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 font-mono text-slate-900 dark:text-slate-100"
              />
              <button
                type="submit"
                disabled={dnsLoading}
                className="flex items-center gap-1.5 px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white font-medium"
              >
                <Search className="w-3.5 h-3.5" />
                <span>Проверить</span>
              </button>
            </form>

            {dnsResult && (
              <div className="rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-3.5 font-mono text-[11px] space-y-2">
                {!dnsResult.addresses.length && !dnsResult.cname && !dnsResult.ptr.length && !dnsResult.mx.length && !dnsResult.ns.length && !dnsResult.txt.length && <p className="font-sans text-slate-500">Записи не получены. Проверьте адрес и доступность DNS-сервера.</p>}
                {dnsResult.addresses.length > 0 && (
                  <div>
                    <span className="text-slate-500">A / AAAA: </span>
                    <span className="text-emerald-400">{dnsResult.addresses.join(', ')}</span>
                  </div>
                )}
                {dnsResult.cname && (
                  <div>
                    <span className="text-slate-500">CNAME: </span>
                    <span className="text-blue-400">{dnsResult.cname}</span>
                  </div>
                )}
                {dnsResult.ptr.length > 0 && (
                  <div>
                    <span className="text-slate-500">PTR: </span>
                    <span className="text-blue-400">{dnsResult.ptr.join(', ')}</span>
                  </div>
                )}
                {dnsResult.mx.length > 0 && (
                  <div>
                    <span className="text-slate-500">MX: </span>
                    <div className="text-slate-300 pl-2">{dnsResult.mx.join('\n')}</div>
                  </div>
                )}
                {dnsResult.ns.length > 0 && (
                  <div>
                    <span className="text-slate-500">NS: </span>
                    <span className="text-slate-300">{dnsResult.ns.join(', ')}</span>
                  </div>
                )}
                {dnsResult.txt.length > 0 && (
                  <div>
                    <span className="text-slate-500">TXT: </span>
                    <div className="text-slate-400 pl-2 break-all space-y-0.5">
                      {dnsResult.txt.map((line, i) => (
                        <div key={i}>{line}</div>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            )}
          </div>
        </div>
      )}
      {activeTab === 'dhcp' && (
        <div className="flex-1 overflow-y-auto p-6 text-xs">
          <div className="max-w-3xl rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 p-5 space-y-3.5">
            <h2 className="flex items-center gap-2 font-semibold text-sm text-slate-900 dark:text-slate-100"><Router className="w-4 h-4 text-blue-400" /> DHCP на этом компьютере</h2>
            <p className="text-slate-500">Показывает сервер, выдавший адрес каждому сетевому адаптеру Windows. Это не поиск всех DHCP-серверов в сети.</p>
            <button type="button" disabled={dhcpLoading} onClick={() => void loadDHCPLeases()} className="px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white font-medium">{dhcpLoading ? 'Получение данных…' : 'Показать DHCP-серверы адаптеров'}</button>
            {dhcpLeases && (dhcpLeases.length ? <div className="divide-y divide-slate-200 dark:divide-slate-700">{dhcpLeases.map((lease, i) => <div key={`${lease.interface}-${i}`} className="py-3 space-y-1"><p className="font-medium text-slate-900 dark:text-slate-100">{lease.interface}</p><p className="text-slate-500">DHCP-сервер: <span className="font-mono text-slate-800 dark:text-slate-200">{lease.server}</span></p><p className="text-slate-500">Адреса адаптера: <span className="font-mono text-slate-800 dark:text-slate-200">{lease.addresses.join(', ') || '—'}</span></p></div>)}</div> : <p className="text-slate-500">DHCP-серверы для активных адаптеров не указаны.</p>)}
          </div>
          <DHCPDiscovery />
        </div>
      )}
      {connectionPickerOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4" role="dialog" aria-modal="true" aria-label="Выбрать подключения для мульти-пинга">
          <div className="w-full max-w-xl rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-700 p-5 text-xs space-y-3 shadow-xl">
            <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">Выбрать подключения для мульти-пинга</h2>
            <p className="text-slate-500">Выбранные подключения проверяются напрямую по TCP-порту, без SSH-туннеля.</p>
            <div className="flex gap-2">
              <input autoFocus type="search" value={connectionSearch} onChange={(e) => setConnectionSearch(e.target.value)} placeholder="Название, адрес или папка" className="flex-1 min-w-0 rounded-lg bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100" />
              <select value={connectionFolder} onChange={(e) => setConnectionFolder(e.target.value)} className="max-w-48 rounded-lg bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-2 py-2 text-slate-900 dark:text-slate-100"><option value="">Все папки</option>{folders.map((f) => <option key={f.id} value={f.id}>{f.name}</option>)}</select>
            </div>
            <div className="flex gap-3 text-blue-500"><button type="button" onClick={() => setSelectedConnections((prev) => new Set([...prev, ...visibleConnections.map((c) => c.id)]))}>Выбрать показанные</button><button type="button" onClick={() => setSelectedConnections(new Set())}>Снять выбор</button></div>
            <div className="max-h-64 overflow-y-auto rounded-lg border border-slate-200 dark:border-slate-700 divide-y divide-slate-200 dark:divide-slate-700">
              {visibleConnections.length === 0 && <p className="p-3 text-slate-500">Подходящих подключений нет.</p>}
              {visibleConnections.map((c) => <label key={c.id} className="flex items-center gap-3 p-3 text-slate-800 dark:text-slate-100"><input type="checkbox" checked={selectedConnections.has(c.id)} onChange={(e) => setSelectedConnections((prev) => { const next = new Set(prev); if (e.target.checked) next.add(c.id); else next.delete(c.id); return next; })} /><span className="min-w-0"><span className="block font-medium truncate">{c.name}</span><span className="block text-slate-500 truncate">{c.host} · {folders.find((f) => f.id === c.folderId)?.name || 'Без папки'} · {c.protocol.toUpperCase()}</span></span></label>)}
            </div>
            <div className="flex items-center justify-between"><span className="text-slate-500">Выбрано: {selectedConnections.size}</span><div className="flex gap-2"><button type="button" onClick={() => setConnectionPickerOpen(false)} className="px-3 py-2 rounded-lg bg-slate-200 dark:bg-slate-700">Отмена</button><button type="button" disabled={selectedConnections.size === 0} onClick={importConnectionsToPing} className="px-3 py-2 rounded-lg bg-blue-600 text-white disabled:opacity-40">Добавить выбранные</button></div></div>
          </div>
        </div>
      )}
    </div>
  );
};
