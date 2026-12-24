import React, { useEffect, useState } from 'react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';
import type { UpdateRelease } from '../types/models';

function releaseChanges(body: string): string {
  const text = body.trim();
  if (!text) return 'Описание изменений отсутствует.';
  const beforeFiles = text.split(/^## Файлы релиза(?:\s|$)/m)[0].trim();
  if (beforeFiles) return beforeFiles;
  const generated = text.match(/^## (?:What's Changed|Что изменилось)[\s\S]*/m)?.[0];
  return generated?.split(/^\*\*Full Changelog\*\*:|^Full Changelog:/m)[0].trim() || 'Описание изменений отсутствует. Подробности доступны на GitHub.';
}

export const UpdatesPanel: React.FC = () => {
  const { appInfo, settings, updateSettings, pushToast } = useTermikStore();
  const [release, setRelease] = useState<UpdateRelease | null>(null);
  const [busy, setBusy] = useState(false);
  const [progress, setProgress] = useState<number | null>(null);
  const [error, setError] = useState('');

  useEffect(() => backend.onEvent<number>('update:progress', setProgress), []);
  const check = async () => {
    setBusy(true); setError(''); setRelease(null);
    try { setRelease(await backend.checkUpdates()); }
    catch (e) { setError(String(e)); }
    finally { setBusy(false); }
  };
  useEffect(() => { void check(); }, []);

  const install = async () => {
    if (!window.confirm('Termik закроется для обновления. Все активные подключения и туннели будут прерваны. Продолжить?')) return;
    setBusy(true); setProgress(0); setError('');
    try { await backend.installUpdate(); }
    catch (e) { setError(String(e)); setBusy(false); setProgress(null); }
  };

  return <div className="space-y-4 text-slate-700 dark:text-slate-200">
    <h3 className="text-sm font-semibold">Обновления Termik</h3>
    <p>Текущая версия: v{appInfo?.version} · {appInfo?.isPortable ? 'Portable' : 'Установленная версия'}</p>
    <label className="flex items-center gap-2">
      <input type="checkbox" checked={settings.autoUpdateCheck} onChange={async e => {
        try { await updateSettings({ ...settings, autoUpdateCheck: e.target.checked }); }
        catch (err) { pushToast(String(err), 'error'); }
      }} /> Проверять обновления раз в сутки
    </label>
    <p className="text-slate-500">Проверка сообщает о новой версии. Установка начинается только по вашей команде.</p>
    {error && <p className="text-red-500 break-words">{error}</p>}
    {release && <div className="space-y-2">
      <p className="font-medium">{release.newer ? `Доступна версия ${release.tag_name}` : `Обновление не требуется (GitHub: ${release.tag_name})`}</p>
      <pre className="whitespace-pre-wrap break-words max-h-56 overflow-y-auto rounded-lg bg-slate-100 dark:bg-surface-900 p-3 font-sans">{releaseChanges(release.body || '')}</pre>
    </div>}
    {progress !== null && <p>Загрузка и проверка: {progress}%</p>}
    <div className="flex flex-wrap gap-2">
      <button disabled={busy} onClick={() => void check()} className="px-3 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 disabled:opacity-40">Проверить обновления</button>
      {busy && progress !== null && <button onClick={() => void backend.cancelUpdate()} className="px-3 py-2 rounded-xl bg-slate-200 dark:bg-slate-800">Отменить загрузку</button>}
      <button disabled={busy} onClick={() => void backend.openUpdatesPage()} className="px-3 py-2 rounded-xl bg-slate-200 dark:bg-slate-800 disabled:opacity-40">Открыть GitHub</button>
      {release?.newer && <button disabled={busy} onClick={() => void install()} className="px-3 py-2 rounded-xl bg-blue-600 text-white disabled:opacity-40">Установить обновление</button>}
    </div>
    <p className="text-slate-500">После установки Termik перезапустится. Portable-версия сохранит папку data; для установленной версии может потребоваться подтверждение администратора.</p>
  </div>;
};
