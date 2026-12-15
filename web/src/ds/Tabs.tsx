import type { ReactNode } from 'react';

export type TabItem<K extends string> = { id: K; label: ReactNode; count?: number };

/** One tab style everywhere. Tabs are links (`#section/tab`) so the back
 *  button and shared links work; `onSelect` is called as well. Tabs listed in
 *  `more` fold into a "More" menu on narrow screens. */
export function Tabs<K extends string>({ items, active, base, onSelect, label, more = [] }: { items: TabItem<K>[]; active: K; base?: string; onSelect?: (id: K) => void; label: string; more?: K[] }) {
  const extra = items.filter(t => more.includes(t.id));
  const cls = (t: TabItem<K>) => 'ds-tabs__tab' + (more.includes(t.id) ? ' ds-tabs__tab--more' : '');
  return (
    <div className={'ds-tabs-wrap' + (extra.length ? ' ds-tabs-wrap--more' : '')}>
      <nav className="ds-tabs" aria-label={label} role="tablist">
        {items.map(t => base ? (
          <a key={t.id} role="tab" className={cls(t)} aria-selected={t.id === active} href={`#${base}/${t.id}`} onClick={() => onSelect?.(t.id)}>
            {t.label}{!!t.count && <span className="ds-count" aria-label={`${t.count} new`}>{t.count}</span>}
          </a>
        ) : (
          <button key={t.id} type="button" role="tab" className={cls(t)} aria-selected={t.id === active} onClick={() => onSelect?.(t.id)}>
            {t.label}{!!t.count && <span className="ds-count" aria-label={`${t.count} new`}>{t.count}</span>}
          </button>
        ))}
      </nav>
      {extra.length > 0 && (
        <label className={'ds-tabs__more' + (more.includes(active) ? ' ds-tabs__more--active' : '')}>
          <span className="sr-only">More sections</span>
          <select value={more.includes(active) ? active : ''} onChange={e => {
            const id = e.target.value as K;
            if (!id) return;
            onSelect?.(id);
            if (base) location.hash = `${base}/${id}`;
          }}>
            <option value="" disabled>More ▾</option>
            {extra.map(t => <option key={t.id} value={t.id}>{typeof t.label === 'string' ? t.label : t.id}</option>)}
          </select>
        </label>
      )}
    </div>
  );
}

/** A small set of mutually exclusive view options (chart style, units). */
export function Segmented<K extends string>({ options, value, onChange, label }: { options: [K, ReactNode][]; value: K; onChange: (v: K) => void; label: string }) {
  return (
    <div className="ds-seg" role="group" aria-label={label}>
      {options.map(([k, l]) => <button key={k} type="button" aria-pressed={k === value} onClick={() => onChange(k)}>{l}</button>)}
    </div>
  );
}
