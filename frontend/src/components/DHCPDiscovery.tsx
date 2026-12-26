import { useEffect, useState } from 'react';
import { backend } from '../api/backend';
import type { DHCPOffer, DHCPProbeAdapter } from '../types/models';

const adapterKey = (adapter: DHCPProbeAdapter) => `${adapter.index}/${adapter.ip}`;
const buttonClass = 'rounded-xl border border-slate-300 px-3 py-2 disabled:opacity-50 dark:border-slate-700';

export function DHCPDiscovery() {
  const [inventory, setInventory] = useState<{ adapters: DHCPProbeAdapter[]; error: string } | null>(null);
  const [selected, setSelected] = useState('');
  const [revision, setRevision] = useState(0);
  const [running, setRunning] = useState(false);
  const [offers, setOffers] = useState<DHCPOffer[] | null>(null);
  const [error, setError] = useState('');
  const adapter = inventory?.adapters.find((entry) => adapterKey(entry) === selected);

  useEffect(() => {
    let active = true;
    void backend.dhcpProbeAdapters().then(
      (adapters) => { if (active) setInventory({ adapters: adapters ?? [], error: '' }); },
      (err) => { if (active) setInventory({ adapters: [], error: String(err) }); },
    );
    return () => { active = false; };
  }, [revision]);

  const search = async () => {
    if (!adapter || running) return;
    setRunning(true);
    setOffers(null);
    setError('');
    try {
      setOffers(await backend.discoverDHCP(adapter.index, adapter.ip) ?? []);
    } catch (err) {
      setError(String(err));
    } finally {
      setRunning(false);
    }
  };

  return (
    <section className="mt-4 max-w-3xl space-y-3 rounded-2xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-surface-850">
      <h2 className="text-sm font-semibold">Активный поиск DHCPv4</h2>
      <p className="text-slate-500">Termik отправит один DHCP-запрос и будет ждать предложения до 10 секунд. На это время понадобится эксклюзивный доступ к UDP 68, поэтому для проверки лучше выбрать тестовый адаптер.</p>
      <label className="block space-y-1">
        <span>Сетевой адаптер</span>
        <select
          value={adapter ? selected : ''}
          disabled={running || !inventory?.adapters.length}
          onChange={(event) => { setSelected(event.target.value); setOffers(null); setError(''); }}
          className="block w-full rounded-lg border border-slate-300 bg-white px-2 py-2 dark:border-slate-700 dark:bg-surface-900"
        >
          <option value="">{inventory ? 'Выберите адаптер и IPv4-адрес' : 'Загрузка адаптеров…'}</option>
          {inventory?.adapters.map((entry) => (
            <option key={adapterKey(entry)} value={adapterKey(entry)}>{entry.name} — {entry.ip}</option>
          ))}
        </select>
      </label>
      <div className="flex flex-wrap gap-2">
        <button type="button" className={buttonClass} disabled={running || !inventory} onClick={() => {
          setInventory(null); setOffers(null); setError(''); setRevision((value) => value + 1);
        }}>Обновить список</button>
        <button type="button" className={buttonClass} disabled={!adapter || running} onClick={() => void search()}>
          {running ? 'Ожидание ответов…' : 'Найти DHCP-серверы'}
        </button>
      </div>
      {(error || inventory?.error) && <p role="alert" className="text-red-600 dark:text-red-400">{error || inventory?.error}</p>}
      {inventory && !inventory.error && inventory.adapters.length === 0 && <p>Подходящие активные IPv4-адаптеры не найдены.</p>}
      {offers && (
        <div className="space-y-2" aria-live="polite">
          <p>{offers.length ? `Ответили серверы: ${offers.length}` : 'За 10 секунд предложений не получено.'}</p>
          {offers.map((offer) => (
            <dl key={offer.server} className="grid grid-cols-2 gap-1 rounded-lg border border-slate-200 p-3 dark:border-slate-700">
              <dt>DHCP-сервер</dt><dd className="font-mono">{offer.server}</dd>
              <dt>Источник пакета</dt><dd className="font-mono">{offer.source}</dd>
              <dt>Предложенный IP</dt><dd className="font-mono">{offer.address}</dd>
              <dt>Маска</dt><dd className="font-mono">{offer.mask || '—'}</dd>
              <dt>Шлюз</dt><dd className="font-mono">{offer.gateway || '—'}</dd>
              <dt>DNS</dt><dd className="break-words font-mono">{offer.dns.join(', ') || '—'}</dd>
            </dl>
          ))}
        </div>
      )}
    </section>
  );
}
