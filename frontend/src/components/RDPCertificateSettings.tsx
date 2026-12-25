import React, { useState } from 'react';
import { backend } from '../api/backend';
import { useTermikStore } from '../store/useTermikStore';

export const RDPCertificateSettings: React.FC = () => {
  const { settings, updateSettings } = useTermikStore();
  const [thumbprint, setThumbprint] = useState(settings.rdpSigningThumbprint || '');
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');
  const [confirm, setConfirm] = useState(false);
  const [scope, setScope] = useState<'user' | 'computer'>('user');
  const save = async (value: string) => {
    await updateSettings({ ...settings, rdpSigningThumbprint: value.trim() });
  };
  const create = async () => {
    setBusy(true); setMessage(''); setConfirm(false);
    try {
      const value = await backend.createRDPSigningCertificate();
      setThumbprint(value);
      await save(value);
      setMessage('Сертификат создан и сохранён в настройках Termik.');
    } catch (error) { setMessage(`Не удалось создать или сохранить сертификат: ${String(error)}`); }
    finally { setBusy(false); }
  };
  const trust = async () => {
    setBusy(true); setMessage('');
    try {
      if (scope === 'computer') await backend.trustRDPSigningCertificateForComputer(thumbprint);
      else await backend.trustRDPSigningCertificate(thumbprint);
      setConfirm(false);
      setMessage('Доверие настроено.');
    } catch (error) { setMessage(`Не удалось настроить доверие: ${String(error)}. Если доступ к политике запрещён, выберите доверие для всего компьютера.`); }
    finally { setBusy(false); }
  };
  return <section className="space-y-4 text-slate-700 dark:text-slate-200">
    <h3 className="text-base font-semibold">RDP и сертификат</h3>
    <p>Общий сертификат используется для подключений, в которых включена подпись RDP-файла. Он не проверяет подлинность удалённого сервера.</p>
    <label className="block text-slate-500">Отпечаток сертификата
      <input value={thumbprint} disabled={busy} onChange={(e) => { setConfirm(false); setThumbprint(e.target.value); }} className="mt-1 w-full rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-surface-900 px-3 py-2 font-mono" />
    </label>
    <div className="flex flex-wrap gap-2">
      <button type="button" disabled={busy} onClick={() => void create()} className="rounded-lg bg-blue-600 px-3 py-2 text-white disabled:opacity-50">Создать сертификат Termik</button>
      <button type="button" disabled={busy || !thumbprint.trim()} onClick={() => setConfirm(true)} className="rounded-lg border border-slate-300 dark:border-slate-600 px-3 py-2 disabled:opacity-50">Настроить доверие</button>
      <button type="button" disabled={busy} onClick={() => { setBusy(true); void save(thumbprint).then(() => setMessage('Настройки сохранены.')).catch((e) => setMessage(String(e))).finally(() => setBusy(false)); }} className="rounded-lg border border-slate-300 dark:border-slate-600 px-3 py-2 disabled:opacity-50">Сохранить</button>
    </div>
    {confirm && <div className="space-y-3 rounded-lg border border-amber-400 p-3 text-amber-700 dark:text-amber-300">
      <label className="block">Область доверия<select disabled={busy} value={scope} onChange={(e) => setScope(e.target.value as 'user' | 'computer')} className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2 py-2 text-slate-900"><option value="user">Текущий пользователь</option><option value="computer">Весь компьютер (потребуется UAC)</option></select></label>
      <p>Сертификат будет добавлен в доверенные корневые сертификаты {scope === 'computer' ? 'всего компьютера' : 'текущего пользователя'} и в список издателей RDP. Корневое доверие действует и за пределами Termik. Подписанные этим сертификатом RDP-файлы смогут автоматически включать запрошенный доступ к дискам и другим ресурсам.</p>
      <div className="flex gap-2"><button type="button" disabled={busy} onClick={() => void trust()} className="rounded-lg bg-amber-600 px-3 py-2 text-white disabled:opacity-50">{busy ? 'Настройка…' : 'Подтвердить'}</button><button type="button" disabled={busy} onClick={() => setConfirm(false)} className="rounded-lg border border-amber-500 px-3 py-2">Отмена</button></div>
    </div>}
    {message && <p role="status">{message}</p>}
  </section>;
};
