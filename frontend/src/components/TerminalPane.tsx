import React, { useEffect, useRef, useState } from 'react';
import { Terminal, ITheme } from '@xterm/xterm';
import { FitAddon } from '@xterm/addon-fit';
import { SearchAddon } from '@xterm/addon-search';
import { WebLinksAddon } from '@xterm/addon-web-links';
import { WebglAddon } from '@xterm/addon-webgl';
import '@xterm/xterm/css/xterm.css';
import { RefreshCw, Search, X } from 'lucide-react';

import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';
import type { SessionTab, TerminalDataEvent } from '../types/models';
import { FileManagerPane } from './FileManagerPane';

const TERMINAL_THEMES: Record<string, ITheme> = {
  oneDark: {
    background: '#0f1117',
    foreground: '#e2e8f0',
    cursor: '#60a5fa',
    selectionBackground: 'rgba(96, 165, 250, 0.30)',
    black: '#1e222a',
    red: '#ef4444',
    green: '#22c55e',
    yellow: '#eab308',
    blue: '#3b82f6',
    magenta: '#c084fc',
    cyan: '#22d3ee',
    white: '#e2e8f0',
    brightBlack: '#64748b',
    brightRed: '#f87171',
    brightGreen: '#4ade80',
    brightYellow: '#facc15',
    brightBlue: '#60a5fa',
    brightMagenta: '#d8b4fe',
    brightCyan: '#67e8f9',
    brightWhite: '#f8fafc',
  },
  dracula: {
    background: '#191a21',
    foreground: '#f8f8f2',
    cursor: '#ff79c6',
    selectionBackground: 'rgba(189, 147, 249, 0.35)',
    black: '#21222c',
    red: '#ff5555',
    green: '#50fa7b',
    yellow: '#f1fa8c',
    blue: '#bd93f9',
    magenta: '#ff79c6',
    cyan: '#8be9fd',
    white: '#f8f8f2',
  },
  nord: {
    background: '#1c212b',
    foreground: '#d8dee9',
    cursor: '#88c0d0',
    selectionBackground: 'rgba(136, 192, 208, 0.30)',
    black: '#3b4252',
    red: '#bf616a',
    green: '#a3be8c',
    yellow: '#ebcb8b',
    blue: '#81a1c1',
    magenta: '#b48ead',
    cyan: '#88c0d0',
    white: '#e5e9f0',
  },
  light: {
    background: '#ffffff',
    foreground: '#1e293b',
    cursor: '#2563eb',
    selectionBackground: 'rgba(37, 99, 235, 0.22)',
    black: '#0f172a',
    red: '#dc2626',
    green: '#16a34a',
    yellow: '#ca8a04',
    blue: '#2563eb',
    magenta: '#9333ea',
    cyan: '#0891b2',
    white: '#f1f5f9',
  },
};

function base64ToUint8Array(b64: string): Uint8Array {
  const bin = atob(b64);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) {
    bytes[i] = bin.charCodeAt(i);
  }
  return bytes;
}

interface Props {
  tab: SessionTab;
  isActive: boolean;
  splitMode?: boolean;
  isFocused?: boolean;
  onFocusPane?: () => void;
}

export const TerminalPane: React.FC<Props> = ({
  tab,
  isActive,
  splitMode = false,
  isFocused = true,
  onFocusPane,
}) => {
  const {
    settings,
    resolvedTheme,
    reconnectTab,
    closeTab,
    multiExecEnabled,
    multiExecTabIds,
    toggleMultiExecTab,
  } = useTermikStore();

  const effectiveTermTheme =
    settings.terminalTheme === 'auto'
      ? resolvedTheme === 'light'
        ? TERMINAL_THEMES.light
        : TERMINAL_THEMES.oneDark
      : TERMINAL_THEMES[settings.terminalTheme] || TERMINAL_THEMES.oneDark;
  const containerRef = useRef<HTMLDivElement | null>(null);
  const termRef = useRef<Terminal | null>(null);
  const fitRef = useRef<FitAddon | null>(null);
  const searchRef = useRef<SearchAddon | null>(null);
  const sessionIdRef = useRef<string>(tab.sessionId);
  const protocolRef = useRef(tab.protocol);

  const [findOpen, setFindOpen] = useState(false);
  const [findQuery, setFindQuery] = useState('');

  sessionIdRef.current = tab.sessionId;
  protocolRef.current = tab.protocol;

  const sendInput = (text: string) => {
    if (!sessionIdRef.current) return;
    void useTermikStore.getState().broadcastTerminalInput(tab.id, text);
  };

  // Initialize xterm instance once per tab
  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const term = new Terminal({
      cursorBlink: true,
      fontFamily: settings.terminalFontFamily,
      fontSize: settings.terminalFontSize,
      scrollback: 10000,
      theme: effectiveTermTheme,
      allowProposedApi: true,
    });

    const fit = new FitAddon();
    const search = new SearchAddon();
    const links = new WebLinksAddon();
    term.loadAddon(fit);
    term.loadAddon(search);
    term.loadAddon(links);

    term.open(el);
    try {
      const webgl = new WebglAddon();
      webgl.onContextLoss(() => webgl.dispose());
      term.loadAddon(webgl);
    } catch {
      // Fallback to canvas renderer silently
    }

    fit.fit();
    termRef.current = term;
    fitRef.current = fit;
    searchRef.current = search;

    // Smart key handling: Ctrl+C copy if selected, Ctrl+Shift+V paste, Ctrl+Shift+F search
    term.attachCustomKeyEventHandler((ev) => {
      if (ev.type !== 'keydown') return true;

      if (ev.ctrlKey && ev.shiftKey && ev.code === 'KeyF') {
        ev.preventDefault();
        setFindOpen((v) => !v);
        return false;
      }
      if (ev.ctrlKey && !ev.shiftKey && ev.code === 'KeyC' && term.hasSelection()) {
        ev.preventDefault();
        void navigator.clipboard.writeText(term.getSelection());
        term.clearSelection();
        return false;
      }
      if (ev.ctrlKey && ev.shiftKey && ev.code === 'KeyV') {
        ev.preventDefault();
        void navigator.clipboard.readText().then((txt) => {
          if (txt) sendInput(txt);
        });
        return false;
      }
      return true;
    });

    const dataSub = term.onData((data) => {
      sendInput(data);
    });

    const selSub = term.onSelectionChange(() => {
      const curSettings = useTermikStore.getState().settings;
      if (curSettings.copyOnSelect && term.hasSelection()) {
        const text = term.getSelection();
        if (text) {
          void navigator.clipboard.writeText(text).catch(() => {});
        }
      }
    });

    const handleContextMenu = (e: MouseEvent) => {
      const curSettings = useTermikStore.getState().settings;
      if (!curSettings.rightClickPaste) return;
      e.preventDefault();
      void navigator.clipboard.readText().then((txt) => {
        if (txt) sendInput(txt);
      });
    };
    el.addEventListener('contextmenu', handleContextMenu);

    let resizeTimer: number | undefined;
    const ro = new ResizeObserver(() => {
      window.clearTimeout(resizeTimer);
      resizeTimer = window.setTimeout(() => {
        try {
          fit.fit();
          if (sessionIdRef.current && protocolRef.current === 'ssh') {
            void backend.resizeSSH(sessionIdRef.current, term.cols, term.rows);
          }
        } catch {
          // ignore hidden container
        }
      }, 40);
    });
    ro.observe(el);

    const offData = backend.onEvent<TerminalDataEvent>('terminal:data', (payload) => {
      if (payload.sessionId && payload.sessionId === sessionIdRef.current) {
        term.write(base64ToUint8Array(payload.data));
      }
    });

    return () => {
      window.clearTimeout(resizeTimer);
      offData();
      ro.disconnect();
      el.removeEventListener('contextmenu', handleContextMenu);
      dataSub.dispose();
      selSub.dispose();
      term.dispose();
      termRef.current = null;
      fitRef.current = null;
      searchRef.current = null;
    };
  }, [tab.id]);

  // Update terminal styling when settings or resolved OS theme change
  useEffect(() => {
    const term = termRef.current;
    const fit = fitRef.current;
    if (!term || !fit) return;
    term.options.fontFamily = settings.terminalFontFamily;
    term.options.fontSize = settings.terminalFontSize;
    term.options.theme = effectiveTermTheme;
    try {
      fit.fit();
      if (sessionIdRef.current && protocolRef.current === 'ssh') {
        void backend.resizeSSH(sessionIdRef.current, term.cols, term.rows);
      }
    } catch {
      // ignore
    }
  }, [settings.terminalFontFamily, settings.terminalFontSize, settings.terminalTheme, resolvedTheme]);

  // Refit & focus when tab becomes active or sessionId connects or SFTP/split toggles
  useEffect(() => {
    if (!isActive) return;
    const id = window.setTimeout(() => {
      try {
        fitRef.current?.fit();
        const term = termRef.current;
        if (term) {
          if (isFocused) term.focus();
          if (sessionIdRef.current && protocolRef.current === 'ssh') {
            void backend.resizeSSH(sessionIdRef.current, term.cols, term.rows);
          }
        }
      } catch {
        // ignore
      }
    }, 30);
    return () => window.clearTimeout(id);
  }, [isActive, isFocused, splitMode, tab.sessionId, tab.sftpOpen]);

  const inMultiExec = multiExecEnabled && multiExecTabIds.includes(tab.id);

  return (
    <div
      onMouseDown={() => onFocusPane?.()}
      className={`relative h-full w-full flex flex-col min-w-0 min-h-0 ${
        isActive ? 'flex' : 'hidden'
      } ${
        splitMode
          ? isFocused
            ? 'ring-1 ring-inset ring-blue-500/80'
            : 'ring-1 ring-inset ring-slate-200 dark:ring-slate-800'
          : ''
      }`}
    >
      {/* Compact pane header in Split mode */}
      {splitMode && (
        <div
          className={`h-7 shrink-0 px-2.5 flex items-center justify-between gap-2 text-[11px] border-b select-none ${
            isFocused
              ? 'bg-blue-600/15 border-blue-500/30 text-slate-900 dark:text-slate-100'
              : 'bg-slate-100 dark:bg-surface-850 border-slate-200 dark:border-slate-800 text-slate-500'
          }`}
        >
          <div className="flex items-center gap-1.5 min-w-0">
            <span
              className={`w-2 h-2 rounded-full shrink-0 ${
                tab.status === 'connected'
                  ? 'bg-emerald-400'
                  : tab.status === 'connecting'
                  ? 'bg-amber-400 animate-pulse'
                  : 'bg-red-500'
              }`}
            />
            <span className="font-medium truncate">{tab.title}</span>
            <span className="font-mono text-[10px] opacity-60 truncate">
              ({tab.host})
            </span>
          </div>
          <div className="flex items-center gap-1 shrink-0">
            {multiExecEnabled && (
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  toggleMultiExecTab(tab.id);
                }}
                className={`px-1.5 py-0.5 rounded text-[10px] font-medium ${
                  inMultiExec
                    ? 'bg-amber-500/20 text-amber-400 border border-amber-500/40'
                    : 'bg-slate-700/40 text-slate-400'
                }`}
                title="Включить/исключить из Multi-Exec"
              >
                {inMultiExec ? 'Multi ✓' : 'Multi'}
              </button>
            )}
            <button
              onClick={(e) => {
                e.stopPropagation();
                void closeTab(tab.id);
              }}
              className="p-0.5 rounded hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-400"
              title="Закрыть вкладку"
            >
              <X className="w-3 h-3" />
            </button>
          </div>
        </div>
      )}
      {/* Search bar inside terminal */}
      {findOpen && (
        <div className="absolute right-4 top-3 z-20 flex items-center gap-1.5 rounded-xl bg-surface-850 border border-slate-700 shadow-xl px-2.5 py-1.5">
          <Search className="w-3.5 h-3.5 text-slate-400" />
          <input
            type="text"
            autoFocus
            value={findQuery}
            onChange={(e) => {
              setFindQuery(e.target.value);
              searchRef.current?.findNext(e.target.value);
            }}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                if (e.shiftKey) searchRef.current?.findPrevious(findQuery);
                else searchRef.current?.findNext(findQuery);
              }
              if (e.key === 'Escape') setFindOpen(false);
            }}
            placeholder="Поиск в терминале..."
            className="bg-transparent text-xs text-slate-100 focus:outline-none w-48"
          />
          <button
            onClick={() => setFindOpen(false)}
            className="text-slate-400 hover:text-slate-200 p-0.5"
          >
            <X className="w-3.5 h-3.5" />
          </button>
        </div>
      )}

      {/* Status banner when connecting / disconnected / error */}
      {tab.status !== 'connected' && (
        <div
          className={`px-4 py-2 text-xs flex items-center justify-between gap-3 border-b ${
            tab.status === 'error'
              ? 'bg-red-500/10 border-red-500/30 text-red-300'
              : tab.status === 'connecting'
              ? 'bg-blue-500/10 border-blue-500/30 text-blue-300'
              : 'bg-amber-500/10 border-amber-500/30 text-amber-300'
          }`}
        >
          <span className="truncate">{tab.statusMessage || 'Нет подключения'}</span>
          {tab.status !== 'connecting' && (
            <button
              onClick={() => void reconnectTab(tab.id)}
              className="flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-100 shrink-0 transition-colors"
            >
              <RefreshCw className="w-3 h-3" />
              <span>Переподключить</span>
            </button>
          )}
        </div>
      )}

      <div className="flex-1 flex min-h-0 w-full overflow-hidden">
        {tab.protocol === 'ssh' && tab.sftpOpen && tab.sftpSessionId && (
          <FileManagerPane
            sftpSessionId={tab.sftpSessionId}
            compact
            isActive={isActive && isFocused}
          />
        )}
        <div
          ref={containerRef}
          style={{ backgroundColor: effectiveTermTheme.background }}
          className="flex-1 h-full overflow-hidden"
        />
      </div>
    </div>
  );
};
