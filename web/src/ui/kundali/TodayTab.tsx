import { useEffect, useState } from 'react';
import { getToday } from '../../api/client';
import type { ChartInput, TodayResponse } from '../../api/types';
import { grahaColor, grahaGlyph } from '../../astro/rashi';
import { grahaEnglish, longDate } from '../../astro/format';
import { useMonthName, useNames, useT } from '../../i18n';
import { FestivalChips } from '../panchang/DayDetails';
import { TransitNow } from './TransitNow';
import { ShareButton } from '../common/ShareButton';

/** One plain sentence for the day from tara bala (the Moon's star counted
 *  from the birth star) and chandra bala (its sign counted from the natal
 *  Moon), the two classical checks for a day. */
function dayVerdict(tara: boolean, chandra: boolean): [string, string] {
  if (tara && chandra) return ['good', 'A good day to start new things and make plans.'];
  if (tara) return ['mixed', 'A fair day: good for new starts, but go gently with big decisions.'];
  if (chandra) return ['mixed', 'A steady day: good for routine and work already under way; keep new beginnings for another day.'];
  return ['quiet', 'A quiet day: keep to routine and, if you can, avoid starting important things.'];
}

const ord = (n: number) => n + (n === 1 ? 'st' : n === 2 ? 'nd' : n === 3 ? 'rd' : 'th');

export function TodayTab({ birth }: { birth: ChartInput }) {
  const [data, setData] = useState<TodayResponse>();
  const [error, setError] = useState('');
  const t = useT(), n = useNames(), month = useMonthName();
  useEffect(() => {
    const ctrl = new AbortController();
    getToday(birth, ctrl.signal).then(setData).catch(e => { if (e.name !== 'AbortError') setError(e.message); });
    return () => ctrl.abort();
  }, [birth]);
  if (error) return <p role="alert" className="form-error">{error}</p>;
  if (!data) return <div className="card loading-card">Reading today's sky…</div>;
  const p = data.panchang, d = data.dasha;
  const [tone, verdict] = dayVerdict(data.tara_bala.favourable, data.chandra_bala.favourable);
  return (
    <div className="today">
      <article className={'card today-verdict today-verdict--' + tone}>
        <p className="kicker">{t('Today')} · {longDate(p.date)}</p>
        <h2>{verdict}</h2>
        {data.sade_sati.active && <p>Saturn's 7½-year Sade Sati is running: a time for patience and steady effort.</p>}
        <ShareButton text={`Today's panchang: ${p.tithi.name}, ${p.nakshatra.name} nakshatra.`} url="https://astrisk.space/panchang" label="Share today's panchang" />
        <p className="muted small">You are in {grahaEnglish(d.maha ?? '')}'s main period, with {grahaEnglish(d.antara ?? '')}'s sub-period until {longDate(d.to)}. <a href="#kundali/dasha">Timing for the coming months →</a></p>
      </article>
      {data.week && data.week.length > 0 && (
        <article className="card today-week" aria-label="Your week">
          <h3>Your week</h3>
          <ol className="week-strip">{data.week.map(w => { const [tone] = dayVerdict(w.tara_good, w.chandra_good); return (
            <li key={w.date} className={'week-day week-day--' + tone} title={`${w.tara} tara (${w.moon_nakshatra}); Moon ${ord(w.chandra_house)} from yours`}>
              <b>{new Date(w.date + 'T12:00:00').toLocaleDateString(undefined, { weekday: 'short' })}</b>
              <span className="small">{new Date(w.date + 'T12:00:00').getDate()}</span>
              <span className="week-word">{tone === 'good' ? 'Good' : tone === 'mixed' ? 'Fair' : 'Quiet'}</span>
            </li>); })}</ol>
          <p className="muted small">Good: a fine day to start things. Fair: go gently with big decisions. Quiet: keep to routine. Read from the Moon each morning, for reflection, not certainty.</p>
        </article>
      )}
      <details className="today-why"><summary>Why: the Moon today, read from your birth star and Moon sign</summary>
      <div className="grid-3">
        <article className="card">
          <p className="kicker">{t('Today')} · {longDate(p.date)}</p>
          <h3>{n(p.vaara)} · {n(p.tithi.name)}</h3>
          <p>{n(p.paksha)} {t('paksha')} · {n(month(p.lunar_month, p.paksha))} {t('month')}</p>
          <p className="muted small">{t('Nakshatra')} {n(p.nakshatra.name)} until {p.nakshatra.ends_at} · {t('Sunrise')} {p.sunrise} · {t('Sunset')} {p.sunset}</p>
          <FestivalChips names={p.festivals} />
        </article>
        <article className={'card bala ' + (data.tara_bala.favourable ? 'good' : 'bad')}>
          <p className="kicker">Tara bala</p>
          <h3>{data.tara_bala.name} <small>({data.tara_bala.number})</small></h3>
          <p>The Moon is in {n(data.tara_bala.moon_nakshatra)}, the {ord(data.tara_bala.number)} tara from your birth star. It is {data.tara_bala.favourable ? 'favourable' : 'unfavourable'} for new beginnings today.</p>
        </article>
        <article className={'card bala ' + (data.chandra_bala.favourable ? 'good' : 'bad')}>
          <p className="kicker">Chandra bala</p>
          <h3>{ord(data.chandra_bala.house)} from your Moon</h3>
          <p>The Moon transits {n(data.chandra_bala.moon_sign)}, which is {data.chandra_bala.favourable ? 'supportive' : 'less supportive'} for your mind and plans today.</p>
        </article>
      </div>
      </details>
      <div className="grid-2">
        <article className="card">
          <h3>Running periods</h3>
          <dl className="kv">
            <div><dt>Mahadasha</dt><dd>{grahaEnglish(d.maha ?? '')}</dd></div>
            <div><dt>Antardasha</dt><dd>{grahaEnglish(d.antara ?? '')} · until {longDate(d.to)}</dd></div>
            {d.pratyantara && <div><dt>Pratyantardasha</dt><dd>{grahaEnglish(d.pratyantara)}</dd></div>}
            <div><dt>Sade Sati</dt><dd>{data.sade_sati.active ? ['', 'Rising phase', 'Peak phase', 'Setting phase'][data.sade_sati.phase] : 'Not running'}</dd></div>
          </dl>
        </article>
        <article className="card">
          <h3>Coming up</h3>
          {data.upcoming.length === 0 ? <p className="muted">No festivals in the next two weeks.</p> :
            <ul className="upcoming">{data.upcoming.map(u => <li key={u.date}><b>{longDate(u.date)}</b><FestivalChips names={u.festivals} /></li>)}</ul>}
        </article>
      </div>
      <TransitNow birth={birth} />
      <details className="card table-card today-planets"><summary>Planets now (gochar): details</summary>
        <p className="muted table-caption">Planets now (gochar), counted from your natal Lagna and Moon</p>
        <div className="table-scroll">
          <table className="planet-table">
            <thead><tr><th>Graha</th><th>Transit sign</th><th>Nakshatra</th><th>From Lagna</th><th>From Moon</th></tr></thead>
            <tbody>{data.transits.map(g => (
              <tr key={g.id}><td><span style={{ color: grahaColor[g.id] }} aria-hidden>{grahaGlyph[g.id]}</span> {n(g.name)} <small>{grahaEnglish(g.id)}</small></td>
                <td>{n(g.rashi)} {g.degree.toFixed(1)}°{g.retrograde && g.id !== 'rahu' && g.id !== 'ketu' ? ' ℞' : ''}</td><td>{n(g.nakshatra)}</td>
                <td className="num">{ord(g.house_from_lagna)}</td><td className="num">{ord(g.house_from_moon)}</td></tr>
            ))}</tbody>
          </table>
        </div>
      </details>
    </div>
  );
}
