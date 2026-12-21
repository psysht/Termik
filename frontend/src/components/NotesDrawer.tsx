import React, { useEffect, useState } from 'react';
import {
  Check,
  Code2,
  Copy,
  CornerDownLeft,
  MessageSquareText,
  Play,
  Plus,
  Trash2,
  X,
} from 'lucide-react';
import { backend } from '../api/backend';
import { ru } from '../i18n/ru';
import { useTermikStore } from '../store/useTermikStore';
import type { Snippet } from '../types/models';

export const NotesDrawer: React.FC = () => {
  const {
    tabs,
    activeTabId,
    notesOpen,
    snippets,
    toggleNotes,
    updateTabComment,
    sendToActiveTerminal,
    refreshData,
    pushToast,
  } = useTermikStore();

  const activeTab = tabs.find((t) => t.id === activeTabId) || null;
  const [panelTab, setPanelTab] = useState<'notes' | 'snippets'>('notes');
  const [draft, setDraft] = useState('');
  const [saving, setSaving] = useState(false);
  const [savedFlag, setSavedFlag] = useState(false);

  // Snippet editor state
  const [snipSearch, setSnipSearch] = useState('');
  const [addingSnip, setAddingSnip] = useState(false);
  const [snipTitle, setSnipTitle] = useState('');
  const [snipCmd, setSnipCmd] = useState('');
  const [snipComment, setSnipComment] = useState('');

  useEffect(() => {
    setDraft(activeTab?.comment || '');
    setSavedFlag(false);
  }, [activeTab?.id, activeTab?.comment]);

  if (!notesOpen || !activeTab) {
    return null;
  }

  const handleSave = async (nextVal: string) => {
    setDraft(nextVal);
    if (!activeTab.connectionId) return;
    setSaving(true);
    try {
      await updateTabComment(activeTab.id, nextVal);
      setSavedFlag(true);
    } finally {
      setSaving(false);
    }
  };

  const handleCopyAll = async () => {
    if (!draft) return;
    await navigator.clipboard.writeText(draft);
    pushToast('Комментарий скопирован в буфер обмена', 'success');
  };

  const handleCreateSnippet = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!snipTitle.trim() || !snipCmd.trim()) return;
    try {
      await backend.saveSnippet({
        id: '',
        title: snipTitle.trim(),
        command: snipCmd.trim(),
        folder: '',
        comment: snipComment.trim(),
      });
      await refreshData();
      setSnipTitle('');
      setSnipCmd('');
      setSnipComment('');
      setAddingSnip(false);
      pushToast('Сниппет сохранён', 'success');
    } catch (err) {
      pushToast(String(err), 'error');
    }
  };

  const handleDeleteSnippet = async (sn: Snippet) => {
    if (!window.confirm(`Удалить сниппет «${sn.title}»?`)) return;
    await backend.deleteSnippet(sn.id);
    await refreshData();
  };

  const filteredSnippets = snippets.filter((sn) => {
    const q = snipSearch.trim().toLowerCase();
    if (!q) return true;
    return (
      sn.title.toLowerCase().includes(q) ||
      sn.command.toLowerCase().includes(q) ||
      sn.comment.toLowerCase().includes(q)
    );
  });

  const canSendToTerm =
    (activeTab.protocol === 'ssh' || activeTab.protocol === 'serial') &&
    activeTab.status === 'connected';

  return (
    <aside className="w-80 shrink-0 h-full flex flex-col bg-slate-50 dark:bg-surface-850 border-l border-slate-200 dark:border-slate-800">
      {/* Drawer Header + Tabs */}
      <div className="px-3 pt-2.5 pb-2 border-b border-slate-200 dark:border-slate-800 space-y-2">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-1 bg-slate-200/70 dark:bg-surface-900 p-0.5 rounded-lg text-xs">
            <button
              onClick={() => setPanelTab('notes')}
              className={`flex items-center gap-1 px-2.5 py-1 rounded-md font-medium transition-colors ${
                panelTab === 'notes'
                  ? 'bg-white dark:bg-surface-800 text-blue-400 shadow-xs'
                  : 'text-slate-500 hover:text-slate-200'
              }`}
            >
              <MessageSquareText className="w-3.5 h-3.5" />
              <span>Заметки</span>
            </button>
            <button
              onClick={() => setPanelTab('snippets')}
              className={`flex items-center gap-1 px-2.5 py-1 rounded-md font-medium transition-colors ${
                panelTab === 'snippets'
                  ? 'bg-white dark:bg-surface-800 text-blue-400 shadow-xs'
                  : 'text-slate-500 hover:text-slate-200'
              }`}
            >
              <Code2 className="w-3.5 h-3.5" />
              <span>Сниппеты ({snippets.length})</span>
            </button>
          </div>
          <button
            onClick={toggleNotes}
            className="p-1 rounded hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-400 hover:text-slate-200"
            title="Закрыть панель"
          >
            <X className="w-4 h-4" />
          </button>
        </div>
      </div>

      {panelTab === 'notes' ? (
        <div className="flex-1 p-3 flex flex-col gap-2 min-h-0">
          <div className="flex items-center justify-between text-[11px] text-slate-500">
            <span className="truncate font-medium text-slate-400">{activeTab.title}</span>
            <button
              onClick={() => void handleCopyAll()}
              className="p-1 rounded hover:bg-slate-200 dark:hover:bg-slate-800 text-slate-400 hover:text-slate-200"
              title="Копировать заметку"
            >
              <Copy className="w-3.5 h-3.5" />
            </button>
          </div>

          {!activeTab.connectionId ? (
            <div className="rounded-xl bg-amber-500/10 border border-amber-500/30 p-3 text-xs text-amber-300">
              {ru.notes.unsavedQuick}
            </div>
          ) : null}

          <textarea
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            onBlur={() => void handleSave(draft)}
            placeholder={ru.notes.placeholder}
            className="flex-1 w-full resize-none rounded-xl bg-white dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-3 text-xs font-mono leading-relaxed text-slate-800 dark:text-slate-200 focus:outline-none focus:border-blue-500"
          />

          <div className="flex items-center justify-between text-[11px] text-slate-500">
            <span>
              {saving ? (
                ru.notes.saving
              ) : savedFlag ? (
                <span className="inline-flex items-center gap-1 text-emerald-400">
                  <Check className="w-3 h-3" /> {ru.notes.saved}
                </span>
              ) : (
                'Сохраняется автоматически'
              )}
            </span>
            {activeTab.connectionId && (
              <button
                onClick={() => void handleSave(draft)}
                className="text-blue-400 hover:text-blue-300 font-medium"
              >
                Сохранить
              </button>
            )}
          </div>
        </div>
      ) : (
        <div className="flex-1 p-3 flex flex-col gap-2.5 min-h-0 text-xs">
          <div className="flex items-center gap-1.5">
            <input
              type="text"
              value={snipSearch}
              onChange={(e) => setSnipSearch(e.target.value)}
              placeholder="Поиск команд..."
              className="flex-1 rounded-lg bg-white dark:bg-surface-900 border border-slate-200 dark:border-slate-800 px-2.5 py-1.5 text-xs text-slate-800 dark:text-slate-100 focus:outline-none focus:border-blue-500"
            />
            <button
              onClick={() => setAddingSnip((v) => !v)}
              className="p-1.5 rounded-lg bg-blue-600 hover:bg-blue-500 text-white"
              title="Новый сниппет"
            >
              <Plus className="w-4 h-4" />
            </button>
          </div>

          {addingSnip && (
            <form
              onSubmit={handleCreateSnippet}
              className="rounded-xl bg-white dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-2.5 space-y-2"
            >
              <input
                type="text"
                autoFocus
                value={snipTitle}
                onChange={(e) => setSnipTitle(e.target.value)}
                placeholder="Название (напр. Логи nginx)"
                className="w-full rounded-lg bg-slate-50 dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100"
              />
              <textarea
                rows={2}
                value={snipCmd}
                onChange={(e) => setSnipCmd(e.target.value)}
                placeholder="tail -n 100 -f /var/log/nginx/error.log"
                className="w-full rounded-lg bg-slate-50 dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 font-mono text-[11px] text-slate-900 dark:text-slate-100"
              />
              <input
                type="text"
                value={snipComment}
                onChange={(e) => setSnipComment(e.target.value)}
                placeholder="Пояснение (необязательно)"
                className="w-full rounded-lg bg-slate-50 dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1 text-slate-900 dark:text-slate-100"
              />
              <div className="flex justify-end gap-1.5">
                <button
                  type="button"
                  onClick={() => setAddingSnip(false)}
                  className="px-2.5 py-1 rounded-lg bg-slate-200 dark:bg-slate-800 text-slate-300"
                >
                  Отмена
                </button>
                <button
                  type="submit"
                  className="px-3 py-1 rounded-lg bg-blue-600 hover:bg-blue-500 text-white font-medium"
                >
                  Сохранить
                </button>
              </div>
            </form>
          )}

          <div className="flex-1 overflow-y-auto space-y-2">
            {filteredSnippets.length === 0 ? (
              <div className="py-10 text-center text-slate-500">
                Нет сохранённых сниппетов
              </div>
            ) : (
              filteredSnippets.map((sn) => (
                <div
                  key={sn.id}
                  className="rounded-xl bg-white dark:bg-surface-900 border border-slate-200 dark:border-slate-800 p-2.5 space-y-1.5"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-semibold text-slate-800 dark:text-slate-100 truncate">
                      {sn.title}
                    </span>
                    <button
                      onClick={() => void handleDeleteSnippet(sn)}
                      className="p-1 rounded text-slate-500 hover:text-red-400 hover:bg-red-500/15"
                      title="Удалить"
                    >
                      <Trash2 className="w-3 h-3" />
                    </button>
                  </div>
                  <pre className="rounded-lg bg-slate-100 dark:bg-surface-950 px-2 py-1.5 font-mono text-[11px] text-blue-300 overflow-x-auto whitespace-pre-wrap break-all">
                    {sn.command}
                  </pre>
                  {sn.comment && (
                    <div className="text-[10px] text-slate-500">{sn.comment}</div>
                  )}
                  <div className="flex items-center gap-1 pt-0.5">
                    {canSendToTerm && (
                      <>
                        <button
                          onClick={() => void sendToActiveTerminal(sn.command + '\r')}
                          className="flex items-center gap-1 px-2 py-1 rounded-md bg-emerald-500/15 hover:bg-emerald-500/25 text-emerald-400 text-[11px] font-medium"
                          title="Выполнить в терминале (с Enter)"
                        >
                          <Play className="w-3 h-3 fill-current" />
                          <span>Выполнить</span>
                        </button>
                        <button
                          onClick={() => void sendToActiveTerminal(sn.command)}
                          className="flex items-center gap-1 px-2 py-1 rounded-md bg-slate-200 dark:bg-slate-800 hover:bg-slate-300 dark:hover:bg-slate-700 text-slate-300 text-[11px]"
                          title="Вставить в строку без Enter"
                        >
                          <CornerDownLeft className="w-3 h-3" />
                          <span>Вставить</span>
                        </button>
                      </>
                    )}
                    <button
                      onClick={async () => {
                        await navigator.clipboard.writeText(sn.command);
                        pushToast('Команда скопирована', 'success');
                      }}
                      className="ml-auto p-1 rounded text-slate-400 hover:text-slate-200 hover:bg-slate-800"
                      title="Копировать"
                    >
                      <Copy className="w-3 h-3" />
                    </button>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      )}
    </aside>
  );
};
