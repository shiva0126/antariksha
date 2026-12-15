import { useEffect, useState } from 'react';
import { useT } from '../../i18n';
import { Notice, PageHeader, Tabs } from '../../ds';
import { FamilyBiodata } from '../community/Biodata';
import { FamilyAssistance } from '../community/FamilyAssistance';
import { memberAPI } from '../community/shared';
import { Discover } from './Discover';
import { Interests } from './Interests';
import { Likes, Picks } from './Picks';
import { ProfileEditor } from './ProfileEditor';
import { Safety } from './Safety';
import type { MyProfile } from './types';
import './matrimony.css';

type Tab = 'picks' | 'likes' | 'discover' | 'interests' | 'profile' | 'family' | 'safety';
const TABS: [Tab, string][] = [['picks', 'Today'], ['likes', 'Likes you'], ['discover', 'Browse'], ['interests', 'Matches & chats'], ['profile', 'My matrimony profile'], ['family', 'Family'], ['safety', 'Safety']];

/** Matrimony: its own section, reached from the main navigation. Sub-pages
 *  are addressed as #matrimony/<tab>, so alerts can deep-link. */
export function MatrimonyPage() {
  const t = useT();
  const fromHash = (): Tab => { const s = location.hash.split('/')[1] as Tab; return TABS.some(([k]) => k === s) ? s : 'picks'; };
  const [tab, setTab] = useState<Tab>(fromHash);
  const [profile, setProfile] = useState<MyProfile | null>(), [community, setCommunity] = useState<boolean>(), [pending, setPending] = useState(0), [unread, setUnread] = useState(0);
  async function load() {
    const [rows, settings, interests] = await Promise.all([memberAPI<MyProfile[]>('/api/matrimony/me'), memberAPI<{ community: boolean }[]>('/api/community/settings').then(r => r[0] ?? { community: false }).catch(() => ({ community: false })), memberAPI<{ outgoing: boolean; status: string }[]>('/api/matrimony/interests').catch(() => [])]);
    setProfile(rows[0] ?? null); setCommunity(settings.community);
    setPending(interests.filter(i => !i.outgoing && i.status === 'pending').length);
    setUnread(interests.reduce((n, i) => n + ((i as { unread?: number }).unread ?? 0), 0));
  }
  // Reload on every tab change so counts (e.g. new interests) stay current.
  useEffect(() => { void load(); }, [tab]);
  useEffect(() => { const f = () => setTab(fromHash()); window.addEventListener('hashchange', f); return () => window.removeEventListener('hashchange', f); }, []);
  const go = (k: Tab) => { history.replaceState(null, '', '#matrimony/' + k); setTab(k); };
  const ready = profile !== undefined;
  return (
    <div className="page matrimony">
      <PageHeader kicker="Matrimony · horoscope-aware" title={t('Matrimony')} compactOnMobile description="A few profiles chosen for you each day, with the guna score and why. Like someone; if they like you back, it's a match and you can chat. Free, for marriage, 21 and over." />
      {ready && community === false && <Notice tone="warning">To use matrimony (21 and over), first turn on your community profile with your date of birth in <a href="#me/profile">Me → Profile</a>.</Notice>}
      {ready && !profile && community !== false && tab !== 'profile' && <Notice>Start with your biodata. It stays private until you make it discoverable. <a href="#matrimony/profile">Create my biodata →</a></Notice>}
      <Tabs label="Matrimony sections" base="matrimony" active={tab} items={TABS.map(([k, l]) => ({ id: k, label: t(l), count: k === 'likes' ? pending : k === 'interests' ? unread : 0 }))} />
      {tab === 'picks' && ready && <Picks />}
      {tab === 'likes' && ready && <Likes />}
      {tab === 'discover' && ready && <Discover key={JSON.stringify(profile?.saved_search ?? {})} saved={profile?.saved_search ?? {}} horoscopeOn={!!profile?.horoscope_visible} />}
      {tab === 'interests' && <Interests />}
      {tab === 'profile' && <ProfileEditor onSaved={() => void load()} />}
      {tab === 'family' && <><FamilyBiodata onImported={load} /><FamilyAssistance /></>}
      {tab === 'safety' && <Safety />}
      <p className="disclaimer">Suggestions reflect stated preferences and, if both members opt in, traditional horoscope tables. They are not a prediction of relationship success.</p>
    </div>
  );
}
