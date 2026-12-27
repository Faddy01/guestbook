const API = '/guestbook';

async function loadEntries() {
  try {
    const res = await fetch(API);
    const entries = await res.json();
    renderEntries(entries.reverse());
  } catch (err) {
    document.getElementById('entries-list').innerHTML =
      '<p class="empty-state">Could not load entries.</p>';
  }
}

function renderEntries(entries) {
  const list = document.getElementById('entries-list');
  if (!entries.length) {
    list.innerHTML = '<p class="empty-state">No entries yet — be the first!</p>';
    return;
  }
  list.innerHTML = entries.map((e, i) => `
    <div class="entry-card" style="animation-delay:${i * 0.05}s">
      <div class="entry-header">
        <span class="entry-name">${escHtml(e.name)}</span>
        <span class="entry-date">${e.date}</span>
      </div>
      <p class="entry-message">${escHtml(e.message)}</p>
    </div>
  `).join('');
}

function escHtml(str) {
  return str.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}

document.getElementById('guestbook-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const btn = document.getElementById('submit-btn');
  const status = document.getElementById('status-msg');
  const name = document.getElementById('name').value.trim();
  const message = document.getElementById('message').value.trim();

  if (!name || !message) return;

  btn.disabled = true;
  btn.querySelector('.btn-text').textContent = 'SUBMITTING...';
  status.textContent = '';
  status.className = '';

  try {
    const res = await fetch(API, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name, message }),
    });

    if (!res.ok) throw new Error('Server error');

    document.getElementById('name').value = '';
    document.getElementById('message').value = '';
    status.textContent = '✓ Entry submitted successfully!';
    status.className = '';
    loadEntries();
  } catch {
    status.textContent = '✗ Failed to submit. Please try again.';
    status.className = 'error';
  } finally {
    btn.disabled = false;
    btn.querySelector('.btn-text').textContent = 'SUBMIT ENTRY';
  }
});

loadEntries();
