import React, { useEffect, useId, useMemo, useRef, useState } from 'react';
import type { BitwardenItemSummary } from '../types/models';

interface Props {
  items: BitwardenItemSummary[];
  value: string;
  onChange: (id: string) => void;
}

export const VaultItemPicker: React.FC<Props> = ({ items, value, onChange }) => {
  const [query, setQuery] = useState('');
  const [organization, setOrganization] = useState('all');
  const [collection, setCollection] = useState('all');
  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(0);
  const containerRef = useRef<HTMLDivElement>(null);
  const listId = useId();
  useEffect(() => {
    if (!open) return;
    const closeOutside = (event: PointerEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) { setOpen(false); setQuery(''); }
    };
    document.addEventListener('pointerdown', closeOutside);
    return () => document.removeEventListener('pointerdown', closeOutside);
  }, [open]);
  const orgKey = (item: BitwardenItemSummary) => item.organizationId || 'personal';
  const orgLabel = (item: BitwardenItemSummary) => item.organizationId ? (item.organizationName || `Организация ${item.organizationId.slice(0, 8)}`) : 'Личный сейф';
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
  const searchQuery = query.trim().toLocaleLowerCase();
  const filtered = items.filter((item) => {
    const searchable = [item.name, item.username, item.uri, orgLabel(item), ...(item.collections || []).map((c) => c.name)];
    return (organization === 'all' || orgKey(item) === organization) &&
      (collection === 'all' || (item.collections || []).some((c) => c.id === collection)) &&
      searchable.some((s) => (s || '').toLocaleLowerCase().includes(searchQuery));
  });
  const selected = items.find((item) => item.id === value);
  const groups = new Map<string, { label: string; items: BitwardenItemSummary[] }>();
  filtered.forEach((item) => {
    const key = orgKey(item);
    if (!groups.has(key)) groups.set(key, { label: orgLabel(item), items: [] });
    groups.get(key)!.items.push(item);
  });
  const ordered = [...groups.values()].flatMap((group) => group.items);
  const indexById = new Map(ordered.map((item, index) => [item.id, index] as const));
  const choose = (id: string) => { onChange(id); setOpen(false); setQuery(''); setActiveIndex(0); };
  const safeIndex = Math.min(activeIndex, Math.max(ordered.length - 1, 0));
  useEffect(() => {
    if (!open || ordered.length === 0) return;
    const list = document.getElementById(listId);
    const row = document.getElementById(`${listId}-${safeIndex}`);
    if (!list || !row) return;
    const top = row.getBoundingClientRect().top - list.getBoundingClientRect().top + list.scrollTop;
    if (top < list.scrollTop) list.scrollTop = top;
    else if (top + row.offsetHeight > list.scrollTop + list.clientHeight) list.scrollTop = top + row.offsetHeight - list.clientHeight;
  }, [open, safeIndex, listId, ordered.length]);
  const onKeyDown = (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.key === 'Escape' && open) { event.preventDefault(); setOpen(false); setQuery(''); }
    else if (event.key === 'ArrowDown') { event.preventDefault(); if (!open) { setOpen(true); setActiveIndex(0); } else setActiveIndex((i) => Math.min(i + 1, Math.max(ordered.length - 1, 0))); }
    else if (event.key === 'ArrowUp' && open) { event.preventDefault(); setActiveIndex((i) => Math.max(i - 1, 0)); }
    else if (event.key === 'Enter' && open) { event.preventDefault(); if (ordered[safeIndex]) choose(ordered[safeIndex].id); }
  };
  const inputClass = 'w-full rounded-lg bg-white dark:bg-surface-850 border border-slate-300 dark:border-slate-700 px-2.5 py-1.5 text-slate-900 dark:text-slate-100';
  return <div ref={containerRef} onBlur={(event) => {
    if (event.relatedTarget instanceof Node && !event.currentTarget.contains(event.relatedTarget)) {
      setOpen(false);
      setQuery('');
    }
  }} className="space-y-2">
    <div className="flex gap-2">
      <input type="text" role="combobox" aria-expanded={open} aria-controls={listId} aria-autocomplete="list" aria-activedescendant={open && ordered[safeIndex] ? `${listId}-${safeIndex}` : undefined} value={open ? query : (selected ? `${selected.name}${selected.username ? ` (${selected.username})` : ''}` : '')}
        onFocus={() => {
          if (!open) {
            setOpen(true);
            setActiveIndex(0);
          }
        }}
        onChange={(event) => { setQuery(event.target.value); setOpen(true); setActiveIndex(0); }}
        onKeyDown={onKeyDown} placeholder={value && !selected ? 'Выбранная запись недоступна — найдите другую' : 'Найти и выбрать запись...'} aria-label="Найти и выбрать запись Vaultwarden или Bitwarden" className={inputClass} />
      {value && <button type="button" onClick={() => choose('')} aria-label="Очистить выбранную запись" className="rounded-lg border border-slate-300 dark:border-slate-700 px-3 text-slate-500">×</button>}
    </div>
    {open && <div className="space-y-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-surface-900 p-2">
    <div className="grid grid-cols-2 gap-2">
      <select aria-label="Организация" value={organization} onChange={(e) => { setOrganization(e.target.value); setCollection('all'); setActiveIndex(0); }} className={inputClass}><option value="all">Все организации</option>{organizations.map(([id, name]) => <option key={id} value={id}>{name}</option>)}</select>
      <select aria-label="Коллекция" value={collection} onChange={(e) => { setCollection(e.target.value); setActiveIndex(0); }} className={inputClass}><option value="all">Все коллекции</option>{collections.map(([id, name]) => <option key={id} value={id}>{name}</option>)}</select>
    </div>
    <div id={listId} role="listbox" aria-label="Подходящие записи" className="max-h-48 overflow-y-auto">
      {[...groups.entries()].map(([id, group]) => <div key={id} role="group" aria-label={group.label}>
        <div className="px-2 pt-2 pb-1 text-slate-500 font-medium">{group.label}</div>
        {group.items.map((item) => {
          const index = indexById.get(item.id)!;
          const highlight = index === safeIndex ? 'bg-blue-100 dark:bg-blue-900/40' : 'hover:bg-slate-100 dark:hover:bg-slate-800';
          return <div key={item.id} id={`${listId}-${index}`} role="option" aria-selected={item.id === value}
            onMouseDown={(event) => event.preventDefault()} onClick={() => choose(item.id)}
            className={`cursor-pointer rounded-lg px-2 py-1.5 ${highlight}`}>
            <div>{item.name}{item.username ? ` (${item.username})` : ''}</div>
            <div className="text-slate-500">{item.hasSshKey ? 'SSH-ключ' : item.hasPassword ? 'Пароль' : 'Запись'}{item.collections?.length ? ` · ${item.collections.map((c) => c.name).join(', ')}` : ''}</div>
          </div>;
        })}
      </div>)}
      {ordered.length === 0 && <p className="px-2 py-2 text-slate-500">Записи не найдены</p>}
    </div>
    <p className="text-slate-500">Найдено записей: {filtered.length}</p>
    </div>}
  </div>;
};
