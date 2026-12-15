import { useState } from 'react';
import { ALL_COMMUNITIES, COMMUNITIES } from './communities';

const OTHER = '__other__';

/** Pick a community from the grouped list (Karnataka first), or type one. */
export function CommunityPicker({ value, onChange, label = 'Community / caste (optional)' }: { value?: string; onChange: (v: string) => void; label?: string }) {
  const known = !value || ALL_COMMUNITIES.includes(value);
  const [other, setOther] = useState(!known);
  return (
    <>
      <label className="field"><span>{label}</span>
        <select value={other ? OTHER : value ?? ''} onChange={e => { if (e.target.value === OTHER) { setOther(true); onChange(''); } else { setOther(false); onChange(e.target.value); } }}>
          <option value="">Not shared</option>
          {COMMUNITIES.map(g => <optgroup key={g.region} label={g.region}>{g.items.map(c => <option key={c} value={c}>{c}</option>)}</optgroup>)}
          <option value={OTHER}>Other (type it)</option>
        </select></label>
      {other && <label className="field"><span>Your community</span><input maxLength={100} value={value ?? ''} onChange={e => onChange(e.target.value)} placeholder="As your family writes it" /></label>}
    </>
  );
}

/** Choose any number of communities to look for. */
export function CommunityFilter({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const chosen = value ? value.split(',').filter(Boolean) : [];
  const set = (xs: string[]) => onChange(xs.join(','));
  return (
    <div className="field mat-community-filter">
      <label><span>Community</span>
        <select value="" onChange={e => { const v = e.target.value; if (v && !chosen.includes(v)) set([...chosen, v]); }}>
          <option value="">{chosen.length ? 'Add another…' : 'Any community'}</option>
          {COMMUNITIES.map(g => <optgroup key={g.region} label={g.region}>
            {/* Each family name alone matches all its sub-groups. */}
            {[...new Set(g.items.map(c => c.split(' – ')[0]))].filter(c => g.items.some(i => i.startsWith(c + ' – '))).map(c => <option key={c + '*'} value={c}>{c} (all)</option>)}
            {g.items.map(c => <option key={c} value={c}>{c}</option>)}
          </optgroup>)}
        </select></label>
      {chosen.length > 0 && <ul className="mat-chosen">{chosen.map(c => <li key={c}><span>{c}</span><button type="button" aria-label={`Remove ${c}`} onClick={() => set(chosen.filter(x => x !== c))}>×</button></li>)}</ul>}
    </div>
  );
}
