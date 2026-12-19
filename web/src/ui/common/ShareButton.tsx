import { useState } from 'react';

/** Share a short text and link: the phone's share sheet where available,
 *  otherwise WhatsApp and copy-link. Never include birth details. */
export function ShareButton({ text, url, label = 'Share' }: { text: string; url: string; label?: string }) {
  const [copied, setCopied] = useState(false);
  const [open, setOpen] = useState(false);
  const share = async () => {
    if (typeof navigator.share === 'function') {
      try { await navigator.share({ text, url }); return; } catch { /* cancelled or unsupported: fall back */ }
    }
    setOpen(o => !o);
  };
  return (
    <span className="share">
      <button type="button" className="ds-btn ds-btn--ghost ds-btn--sm" onClick={() => void share()}>↗ {label}</button>
      {open && <span className="share-menu">
        <a className="ds-btn ds-btn--ghost ds-btn--sm" href={`https://wa.me/?text=${encodeURIComponent(text + ' ' + url)}`} target="_blank" rel="noopener noreferrer">WhatsApp</a>
        <button type="button" className="ds-btn ds-btn--ghost ds-btn--sm" onClick={() => { void navigator.clipboard?.writeText(text + ' ' + url).then(() => setCopied(true)).catch(() => undefined); }}>{copied ? 'Copied' : 'Copy link'}</button>
      </span>}
    </span>
  );
}
