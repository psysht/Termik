import React, { useEffect, useState } from 'react';
import { X } from 'lucide-react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';

const FOLDER_COLORS = ['', '#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#06b6d4'];

export const FolderModal: React.FC = () => {
  const { folderModalOpen, editingFolder, folders, closeFolderModal, refreshData, pushToast } =
    useTermikStore();

  const [name, setName] = useState('');
  const [parentId, setParentId] = useState('');
  const [color, setColor] = useState('');
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (!folderModalOpen) return;
    if (editingFolder) {
      setName(editingFolder.name);
      setParentId(editingFolder.parentId || '');
      setColor(editingFolder.color || '');
    } else {
      setName('');
      setParentId('');
      setColor('');
    }
  }, [folderModalOpen, editingFolder]);

  if (!folderModalOpen) return null;

  const parentCandidates = folders.filter((f) => f.id !== editingFolder?.id);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;
    setSaving(true);
    try {
      await backend.saveFolder({
        id: editingFolder?.id || '',
        parentId,
        name: name.trim(),
        color,
        sortOrder: editingFolder?.sortOrder || 0,
        isExpanded: editingFolder ? editingFolder.isExpanded : true,
      });
      await refreshData();
      closeFolderModal();
      pushToast(editingFolder ? 'Папка обновлена' : 'Папка создана', 'success');
    } catch (err) {
      pushToast(String(err), 'error');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
      <div className="w-full max-w-md rounded-2xl bg-white dark:bg-surface-850 border border-slate-200 dark:border-slate-800 shadow-2xl overflow-hidden">
        <div className="px-5 py-3.5 flex items-center justify-between border-b border-slate-200 dark:border-slate-800">
          <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">
            {editingFolder ? 'Редактирование папки' : 'Новая папка'}
          </h2>
          <button
            onClick={closeFolderModal}
            className="p-1 rounded-lg text-slate-400 hover:text-slate-200"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="p-5 space-y-4 text-xs">
          <div>
            <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
              Название папки
            </label>
            <input
              type="text"
              autoFocus
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Например: Продакшн"
              className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100 focus:outline-none focus:border-blue-500"
            />
          </div>

          <div>
            <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1">
              Родительская папка
            </label>
            <select
              value={parentId}
              onChange={(e) => setParentId(e.target.value)}
              className="w-full rounded-xl bg-slate-50 dark:bg-surface-900 border border-slate-300 dark:border-slate-700 px-3 py-2 text-slate-900 dark:text-slate-100"
            >
              <option value="">Корневой уровень</option>
              {parentCandidates.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.name}
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="block font-medium text-slate-500 dark:text-slate-400 mb-1.5">
              Цвет иконки
            </label>
            <div className="flex items-center gap-2">
              {FOLDER_COLORS.map((c) => (
                <button
                  key={c || 'default'}
                  type="button"
                  onClick={() => setColor(c)}
                  className={`w-6 h-6 rounded-full border ${
                    color === c ? 'ring-2 ring-blue-400 scale-110' : 'border-slate-600'
                  }`}
                  style={{ backgroundColor: c || '#60a5fa' }}
                />
              ))}
            </div>
          </div>

          <div className="pt-2 flex justify-end gap-2">
            <button
              type="button"
              onClick={closeFolderModal}
              className="px-4 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-medium"
            >
              Отмена
            </button>
            <button
              type="submit"
              disabled={saving}
              className="px-4 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-medium"
            >
              Сохранить
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
