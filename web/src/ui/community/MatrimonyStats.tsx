import { useEffect, useState } from 'react';
import { memberAPI } from './shared';

type Stats = { published_profiles: number; likes: number; matches: number; conversations: number; members_with_picks: number; going_well: number; still_talking: number; not_right: number; open_reports: number; overdue_reports: number };

/** How matrimony is doing over 30 days, judged by two-way conversations
 *  rather than time spent scrolling. */
export function MatrimonyStats() {
  const [s, setS] = useState<Stats>(), [error, setError] = useState('');
  useEffect(() => { memberAPI<Stats[]>('/api/admin/matrimony-stats').then(r => setS(r[0])).catch(e => setError(e.message)); }, []);
  if (error) return <p role="alert" className="form-error">{error}</p>;
  if (!s) return <p className="muted">Loading…</p>;
  const rate = (a: number, b: number) => b ? `${Math.round((a / b) * 100)}%` : '–';
  const tiles: [string, string | number, string][] = [
    ['Published profiles', s.published_profiles, 'active and not hidden'],
    ['Likes (30 days)', s.likes, ''],
    ['Matches (30 days)', s.matches, `${rate(s.matches, s.likes)} of likes`],
    ['Two-way conversations', s.conversations, `${rate(s.conversations, s.matches)} of matches`],
    ['Members given picks', s.members_with_picks, 'last 30 days'],
    ['Feedback', `${s.going_well} · ${s.still_talking} · ${s.not_right}`, 'going well · talking · not right'],
    ['Open reports', s.open_reports, s.overdue_reports ? `${s.overdue_reports} past the deadline` : 'none overdue'],
  ];
  return (
    <section className="card matrimony-stats" aria-label="Matrimony statistics">
      <h2>Matrimony, last 30 days</h2>
      <div className="stats-grid">{tiles.map(([l, v, n]) => <div key={l} className={'stat' + (l === 'Open reports' && s.overdue_reports ? ' stat--alert' : '')}><span className="muted small">{l}</span><b>{v}</b>{n && <span className="muted small">{n}</span>}</div>)}</div>
    </section>
  );
}
