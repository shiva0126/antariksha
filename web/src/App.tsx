import { lazy, Suspense, useEffect, useRef, useState } from 'react';
import { FeedbackProvider } from './ds';
import { SettingsProvider } from './i18n';
import { api } from './lib/api';
import { useRoute, type Route } from './lib/router';
import { Shell, type Me } from './features/shell/Shell';
import { KundaliPage } from './ui/kundali/KundaliPage';
import { LoginPage } from './ui/LoginPage';
import { EmailLinkGate } from './ui/EmailRecovery';
import { ErrorBoundary } from './ui/common/ErrorBoundary';
// Each section loads when first opened, so the first screen is small on mobile data.
const BiodataPrint = lazy(() => import('./ui/matrimony/BiodataPrint').then(m => ({ default: m.BiodataPrint })));
// Each section loads when first opened, so the first screen is small on mobile data.
const MatrimonyPage = lazy(() => import('./ui/matrimony/MatrimonyPage').then(m => ({ default: m.MatrimonyPage })));
// Each section loads when first opened, so the first screen is small on mobile data.
const CommunityPage = lazy(() => import('./ui/community/CommunityPage').then(m => ({ default: m.CommunityPage })));
// Each section loads when first opened, so the first screen is small on mobile data.
const MatchPage = lazy(() => import('./ui/match/MatchPage').then(m => ({ default: m.MatchPage })));
// Each section loads when first opened, so the first screen is small on mobile data.
const PanchangSection = lazy(() => import('./features/panchang/PanchangSection').then(m => ({ default: m.PanchangSection })));
// Each section loads when first opened, so the first screen is small on mobile data.
const AdminSection = lazy(() => import('./features/admin/AdminSection').then(m => ({ default: m.AdminSection })));
// Each section loads when first opened, so the first screen is small on mobile data.
const MePage = lazy(() => import('./features/me/MePage').then(m => ({ default: m.MePage })));
import { initializeAccountCharts, setProfileOwner } from './ui/common/profiles';

function Page({ route, me }: { route: Route; me: Me }) {
  switch (route.section) {
    case 'kundali': return <KundaliPage sub={route.sub} />;
    case 'panchang': return <PanchangSection sub={route.sub} />;
    case 'matching': return <MatchPage />;
    case 'matrimony': return <MatrimonyPage />;
    case 'community': return <CommunityPage sub={route.sub} />;
    case 'me': return <MePage sub={route.sub} />;
    case 'admin': return <AdminSection sub={route.sub} role={me.role} />;
    case 'biodata': return <BiodataPrint />;
  }
}

function SignedIn({ me }: { me: Me }) {
  const route = useRoute();
  const signOut = async () => {
    await api('/api/auth/logout', 'POST', {}).catch(() => {});
    setProfileOwner('signed-out');
    window.dispatchEvent(new Event('antariksha-signed-out'));
  };
  return (
    <Shell route={route} me={me} onSignOut={() => void signOut()}>
      <ErrorBoundary key={route.section}><Suspense fallback={<div className="page"><p className="muted" role="status">Loading…</p></div>}><Page route={route} me={me} /></Suspense></ErrorBoundary>
    </Shell>
  );
}

export default function App() {
  return <FeedbackProvider><EmailLinkGate><AuthenticatedApp /></EmailLinkGate></FeedbackProvider>;
}

/** Checks the session, binds saved charts to the account, and shows the
 *  sign-in screen when signed out. Re-checks when the window regains focus. */
function AuthenticatedApp() {
  const [me, setMe] = useState<Me | null>(null), [loading, setLoading] = useState(true);
  const sequence = useRef(0), identity = useRef('');
  const check = async () => {
    const run = ++sequence.current;
    const response = await fetch('/api/me', { credentials: 'same-origin' });
    if (run !== sequence.current) return;
    if (response.ok) {
      const m = await response.json();
      if (run !== sequence.current) return;
      if (identity.current !== m.id) { setLoading(true); setMe(null); }
      identity.current = m.id;
      setProfileOwner(m.id, { date: m.birth_date, time: m.birth_time?.slice(0, 5), place: m.birth_place ?? undefined });
      await initializeAccountCharts().catch(() => {});
      if (run !== sequence.current) return;
      setMe({ id: m.id, handle: m.handle, email: m.email, role: m.role || 'member', profile: m.profile });
    } else {
      identity.current = '';
      setProfileOwner('signed-out');
      setMe(null);
    }
    setLoading(false);
  };
  useEffect(() => {
    void check().catch(() => setLoading(false));
    const expired = () => { sequence.current++; identity.current = ''; setProfileOwner('signed-out'); setMe(null); setLoading(false); };
    const refresh = () => { void check().catch(() => { setMe(null); setLoading(false); }); };
    window.addEventListener('antariksha-signed-out', expired);
    window.addEventListener('focus', refresh);
    return () => { sequence.current++; window.removeEventListener('antariksha-signed-out', expired); window.removeEventListener('focus', refresh); };
  }, []);
  if (loading) return <main className="login-screen"><p>Opening Astrisk…</p></main>;
  if (!me) return <SettingsProvider><LoginPage onSignedIn={check} /></SettingsProvider>;
  return <SettingsProvider key={me.id}><SignedIn me={me} /></SettingsProvider>;
}
