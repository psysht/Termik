import React, { useEffect, useState } from 'react';
import { backend } from '../api/backend';
import type { RDPConfig } from '../types/models';

type Section = 'general' | 'display' | 'resources' | 'security' | 'advanced';

interface Props {
  value: RDPConfig;
  onChange: (value: RDPConfig) => void;
}

const fieldClass = 'w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100';

export const RDPSettings: React.FC<Props> = ({ value, onChange }) => {
  const [section, setSection] = useState<Section>('general');
  const [availableDrives, setAvailableDrives] = useState<string[]>([]);
  const [driveError, setDriveError] = useState('');
  useEffect(() => {
    if (section !== 'resources' || value.driveMode !== 'selected') return;
    let active = true;
    setDriveError('');
    void backend.listRDPDrives().then((drives) => { if (active) setAvailableDrives(drives || []); }).catch(() => { if (active) setDriveError('Не удалось получить список дисков Windows.'); });
    return () => { active = false; };
  }, [section, value.driveMode]);
  const change = (patch: Partial<RDPConfig>) => onChange({ ...value, ...patch });
  return (
    <div className="rounded-xl bg-slate-50 dark:bg-surface-900/80 border border-slate-200 dark:border-slate-800 p-3.5 space-y-3">
      <div className="font-semibold text-slate-700 dark:text-slate-200">Параметры RDP</div>
      <div role="group" aria-label="Разделы параметров RDP" className="flex gap-1 overflow-x-auto border-b border-slate-200 dark:border-slate-700">
        {([
          ['general', 'Общие'], ['display', 'Экран'], ['resources', 'Локальные ресурсы'], ['advanced', 'Дополнительно'], ['security', 'Безопасность'],
        ] as Array<[Section, string]>).map(([id, label]) => (
          <button key={id} type="button" aria-pressed={section === id} onClick={() => setSection(id)} className={`shrink-0 px-3 py-2 border-b-2 ${section === id ? 'border-blue-500 text-blue-500' : 'border-transparent text-slate-500 hover:text-slate-700 dark:hover:text-slate-200'}`}>{label}</button>
        ))}
      </div>
      {section === 'general' && <div className="space-y-2">
        <p className="text-slate-500">Адрес компьютера и учётные данные задаются выше, в настройках подключения.</p>
        <label className="block text-slate-500">Домен (необязательно)
          <input type="text" value={value.domain} onChange={(e) => change({ domain: e.target.value })} placeholder="CORP" className={`${fieldClass} mt-1 font-mono`} />
        </label>
      </div>}
      {section === 'display' && <div className="space-y-3 text-slate-600 dark:text-slate-300">
        <label className="flex items-center gap-2"><input type="checkbox" checked={value.fullScreen} onChange={(e) => change({ fullScreen: e.target.checked })} />Полный экран</label>
        {!value.fullScreen && <div className="grid grid-cols-2 gap-3">
          <label className="text-slate-500">Ширина<input type="number" min={1} value={value.width} onChange={(e) => change({ width: Number(e.target.value) })} className={`${fieldClass} mt-1 font-mono`} /></label>
          <label className="text-slate-500">Высота<input type="number" min={1} value={value.height} onChange={(e) => change({ height: Number(e.target.value) })} className={`${fieldClass} mt-1 font-mono`} /></label>
        </div>}
        <label className="flex items-center gap-2"><input type="checkbox" checked={value.useAllMonitors} onChange={(e) => change({ useAllMonitors: e.target.checked })} />Использовать все мониторы</label>
      </div>}
      {section === 'resources' && <div className="space-y-3 text-slate-600 dark:text-slate-300">
        <label className="block text-slate-500">Воспроизведение звука
          <select value={value.audioMode} onChange={(e) => change({ audioMode: Number(e.target.value) })} className={`${fieldClass} mt-1`}><option value={0}>На этом компьютере</option><option value={1}>На удалённом компьютере</option><option value={2}>Не воспроизводить</option></select>
        </label>
        <p className="text-slate-500">Локальные устройства и ресурсы, доступные в удалённом сеансе:</p>
        <label className="flex items-center gap-2"><input type="checkbox" checked={value.redirectClipboard} onChange={(e) => change({ redirectClipboard: e.target.checked })} />Буфер обмена</label>
        <label className="flex items-center gap-2"><input type="checkbox" ref={(node) => { if (node) node.indeterminate = value.redirectPrinters === null; }} aria-checked={value.redirectPrinters === null ? 'mixed' : value.redirectPrinters} checked={value.redirectPrinters ?? false} onChange={(e) => change({ redirectPrinters: e.target.checked })} />Принтеры</label>
        {value.redirectPrinters === null && <p className="text-slate-500">Принтеры: используется поведение Windows по умолчанию. Включите флажок, чтобы явно разрешить перенаправление.</p>}
        {value.redirectPrinters !== null && <button type="button" className="text-blue-500" onClick={() => change({ redirectPrinters: null })}>Принтеры: использовать настройки Windows</button>}
        <label className="block text-slate-500">Проброс дисков
          <select value={value.driveMode} onChange={(e) => change({ driveMode: e.target.value as RDPConfig['driveMode'], redirectDrives: e.target.value !== 'none' })} className={`${fieldClass} mt-1`}><option value="none">Не пробрасывать</option><option value="all">Все диски</option><option value="selected">Выбранные диски</option></select>
        </label>
        {value.driveMode === 'selected' && <div className="space-y-2">
          {driveError && <p role="alert" className="text-red-500">{driveError}</p>}
          {[...new Set([...availableDrives, ...value.selectedDrives])].sort().map((drive) => <label key={drive} className="flex items-center gap-2"><input type="checkbox" checked={value.selectedDrives.includes(drive)} onChange={(e) => change({ selectedDrives: e.target.checked ? [...value.selectedDrives, drive] : value.selectedDrives.filter((v) => v !== drive) })} />{drive}{!availableDrives.includes(drive) && ' (сейчас недоступен)'}</label>)}
          <p className="text-slate-500">Выберите хотя бы один диск. Буквы съёмных и сетевых дисков могут измениться.</p>
        </div>}
        <label className="flex items-center gap-2"><input type="checkbox" checked={value.redirectSmartCards} onChange={(e) => change({ redirectSmartCards: e.target.checked })} />Смарт-карты и USB-токены</label>
        <label className="flex items-center gap-2"><input type="checkbox" checked={value.redirectUsb} onChange={(e) => change({ redirectUsb: e.target.checked })} />Другие USB-устройства (RemoteFX)</label>
      </div>}
      {section === 'security' && <div className="space-y-3 text-slate-600 dark:text-slate-300">
        <label className="flex items-center gap-2"><input type="checkbox" checked={value.enableNla} onChange={(e) => change({ enableNla: e.target.checked })} />Проверка подлинности на уровне сети (NLA)</label>
        <label className="flex items-center gap-2"><input type="checkbox" checked={value.ignoreCertWarning} onChange={(e) => change({ ignoreCertWarning: e.target.checked })} />Подключаться без проверки подлинности удалённого компьютера</label>
        {value.ignoreCertWarning && <p className="text-amber-600 dark:text-amber-400">Проверка подлинности сервера отключена. Это не управляет предупреждением об издателе RDP-файла.</p>}
        {!value.ignoreCertWarning && <p className="text-slate-500">Windows проверит сервер и предупредит, если не сможет подтвердить его подлинность. При подключении через SSH-туннель имя в сертификате может не совпадать с адресом подключения.</p>}
        {value.signingMode === 'legacy' ? <div className="space-y-2">
          <p className="break-all text-amber-600 dark:text-amber-400">Пока используется сертификат из прежней тестовой версии: {value.signingThumbprint}. Перенесите его в общие настройки и переключите подключение на общий сертификат.</p>
          <div className="flex flex-wrap gap-2"><button type="button" className="text-blue-500" onClick={() => change({ signingMode: 'global' })}>Использовать общий сертификат</button><button type="button" className="text-blue-500" onClick={() => change({ signingMode: 'none' })}>Отключить подпись</button></div>
        </div> : <label className="flex items-center gap-2"><input type="checkbox" checked={value.signingMode === 'global'} onChange={(e) => change({ signingMode: e.target.checked ? 'global' : 'none' })} />Подписывать RDP-файл общим сертификатом Termik</label>}
        <p className="text-slate-500">Управление сертификатом: настройки Termik → «RDP и сертификат».</p>
      </div>}
      {section === 'advanced' && <div className="space-y-3 text-slate-600 dark:text-slate-300">
        <label className="block text-slate-500">RD Gateway (необязательно)
          <input type="text" value={value.gatewayHost} onChange={(e) => change({ gatewayHost: e.target.value })} placeholder="rdgw.example.ru" className={`${fieldClass} mt-1 font-mono`} />
        </label>
      </div>}
    </div>
  );
};
