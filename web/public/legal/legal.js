// Fills in the Grievance Officer's details from the server's settings.
fetch('/api/grievance').then(r => r.json()).then(g => {
  document.querySelectorAll('[data-grievance-name]').forEach(e => { e.textContent = g.name; });
  document.querySelectorAll('[data-grievance-email]').forEach(e => {
    if (g.email) { const a = document.createElement('a'); a.href = 'mailto:' + g.email; a.textContent = g.email; e.replaceChildren(a); }
    else e.textContent = 'use Report in the app or Me → Privacy (an email address is being set up)';
  });
}).catch(() => undefined);
