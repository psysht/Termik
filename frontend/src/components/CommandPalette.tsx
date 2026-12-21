import React, { useEffect, useMemo, useState } from 'react';
import { MessageSquareText, Search } from 'lucide-react';
import { useTermikStore } from '../store/useTermikStore';
import { PROTOCOL_META } from '../types/models';

export const CommandPalette: React.FC = () => {
  const { searchOpen, setSearchOpen, connections, folders, openSavedConnection } =
    useTermikStore();

  const [query, setQuery] = useState('');
  const [selectedIdx, setSelectedIdx] = useState(0);

  useEffect(() => {
    if (searchOpen) {
      setQuery('');
      setSelectedIdx(0);
    }
  }, [searchOpen]);

  const folderMap = useMemo(() => {
    const m = new Map<string, string>();
    folders.forEach((f) => m.set(f.id, f.name));
    return m;
  }, [folders]);

  const results = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return connections.slice(0, 15);
    return connections.filter((c) => {
      const fName = folderMap.get(c.folderId)?.toLowerCase() || '';
      return (
        c.name.toLowerCase().includes(q) ||
        c.host.toLowerCase().includes(q) ||
        c.username.toLowerCase().includes(q) ||
        c.comment.toLowerCase().includes(q) ||
        fName.includes(q) ||
        c.tags.some((t) => t.toLowerCase().includes(q))
      );
    });
  }, [connections, folderMap, query]);

  if (!searchOpen) return null;

  const handleSelect = (idx: number) => {
    const item = results[idx];
    if (!item) return;
    setSearchOpen(false);
    void openSavedConnection(item);
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/60 pt-20 p-4"
      onClick={() => setSearchOpen(false)}
    >
      <div
        className="w-full max-w-xl rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-700 shadow-2xl overflow-hidden"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-2.5 px-4 py-3 border-b border-slate-200 dark:border-slate-800">
          <Search className="w-4 h-4 text-slate-400" />
          <input
            type="text"
            autoFocus
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
              setSelectedIdx(0);
            }}
            onKeyDown={(e) => {
              if (e.key === 'Escape') setSearchOpen(false);
              if (e.key === 'ArrowDown') {
                e.preventDefault();
                setSelectedIdx((i) => Math.min(i + 1, Math.max(0, results.length - 1)));
              }
              if (e.key === 'ArrowUp') {
                e.preventDefault();
                setSelectedIdx((i) => Math.max(i - 1, 0));
              }
              if (e.key === 'Enter') {
                e.preventDefault();
                handleSelect(selectedIdx);
              }
            }}
            placeholder="Поиск по названию, хосту, папке, тегам или комментарию..."
            className="flex-1 bg-transparent text-sm text-slate-900 dark:text-slate-100 focus:outline-none"
          />
          <kbd className="text-[10px] px-1.5 py-0.5 rounded bg-slate-200 dark:bg-slate-800 text-slate-500">
            ESC
          </kbd>
        </div>

        <div className="max-h-96 overflow-y-auto p-2">
          {results.length === 0 ? (
            <div className="py-10 text-center text-xs text-slate-500">
              Ничего не найдено
            </div>
          ) : (
            results.map((c, idx) => {
              const meta = PROTOCOL_META[c.protocol] || PROTOCOL_META.ssh;
              const folderName = folderMap.get(c.folderId);
              const active = idx === selectedIdx;
              return (
                <div
                  key={c.id}
                  onMouseEnter={() => setSelectedIdx(idx)}
                  onClick={() => handleSelect(idx)}
                  className={`flex items-start justify-between gap-3 px-3 py-2.5 rounded-xl cursor-pointer transition-colors ${
                    active ? 'bg-blue-600/20' : 'hover:bg-slate-100 dark:hover:bg-slate-800/60'
                  }`}
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <span
                        className={`text-[10px] font-semibold px-1.5 py-0.5 rounded border ${meta.badgeClass}`}
                      >
                        {meta.short}
                      </span>
                      <span className="text-xs font-semibold text-slate-900 dark:text-slate-100 truncate">
                        {c.name}
                      </span>
                      {folderName && (
                        <span className="text-[10px] px-1.5 py-0.5 rounded bg-slate-200 dark:bg-slate-800 text-slate-500">
                          {folderName}
                        </span>
                      )}
                    </div>
                    <div className="text-[11px] font-mono text-slate-500 mt-0.5">
                      {c.username ? `${c.username}@` : ''}
                      {c.host}
                      {c.port ? `:${c.port}` : ''}
                    </div>
                    {c.comment && (
                      <div className="text-[11px] text-slate-400 mt-1 flex items-center gap-1 truncate">
                        <MessageSquareText className="w-3 h-3 text-blue-400 shrink-0" />
                        <span className="truncate">{c.comment}</span>
                      </div>
                    )}
                  </div>
                </div>
              );
            })
          )}
        </div>
      </div>
    </div>
  );
};
