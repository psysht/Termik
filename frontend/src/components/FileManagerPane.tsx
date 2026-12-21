import React, { useCallback, useEffect, useState } from 'react';
import {
  ArrowUp,
  Download,
  FileCode2,
  FileText,
  Folder as FolderIcon,
  FolderPlus,
  Home,
  Pencil,
  RefreshCw,
  Save,
  Shield,
  Trash2,
  Upload,
  X,
} from 'lucide-react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';
import type { FileEntry } from '../types/models';

function formatBytes(n: number): string {
  if (n < 1024) return `${n} Б`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} КБ`;
  if (n < 1024 * 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(1)} МБ`;
  return `${(n / (1024 * 1024 * 1024)).toFixed(2)} ГБ`;
}

function parentDir(p: string): string {
  if (!p || p === '/') return '/';
  const trimmed = p.endsWith('/') ? p.slice(0, -1) : p;
  const idx = trimmed.lastIndexOf('/');
  if (idx <= 0) return '/';
  return trimmed.slice(0, idx);
}

interface Props {
  sftpSessionId: string;
  protocol?: 'sftp' | 'ftp';
  compact?: boolean;
  isActive?: boolean;
  title?: string;
}

export const FileManagerPane: React.FC<Props> = ({
  sftpSessionId,
  protocol = 'sftp',
  compact = false,
  isActive = true,
}) => {
  const { activeTransfer, pushToast } = useTermikStore();

  const [currentPath, setCurrentPath] = useState('.');
  const [pathInput, setPathInput] = useState('.');
  const [entries, setEntries] = useState<FileEntry[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [filter, setFilter] = useState('');
  const [dragOver, setDragOver] = useState(false);

  // Built-in text editor state
  const [editorPath, setEditorPath] = useState<string | null>(null);
  const [editorContent, setEditorContent] = useState('');
  const [editorSaving, setEditorSaving] = useState(false);

  const loadDir = useCallback(
    async (target: string) => {
      if (!sftpSessionId) return;
      setLoading(true);
      setError('');
      try {
        const res =
          protocol === 'ftp'
            ? await backend.ftpListDir(sftpSessionId, target)
            : await backend.sftpListDir(sftpSessionId, target);
        setCurrentPath(res.path);
        setPathInput(res.path);
        setEntries(res.entries || []);
      } catch (err) {
        setError(String(err));
      } finally {
        setLoading(false);
      }
    },
    [sftpSessionId, protocol]
  );

  useEffect(() => {
    if (sftpSessionId) {
      void loadDir('.');
    }
  }, [sftpSessionId, loadDir]);

  // Listen for native Windows Explorer Drag & Drop file paths from Wails OnFileDrop
  useEffect(() => {
    if (!isActive || !sftpSessionId) return;
    const offDrop = backend.onEvent<string[]>('files:dropped', async (paths) => {
      setDragOver(false);
      if (!paths || paths.length === 0) return;
      try {
        const uploaded =
          protocol === 'ftp'
            ? await backend.ftpUploadPaths(sftpSessionId, currentPath, paths)
            : await backend.sftpUploadPaths(sftpSessionId, currentPath, paths);
        if (uploaded && uploaded.length > 0) {
          pushToast(`Загружено (Drag & Drop): ${uploaded.length} файл(ов)`, 'success');
          await loadDir(currentPath);
        }
      } catch (err) {
        pushToast(`Ошибка загрузки перетаскиванием: ${err}`, 'error');
      }
    });
    return () => offDrop();
  }, [isActive, sftpSessionId, protocol, currentPath, loadDir, pushToast]);

  const handleUpload = async () => {
    try {
      const files =
        protocol === 'ftp'
          ? await backend.ftpUploadDialog(sftpSessionId, currentPath)
          : await backend.sftpUploadDialog(sftpSessionId, currentPath);
      if (files && files.length > 0) {
        pushToast(`Загружено файлов: ${files.length}`, 'success');
        await loadDir(currentPath);
      }
    } catch (err) {
      pushToast(`Ошибка загрузки: ${err}`, 'error');
    }
  };

  const handleDownload = async (entry: FileEntry) => {
    try {
      const saved =
        protocol === 'ftp'
          ? await backend.ftpDownloadDialog(sftpSessionId, entry.fullPath)
          : await backend.sftpDownloadDialog(sftpSessionId, entry.fullPath);
      if (saved) {
        pushToast(`Файл сохранён: ${saved}`, 'success');
      }
    } catch (err) {
      pushToast(`Ошибка скачивания: ${err}`, 'error');
    }
  };

  const handleMkdir = async () => {
    const name = window.prompt('Имя новой папки:');
    if (!name || !name.trim()) return;
    const target =
      currentPath === '/' ? `/${name.trim()}` : `${currentPath}/${name.trim()}`;
    try {
      if (protocol === 'ftp') {
        await backend.ftpMkdir(sftpSessionId, target);
      } else {
        await backend.sftpMkdir(sftpSessionId, target);
      }
      await loadDir(currentPath);
      pushToast(`Папка «${name.trim()}» создана`, 'success');
    } catch (err) {
      pushToast(`Ошибка создания папки: ${err}`, 'error');
    }
  };

  const handleRename = async (entry: FileEntry) => {
    const nextName = window.prompt('Новое имя:', entry.name);
    if (!nextName || !nextName.trim() || nextName.trim() === entry.name) return;
    const base = parentDir(entry.fullPath);
    const nextPath =
      base === '/' ? `/${nextName.trim()}` : `${base}/${nextName.trim()}`;
    try {
      if (protocol === 'ftp') {
        await backend.ftpRename(sftpSessionId, entry.fullPath, nextPath);
      } else {
        await backend.sftpRename(sftpSessionId, entry.fullPath, nextPath);
      }
      await loadDir(currentPath);
    } catch (err) {
      pushToast(`Ошибка переименования: ${err}`, 'error');
    }
  };

  const handleDelete = async (entry: FileEntry) => {
    const label = entry.isDir ? `каталог «${entry.name}» и всё его содержимое` : `файл «${entry.name}»`;
    if (!window.confirm(`Удалить ${label}?`)) return;
    try {
      if (protocol === 'ftp') {
        await backend.ftpDelete(sftpSessionId, entry.fullPath, entry.isDir);
      } else {
        await backend.sftpDelete(sftpSessionId, entry.fullPath);
      }
      await loadDir(currentPath);
      pushToast(`Удалено: ${entry.name}`, 'info');
    } catch (err) {
      pushToast(`Ошибка удаления: ${err}`, 'error');
    }
  };

  const handleChmod = async (entry: FileEntry) => {
    if (protocol === 'ftp') return;
    const mode = window.prompt(
      `Права доступа (chmod) для «${entry.name}» (например 0644 или 0755):`,
      entry.modeOctal
    );
    if (!mode || !mode.trim()) return;
    try {
      await backend.sftpChmod(sftpSessionId, entry.fullPath, mode.trim());
      await loadDir(currentPath);
      pushToast(`Права изменены на ${mode.trim()}`, 'success');
    } catch (err) {
      pushToast(String(err), 'error');
    }
  };

  const handleOpenEditor = async (entry: FileEntry) => {
    try {
      const content =
        protocol === 'ftp'
          ? await backend.ftpReadTextFile(sftpSessionId, entry.fullPath)
          : await backend.sftpReadTextFile(sftpSessionId, entry.fullPath);
      setEditorPath(entry.fullPath);
      setEditorContent(content);
    } catch (err) {
      pushToast(String(err), 'error');
    }
  };

  const handleSaveEditor = async () => {
    if (!editorPath) return;
    setEditorSaving(true);
    try {
      if (protocol === 'ftp') {
        await backend.ftpWriteTextFile(sftpSessionId, editorPath, editorContent);
      } else {
        await backend.sftpWriteTextFile(sftpSessionId, editorPath, editorContent);
      }
      pushToast(`Файл ${editorPath} сохранён`, 'success');
      await loadDir(currentPath);
    } catch (err) {
      pushToast(`Ошибка сохранения: ${err}`, 'error');
    } finally {
      setEditorSaving(false);
    }
  };

  const visibleEntries = filter.trim()
    ? entries.filter((e) => e.name.toLowerCase().includes(filter.trim().toLowerCase()))
    : entries;

  const myTransfer =
    activeTransfer && activeTransfer.sessionId === sftpSessionId ? activeTransfer : null;
  const pct =
    myTransfer && myTransfer.totalBytes > 0
      ? Math.min(100, Math.round((myTransfer.doneBytes / myTransfer.totalBytes) * 100))
      : 0;

  return (
    <div
      style={{ '--wails-drop-target': 'drop' } as React.CSSProperties}
      onDragEnter={(e) => {
        e.preventDefault();
        setDragOver(true);
      }}
      onDragOver={(e) => {
        e.preventDefault();
        setDragOver(true);
      }}
      onDragLeave={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node)) {
          setDragOver(false);
        }
      }}
      onDrop={(e) => {
        e.preventDefault();
        setDragOver(false);
      }}
      className={`relative h-full flex flex-col bg-slate-50 dark:bg-surface-850 text-xs select-none ${
        compact ? 'w-80 shrink-0 border-r border-slate-200 dark:border-slate-800' : 'w-full'
      } ${isActive ? 'flex' : 'hidden'}`}
    >
      {dragOver && (
        <div className="pointer-events-none absolute inset-2 z-30 rounded-xl border-2 border-dashed border-blue-500 bg-blue-600/15 backdrop-blur-[1px] flex flex-col items-center justify-center text-center p-4">
          <Upload className="w-7 h-7 text-blue-400 mb-2" />
          <div className="text-xs font-semibold text-blue-300">
            Отпустите файлы для загрузки
          </div>
          <div className="text-[11px] font-mono text-blue-400/80 mt-0.5 truncate max-w-full">
            {currentPath}
          </div>
        </div>
      )}
      {/* Toolbar */}
      <div className="p-2 border-b border-slate-200 dark:border-slate-800 space-y-1.5">
        <div className="flex items-center gap-1">
          <button
            onClick={() => void loadDir(parentDir(currentPath))}
            className="p-1.5 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-400 hover:text-slate-200"
            title="На уровень выше"
          >
            <ArrowUp className="w-3.5 h-3.5" />
          </button>
          <button
            onClick={() => void loadDir('.')}
            className="p-1.5 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-400 hover:text-slate-200"
            title="Домашний каталог"
          >
            <Home className="w-3.5 h-3.5" />
          </button>
          <form
            className="flex-1 min-w-0"
            onSubmit={(e) => {
              e.preventDefault();
              void loadDir(pathInput);
            }}
          >
            <input
              type="text"
              value={pathInput}
              onChange={(e) => setPathInput(e.target.value)}
              className="w-full rounded-lg bg-white dark:bg-surface-900 border border-slate-200 dark:border-slate-800 px-2.5 py-1 font-mono text-[11px] text-slate-800 dark:text-slate-200 focus:outline-none focus:border-blue-500"
            />
          </form>
          <button
            onClick={() => void loadDir(currentPath)}
            className="p-1.5 rounded-lg hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-400 hover:text-slate-200"
            title="Обновить"
          >
            <RefreshCw className={`w-3.5 h-3.5 ${loading ? 'animate-spin' : ''}`} />
          </button>
        </div>

        <div className="flex items-center justify-between gap-1.5">
          <div className="flex items-center gap-1">
            <button
              onClick={() => void handleUpload()}
              className="flex items-center gap-1 px-2 py-1 rounded-lg bg-blue-600 hover:bg-blue-500 text-white font-medium text-[11px]"
              title="Загрузить файлы с ПК"
            >
              <Upload className="w-3 h-3" />
              <span>Загрузить</span>
            </button>
            <button
              onClick={() => void handleMkdir()}
              className="flex items-center gap-1 px-2 py-1 rounded-lg bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 text-[11px]"
              title="Создать папку"
            >
              <FolderPlus className="w-3 h-3" />
              {!compact && <span>Новая папка</span>}
            </button>
          </div>
          <input
            type="text"
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
            placeholder="Фильтр..."
            className="w-28 rounded-lg bg-white dark:bg-surface-900 border border-slate-200 dark:border-slate-800 px-2 py-1 text-[11px] text-slate-800 dark:text-slate-200 focus:outline-none focus:border-blue-500"
          />
        </div>
      </div>

      {error && (
        <div className="mx-2 mt-2 rounded-lg bg-red-500/10 border border-red-500/30 px-2.5 py-2 text-[11px] text-red-400">
          {error}
        </div>
      )}

      {/* File listing */}
      <div className="flex-1 overflow-y-auto p-1.5">
        {!compact && (
          <div className="grid grid-cols-12 px-2.5 py-1 text-[10px] font-semibold uppercase tracking-wider text-slate-500 border-b border-slate-200 dark:border-slate-800 mb-1">
            <div className="col-span-6">Имя</div>
            <div className="col-span-2 text-right">Размер</div>
            <div className="col-span-2 text-center">Права</div>
            <div className="col-span-2 text-right">Действия</div>
          </div>
        )}

        {visibleEntries.length === 0 && !loading ? (
          <div className="py-10 text-center text-slate-500">Каталог пуст</div>
        ) : (
          visibleEntries.map((entry) => (
            <div
              key={entry.fullPath}
              onDoubleClick={() => {
                if (entry.isDir) {
                  void loadDir(entry.fullPath);
                } else {
                  void handleOpenEditor(entry);
                }
              }}
              className="group flex items-center justify-between gap-2 px-2 py-1.5 rounded-lg hover:bg-slate-200/70 dark:hover:bg-slate-800/70 cursor-pointer transition-colors"
            >
              <div className="flex items-center gap-2 min-w-0 flex-1">
                {entry.isDir ? (
                  <FolderIcon className="w-4 h-4 text-amber-400 shrink-0" />
                ) : (
                  <FileText className="w-4 h-4 text-slate-400 shrink-0" />
                )}
                <span className="truncate text-slate-800 dark:text-slate-200 font-medium">
                  {entry.name}
                </span>
              </div>

              {!compact && (
                <>
                  <span className="w-20 text-right font-mono text-[11px] text-slate-400 shrink-0">
                    {entry.isDir ? '—' : formatBytes(entry.size)}
                  </span>
                  <span className="w-16 text-center font-mono text-[11px] text-slate-500 shrink-0">
                    {entry.modeOctal}
                  </span>
                </>
              )}

              <div className="hidden group-hover:flex items-center gap-0.5 shrink-0">
                {!entry.isDir && (
                  <>
                    <button
                      onClick={(e) => {
                        e.stopPropagation();
                        void handleDownload(entry);
                      }}
                      className="p-1 rounded hover:bg-blue-500/20 text-slate-400 hover:text-blue-400"
                      title="Скачать"
                    >
                      <Download className="w-3.5 h-3.5" />
                    </button>
                    <button
                      onClick={(e) => {
                        e.stopPropagation();
                        void handleOpenEditor(entry);
                      }}
                      className="p-1 rounded hover:bg-emerald-500/20 text-slate-400 hover:text-emerald-400"
                      title="Открыть в редакторе"
                    >
                      <FileCode2 className="w-3.5 h-3.5" />
                    </button>
                  </>
                )}
                {protocol === 'sftp' && (
                  <button
                    onClick={(e) => {
                      e.stopPropagation();
                      void handleChmod(entry);
                    }}
                    className="p-1 rounded hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-400 hover:text-slate-200"
                    title={`Права (${entry.modeOctal})`}
                  >
                    <Shield className="w-3.5 h-3.5" />
                  </button>
                )}
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    void handleRename(entry);
                  }}
                  className="p-1 rounded hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-400 hover:text-slate-200"
                  title="Переименовать"
                >
                  <Pencil className="w-3.5 h-3.5" />
                </button>
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    void handleDelete(entry);
                  }}
                  className="p-1 rounded hover:bg-red-500/20 text-slate-400 hover:text-red-400"
                  title="Удалить"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          ))
        )}
      </div>

      {/* Transfer progress bar */}
      {myTransfer && myTransfer.status === 'running' && (
        <div className="p-2 border-t border-slate-200 dark:border-slate-800 bg-surface-900/60 space-y-1">
          <div className="flex items-center justify-between text-[11px]">
            <span className="truncate text-slate-300">
              {myTransfer.direction === 'upload' ? 'Загрузка' : 'Скачивание'}: {myTransfer.fileName}
            </span>
            <span className="font-mono text-blue-400 shrink-0">{pct}%</span>
          </div>
          <div className="w-full h-1.5 rounded-full bg-slate-800 overflow-hidden">
            <div
              className="h-full bg-blue-500 transition-all"
              style={{ width: `${pct}%` }}
            />
          </div>
        </div>
      )}

      {/* Built-in Text Editor Modal */}
      {editorPath && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4">
          <div className="w-full max-w-4xl h-[80vh] flex flex-col rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-700 shadow-2xl overflow-hidden">
            <div className="px-4 py-2.5 flex items-center justify-between border-b border-slate-200 dark:border-slate-800">
              <div className="font-mono text-xs text-slate-800 dark:text-slate-100 truncate">
                {editorPath}
              </div>
              <div className="flex items-center gap-2">
                <button
                  onClick={() => void handleSaveEditor()}
                  disabled={editorSaving}
                  className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white text-xs font-medium"
                >
                  <Save className="w-3.5 h-3.5" />
                  <span>{editorSaving ? 'Сохранение...' : 'Сохранить (Ctrl+S)'}</span>
                </button>
                <button
                  onClick={() => setEditorPath(null)}
                  className="p-1.5 rounded-lg text-slate-400 hover:text-slate-200 hover:bg-slate-800"
                >
                  <X className="w-4 h-4" />
                </button>
              </div>
            </div>
            <textarea
              value={editorContent}
              onChange={(e) => setEditorContent(e.target.value)}
              onKeyDown={(e) => {
                if (e.ctrlKey && e.code === 'KeyS') {
                  e.preventDefault();
                  void handleSaveEditor();
                }
                if (e.key === 'Escape') {
                  setEditorPath(null);
                }
              }}
              spellCheck={false}
              className="flex-1 w-full resize-none bg-slate-50 dark:bg-surface-900 p-4 font-mono text-xs leading-relaxed text-slate-900 dark:text-slate-100 focus:outline-none"
            />
          </div>
        </div>
      )}
    </div>
  );
};
