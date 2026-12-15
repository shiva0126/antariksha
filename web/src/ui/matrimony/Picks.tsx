import { useEffect, useState } from 'react';
import { useT } from '../../i18n';
import { Dialog } from '../common/Dialog';
import { memberAPI } from '../community/shared';
import { Compare } from './Compare';
import { ProfileCard } from './Discover';
import { displayName, type Candidate, type LikesResponse, type PicksResponse } from './types';

/** "It's a match": both liked each other, so chat is open. */
export function MatchDialog({ who, onClose }: { who?: Candidate; onClose: () => void }) {
  return (
    <Dialog open={!!who} onClose={onClose} title="It's a match">
      {who && <div className="mat-match">
        <p>You and <b>{displayName(who)}</b> both expressed interest. You can now chat in the app; your phone number stays private unless you choose to share it.</p>
        <p className="muted small">A good first message mentions something from their biodata. Never send money to anyone you meet here.</p>
        <a className="ds-btn ds-btn--primary" href={'#matrimony/interests'} onClick={onClose}>Open chat</a>
      </div>}
    </Dialog>
  );
}

/** Today's picks: a small set chosen each day, shown one at a time. No
 *  endless deck, no timers; acting on a card moves to the next. */
export function Picks() {
  const t = useT();
  const [data, setData] = useState<PicksResponse>(), [error, setError] = useState(''), [index, setIndex] = useState(0);
  const [match, setMatch] = useState<Candidate>(), [compare, setCompare] = useState<Candidate>();
  useEffect(() => { memberAPI<PicksResponse>('/api/matrimony/picks').then(d => { setData(d); setIndex(Math.max(0, d.items.findIndex(c => c.interest === '' && c.saved !== 'skipped'))); }).catch(e => setError(e.message)); }, []);
  if (error) return <p role="alert" className="form-error">{error}</p>;
  if (!data) return <p className="muted">Choosing today's picks…</p>;
  if (data.needs_profile) return <div className="card"><p>Create your matrimony profile first. Each day you then get a few profiles chosen for you, with the reasons.</p><a href="#matrimony/profile">Create my biodata →</a></div>;
  const items = data.items, done = index >= items.length || items.length === 0;
  const next = (c: Candidate) => {
    setData(d => d && { ...d, items: d.items.map(x => x.id === c.id ? { ...x, ...c } : x) });
    if (c.interest === 'accepted') setMatch(c);
    if (c.interest !== '' || c.saved === 'skipped') setIndex(i => i + 1);
  };
  const tomorrow = new Date(data.next_at).toLocaleString(undefined, { weekday: 'long', hour: 'numeric', minute: '2-digit' });
  return (
    <div className="mat-picks">
      <div className="mat-picks-head">
        <p><b>{t('Today')}</b> · {items.length ? `${Math.min(index + 1, items.length)} of ${items.length}` : 'no picks'}</p>
        <p className="muted small">Chosen for you from shared preferences{data.horoscope_enabled ? ' and the horoscope' : ''}. Two each day are picked without the horoscope, so a number never decides for you.</p>
      </div>
      {done ? (
        <div className="card mat-picks-done">
          <h3>{items.length ? "That's everyone for today" : 'No new profiles today'}</h3>
          <p>New picks arrive {tomorrow}. Meanwhile you can <a href="#matrimony/likes">see who likes you</a> or <a href="#matrimony/discover">browse with filters</a>.</p>
          {items.length > 0 && <button className="ghost" onClick={() => setIndex(0)}>Look through today's picks again</button>}
        </div>
      ) : (
        <>
          {items[index].source === 'beyond_horoscope' && <p className="tag">Picked for shared preferences, not the horoscope</p>}
          {items[index].source === 'family' && <p className="tag tag-good">Suggested by your family</p>}
          <ProfileCard key={items[index].id} c={items[index]} onChanged={next} onCompare={setCompare} />
          <div className="mat-picks-nav">
            <button className="ghost" disabled={index === 0} onClick={() => setIndex(i => i - 1)}>← {t('Previous')}</button>
            <button className="ghost" onClick={() => setIndex(i => i + 1)}>{t('Next')} →</button>
          </div>
        </>
      )}
      <MatchDialog who={match} onClose={() => setMatch(undefined)} />
      <Dialog open={!!compare} onClose={() => setCompare(undefined)} title={compare ? `${t('Compare horoscopes')}: ${displayName(compare)}` : ''}>
        {compare && <Compare peer={compare} />}
      </Dialog>
    </div>
  );
}

/** Everyone who likes you and is waiting for an answer. Free to see. */
export function Likes() {
  const t = useT();
  const [data, setData] = useState<LikesResponse>(), [error, setError] = useState(''), [match, setMatch] = useState<Candidate>(), [compare, setCompare] = useState<Candidate>();
  const load = () => memberAPI<LikesResponse>('/api/matrimony/likes').then(setData).catch(e => setError(e.message));
  useEffect(() => { void load(); }, []);
  if (error) return <p role="alert" className="form-error">{error}</p>;
  if (!data) return <p className="muted">Loading…</p>;
  const changed = (c: Candidate) => {
    if (c.interest === 'accepted') setMatch(c);
    setData(d => d && { ...d, items: d.items.filter(x => x.id !== c.id || (c.interest === '' && c.saved !== 'skipped')).map(x => x.id === c.id ? { ...x, ...c } : x) });
  };
  return (
    <div className="mat-likes">
      <p className="muted">People who expressed interest in you, most compatible first. Like them back to match and chat, or choose Not now. An interest you don't answer quietly expires after 30 days.</p>
      {data.items.length === 0 ? <div className="card"><p>No one is waiting for an answer right now.</p><p><a href="#matrimony/picks">{t('Today')}'s picks →</a></p></div> :
        <div className="mat-grid">{data.items.map(c => (
          <div key={c.id} className="mat-like">
            {c.note && <p className="mat-note">“{c.note}”</p>}
            <ProfileCard c={c} onChanged={changed} onCompare={setCompare} />
          </div>))}</div>}
      <MatchDialog who={match} onClose={() => { setMatch(undefined); void load(); }} />
      <Dialog open={!!compare} onClose={() => setCompare(undefined)} title={compare ? `${t('Compare horoscopes')}: ${displayName(compare)}` : ''}>
        {compare && <Compare peer={compare} />}
      </Dialog>
    </div>
  );
}
