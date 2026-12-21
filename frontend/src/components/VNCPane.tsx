import React, { useEffect, useRef, useState } from 'react';
import RFB from '@novnc/novnc';
import { Eye, EyeOff, Keyboard, Maximize2, Minimize2, RefreshCw } from 'lucide-react';
import { useTermikStore } from '../store/useTermikStore';
import type { SessionTab } from '../types/models';

interface Props {
  tab: SessionTab;
  isActive: boolean;
}

export const VNCPane: React.FC<Props> = ({ tab, isActive }) => {
  const { reconnectTab, pushToast } = useTermikStore();
  const containerRef = useRef<HTMLDivElement | null>(null);
  const rfbRef = useRef<RFB | null>(null);

  const [scaleViewport, setScaleViewport] = useState(true);
  const [viewOnly, setViewOnly] = useState(false);
  const [vncState, setVncState] = useState<'connecting' | 'connected' | 'disconnected'>('connecting');
  const [vncMsg, setVncMsg] = useState('Подключение к VNC...');

  useEffect(() => {
    const el = containerRef.current;
    if (!el || !tab.vncWsUrl) return;

    setVncState('connecting');
    setVncMsg(`Подключение к ${tab.host}:${tab.port}...`);

    const rfb = new RFB(el, tab.vncWsUrl, {
      credentials: { password: tab.vncPassword || '' },
      shared: true,
    });
    rfb.scaleViewport = scaleViewport;
    rfb.viewOnly = viewOnly;
    rfb.background = '#0a0c10';
    rfb.focusOnClick = true;
    rfbRef.current = rfb;

    const onConnect = () => {
      setVncState('connected');
      setVncMsg('Подключено');
    };
    const onDisconnect = (e: CustomEvent<{ clean?: boolean }>) => {
      setVncState('disconnected');
      setVncMsg(e.detail?.clean ? 'VNC-сессия завершена' : 'Соединение VNC разорвано');
    };
    const onCredsRequired = () => {
      const pwd = window.prompt(`Введите VNC-пароль для ${tab.title}:`);
      if (pwd !== null) {
        rfb.sendCredentials({ password: pwd });
      } else {
        rfb.disconnect();
      }
    };
    const onClipboard = (e: CustomEvent<{ text?: string }>) => {
      if (e.detail?.text) {
        void navigator.clipboard.writeText(e.detail.text).catch(() => {});
      }
    };

    rfb.addEventListener('connect', onConnect);
    rfb.addEventListener('disconnect', onDisconnect);
    rfb.addEventListener('credentialsrequired', onCredsRequired);
    rfb.addEventListener('clipboard', onClipboard);

    return () => {
      rfb.removeEventListener('connect', onConnect);
      rfb.removeEventListener('disconnect', onDisconnect);
      rfb.removeEventListener('credentialsrequired', onCredsRequired);
      rfb.removeEventListener('clipboard', onClipboard);
      try {
        rfb.disconnect();
      } catch {
        // ignore
      }
      rfbRef.current = null;
    };
  }, [tab.vncWsUrl, tab.vncPassword, tab.host, tab.port, tab.title]);

  useEffect(() => {
    if (rfbRef.current) rfbRef.current.scaleViewport = scaleViewport;
  }, [scaleViewport]);

  useEffect(() => {
    if (rfbRef.current) rfbRef.current.viewOnly = viewOnly;
  }, [viewOnly]);

  const handleSendCAD = () => {
    rfbRef.current?.sendCtrlAltDel();
    pushToast('Отправлено Ctrl+Alt+Del', 'info');
  };

  return (
    <div className={`h-full w-full flex flex-col bg-surface-950 ${isActive ? 'flex' : 'hidden'}`}>
      {/* VNC toolbar */}
      <div className="px-3 py-1.5 flex items-center justify-between gap-2 bg-slate-100 dark:bg-surface-850 border-b border-slate-200 dark:border-slate-800 text-xs select-none">
        <div className="flex items-center gap-2 text-slate-500 dark:text-slate-400">
          <span
            className={`w-2 h-2 rounded-full ${
              vncState === 'connected'
                ? 'bg-emerald-400'
                : vncState === 'connecting'
                ? 'bg-amber-400 animate-pulse'
                : 'bg-red-500'
            }`}
          />
          <span>{vncMsg}</span>
        </div>

        <div className="flex items-center gap-1.5">
          <button
            onClick={() => setScaleViewport((v) => !v)}
            className={`flex items-center gap-1 px-2 py-1 rounded-lg transition-colors ${
              scaleViewport
                ? 'bg-blue-600/20 text-blue-400 border border-blue-500/30'
                : 'text-slate-500 hover:bg-slate-200 dark:hover:bg-slate-800'
            }`}
            title="Переключить масштабирование"
          >
            {scaleViewport ? <Minimize2 className="w-3.5 h-3.5" /> : <Maximize2 className="w-3.5 h-3.5" />}
            <span>{scaleViewport ? 'Вписать' : '1:1'}</span>
          </button>

          <button
            onClick={() => setViewOnly((v) => !v)}
            className={`flex items-center gap-1 px-2 py-1 rounded-lg transition-colors ${
              viewOnly
                ? 'bg-amber-500/20 text-amber-400 border border-amber-500/30'
                : 'text-slate-500 hover:bg-slate-200 dark:hover:bg-slate-800'
            }`}
            title="Режим только просмотра"
          >
            {viewOnly ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
            <span>Только просмотр</span>
          </button>

          <button
            onClick={handleSendCAD}
            disabled={vncState !== 'connected'}
            className="flex items-center gap-1 px-2 py-1 rounded-lg text-slate-500 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800 disabled:opacity-40"
            title="Отправить Ctrl+Alt+Del"
          >
            <Keyboard className="w-3.5 h-3.5" />
            <span>Ctrl+Alt+Del</span>
          </button>

          <button
            onClick={() => void reconnectTab(tab.id)}
            className="flex items-center gap-1 px-2 py-1 rounded-lg text-slate-500 hover:text-slate-200 hover:bg-slate-200 dark:hover:bg-slate-800"
            title="Переподключить VNC"
          >
            <RefreshCw className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      {tab.status === 'error' ? (
        <div className="flex-1 flex flex-col items-center justify-center p-6 text-center text-xs text-red-400 gap-3">
          <div>{tab.statusMessage}</div>
          <button
            onClick={() => void reconnectTab(tab.id)}
            className="px-4 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-slate-100"
          >
            Повторить подключение
          </button>
        </div>
      ) : (
        <div ref={containerRef} className="flex-1 w-full h-full overflow-auto bg-surface-950" />
      )}
    </div>
  );
};
