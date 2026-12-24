import React, { useMemo, useState } from 'react';
import type { VaultwardenItemSummary } from '../types/models';

interface Props {
  items: VaultwardenItemSummary[];
  value: string;
  onChange: (id: string) => void;
}

export const VaultItemPicker: React.FC<Props> = ({ items, value, onChange }) => {
  const [query, setQuery] = useState('');
  const [organization, setOrganization] = useState('all');
  const [collection, setCollection] = useState('all');
  const orgKey = (item: VaultwardenItemSummary) => item.organizationId || 'personal';
  const orgLabel = (item: VaultwardenItemSummary) => item.organizationId ? (item.organizationName || `Организация ${item.organizationId.slice(0, 8)}`) : 'Личный сейф';
  const organizations = useMemo(() => {
    const groups = new Map<string, string>();
    items.forEach((item) => groups.set(orgKey(item), orgLabel(item)));
    return [...groups].sort((a, b) => a[1].localeCompare(b[1], 'ru'));
  }, [items]);
  const collections = useMemo(() => {
    const groups = new Map<string, string>();
    items.filter((item) => organization === 'all' || orgKey(item) === organization).forEach((item) => (item.collections || []).forEach((c) => groups.set(c.id, c.name)));
    return [...groups].sort((a, b) => a[1].localeCompare(b[1], 'ru'));
  }, [items, organization]);
  const filtered = items.filter((item) => {
    const q = query.trim().toLocaleLowerCase();
    const searchable = [item.name, item.username, item.uri, orgLabel(item), ...(item.collections || []).map((c) => c.name)];
    return (organization === 'all' || orgKey(item) === organization) &&
      (collection === 'all' || (item.collections || []).some((c) => c.id === collection)) &&
      searchable.some((s) => (s || '').toLocaleLowerCase().includes(q));
  });
  const selected = items.find((item) => item.id === value);
  const groups = new Map<string, { label: string; items: VaultwardenItemSummary[] }>();
  filtered.forEach((item) => {
    const key = orgKey(item);
    if (!groups.has(key)) groups.set(key, { label: orgLabel(item), items: [] });
    groups.get(key)!.items.push(item);
  });
  const inputClass = 'w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100';
  return <div className="space-y-2">
    <input type="search" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Название, логин, адрес, организация или коллекция" aria-label="Поиск записи Vaultwarden или Bitwarden" className={inputClass} />
    <div className="grid grid-cols-2 gap-2">
      <select aria-label="Организация" value={organization} onChange={(e) => { setOrganization(e.target.value); setCollection('all'); }} className={inputClass}><option value="all">Все организации</option>{organizations.map(([id, name]) => <option key={id} value={id}>{name}</option>)}</select>
      <select aria-label="Коллекция" value={collection} onChange={(e) => setCollection(e.target.value)} className={inputClass}><option value="all">Все коллекции</option>{collections.map(([id, name]) => <option key={id} value={id}>{name}</option>)}</select>
    </div>
    <select value={value} onChange={(e) => onChange(e.target.value)} className={inputClass} aria-label="Запись Vaultwarden или Bitwarden">
      <option value="">Выберите запись...</option>
      {selected && !filtered.some((item) => item.id === value) && <option value={value}>{selected.name} (текущий выбор вне фильтра)</option>}
      {[...groups.entries()].map(([id, group]) => <optgroup key={id} label={group.label}>{group.items.map((item) => <option key={item.id} value={item.id}>{item.name}{item.username ? ` (${item.username})` : ''}{item.hasSshKey ? ' [SSH-ключ]' : item.hasPassword ? ' [Пароль]' : ''}{item.collections?.length ? ` — ${item.collections.map((c) => c.name).join(', ')}` : ''}</option>)}</optgroup>)}
    </select>
    <p className="text-slate-500">Найдено записей: {filtered.length}</p>
  </div>;
};
