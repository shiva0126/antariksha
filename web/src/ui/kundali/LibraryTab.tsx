import { useEffect, useState } from 'react';
import { getLibrary } from '../../api/client';
import type { ChartInput, LibraryResponse } from '../../api/types';
import { Button, Card, Chip, EmptyState, Field, Input, Notice, Skeleton } from '../../ds';
import { useT } from '../../i18n';
import { ReadingLibrary } from '../common/ReadingLibrary';

const topicNames: Record<string, string> = {
  graha_in_house: 'Planets in houses', graha_in_sign: 'Moon signs', yoga: 'Yogas', nakshatra: 'Birth stars',
  dasha: 'Dasha periods', transit: 'Transits', dignity: 'Planet strength',
};

/** The classical books, searchable: each passage gives the plain meaning
 *  first and the translation's own words folded beneath. */
export function LibraryTab({ birth }: { birth: ChartInput }) {
  const t = useT();
  const [q, setQ] = useState('');
  const [typed, setTyped] = useState('');
  const [book, setBook] = useState('');
  const [topic, setTopic] = useState('');
  const [mine, setMine] = useState(false);
  const [offset, setOffset] = useState(0);
  const [data, setData] = useState<LibraryResponse>();
  const [error, setError] = useState('');

  // Search as the member types, after a short pause.
  useEffect(() => { const id = setTimeout(() => { setQ(typed.trim()); setOffset(0); }, 300); return () => clearTimeout(id); }, [typed]);
  useEffect(() => {
    const ctrl = new AbortController();
    setError('');
    getLibrary({ q, book, topic, mine: mine ? birth : undefined, offset }, ctrl.signal)
      .then(setData).catch(e => { if (e.name !== 'AbortError') setError(e.message); });
    return () => ctrl.abort();
  }, [q, book, topic, mine, offset, birth]);

  const pick = (set: (v: string) => void, v: string) => { set(v); setOffset(0); };
  return (
    <>
    <Card title={t('Library')} sub="Brihat Jataka and Brihat Samhita of Varaha Mihira, tr. N. Chidambaram Iyer (1884–85), checked verse by verse. Each passage shows its plain meaning first.">
      <div className="library">
        <Field label="Search the books" hint="For example: Saturn 7th, marriage, Rohini, Jupiter transit">
          <Input type="search" value={typed} onChange={e => setTyped(e.target.value)} placeholder="Search…" maxLength={100} />
        </Field>
        <div className="library-filters" role="group" aria-label="Filters">
          <Chip tone={mine ? 'accent' : 'neutral'} onClick={() => { setMine(v => !v); setOffset(0); }}>{mine ? '✓ ' : ''}{t('For my chart')}</Chip>
          <Chip tone={book === '' ? 'accent' : 'neutral'} onClick={() => pick(setBook, '')}>All books</Chip>
          {data?.books.map(b => <Chip key={b.id} tone={book === b.id ? 'accent' : 'neutral'} onClick={() => pick(setBook, b.id)}>{b.title}</Chip>)}
        </div>
        <div className="library-filters" role="group" aria-label="Topics">
          <Chip tone={topic === '' ? 'accent' : 'neutral'} onClick={() => pick(setTopic, '')}>All topics</Chip>
          {data?.topics.map(x => <Chip key={x} tone={topic === x ? 'accent' : 'neutral'} onClick={() => pick(setTopic, x)}>{topicNames[x] ?? x}</Chip>)}
        </div>
        {error && <Notice tone="danger">The library is unavailable: {error}</Notice>}
        {!data && !error && <Skeleton lines={5} />}
        {data && (data.total === 0
          ? <EmptyState title="No passage matches">Try fewer words, or another book or topic.</EmptyState>
          : <>
            <p className="muted small" aria-live="polite">{data.total} passage{data.total === 1 ? '' : 's'}{mine ? ' that apply to this chart' : ''}</p>
            <ul className="library-list">
              {data.passages.map(p => (
                <li key={p.book + p.ref + p.key} className="library-item">
                  <div className="library-head"><b>{p.title}</b><span className="muted small">{p.work} {p.ref}</span></div>
                  {p.plain && <p className="library-plain">{p.plain}</p>}
                  <details>
                    <summary>The book's words</summary>
                    <blockquote className="library-verse">{p.verse}</blockquote>
                  </details>
                </li>
              ))}
            </ul>
            <div className="ds-row">
              {data.offset > 0 && <Button variant="ghost" size="sm" onClick={() => setOffset(Math.max(0, data.offset - 50))}>Previous</Button>}
              {data.offset + data.passages.length < data.total && <Button variant="ghost" size="sm" onClick={() => setOffset(data.offset + 50)}>Next</Button>}
            </div>
          </>)}
      </div>
    </Card>
    <ReadingLibrary />
    </>
  );
}
