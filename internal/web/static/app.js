// QRIS-GO-DINAMIS web UI — semua proses lewat server lokal (localhost:8080).
// Tidak ada data yang dikirim ke internet.
let current = null;      // Parsed hasil load (payload asli)
let original = null;     // Payload asli (untuk Reset)
let result = null;       // Parsed hasil convert
let cameraStream = null;
let mccList = [];        // [{code, name}] dari /api/mcc
let mccMap = {};         // code -> name

const $ = (id) => document.getElementById(id);
const show = (el, ok) => el.classList.toggle('hidden', !ok);
function msg(el, text, ok) {
  el.textContent = text;
  el.className = 'msg ' + (ok ? 'ok' : 'err');
  show(el, true);
}
async function api(path, opts) {
  const r = await fetch(path, opts);
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || ('HTTP ' + r.status));
  return j;
}
function fmtRp(n) {
  const v = parseInt(n || '0', 10);
  return isNaN(v) ? 'Rp0' : 'Rp' + v.toLocaleString('id-ID');
}

// ---- Sidepanel / 1 kartu tampil ----
// Hanya satu kartu yang tampil dalam satu waktu; menu di sidepanel
// mengganti kartu yang tampil, bukan scroll panjang ke bawah.
const cards = ['card-read', 'card-info', 'card-edit', 'card-result', 'card-saved', 'card-print'];
function showCard(id) {
  cards.forEach((c) => show($(c), c === id));
  document.querySelectorAll('.nav-item').forEach((b) => b.classList.toggle('on', b.dataset.card === id));
  closeNav();
  window.scrollTo(0, 0);
}
function openNav() {
  $('sidepanel').classList.add('open');
  show($('nav-overlay'), true);
}
function closeNav() {
  $('sidepanel').classList.remove('open');
  show($('nav-overlay'), false);
}
$('btn-menu').addEventListener('click', openNav);
$('btn-nav-close').addEventListener('click', closeNav);
$('nav-overlay').addEventListener('click', closeNav);
document.addEventListener('keydown', (e) => { if (e.key === 'Escape') { closeNav(); show($('mcc-panel'), false); } });
document.querySelectorAll('.nav-item').forEach((b) => {
  b.addEventListener('click', () => showCard(b.dataset.card));
});

// ---- MCC: daftar lengkap + nama live ----
function mccNameOf(code) {
  if (mccMap[code]) return mccMap[code];
  // Fallback: nama dari hasil parse terakhir (server sudah pakai daftar baru).
  if (current && current.mcc === code && current.mcc_name) return current.mcc_name;
  return '';
}
function updateMCCName() {
  const el = $('e-mcc-name');
  const code = $('e-mcc').value.trim();
  el.classList.remove('ok', 'warn');
  if (!code) { el.textContent = 'Isi 4 digit angka'; return; }
  if (code.length < 4) { el.textContent = 'Isi 4 digit angka'; return; }
  const name = mccNameOf(code);
  if (name && name !== 'Kode tidak dikenal') {
    el.textContent = code + ' — ' + name;
    el.classList.add('ok');
  } else {
    el.textContent = 'Kode tidak dikenal — tetap bisa dipakai, cek lagi kodenya';
    el.classList.add('warn');
  }
}
function renderMCCList(filter) {
  const q = (filter || '').trim().toLowerCase();
  const list = $('mcc-list');
  list.innerHTML = '';
  const found = mccList.filter((it) => !q || it.code.includes(q) || it.name.toLowerCase().includes(q));
  if (!found.length) { list.innerHTML = '<div class="empty">Tidak ada MCC yang cocok.</div>'; return; }
  found.forEach((it) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'mcc-item';
    b.textContent = it.code + ' — ' + it.name;
    b.addEventListener('click', () => {
      $('e-mcc').value = it.code;
      updateCounts();
      show($('mcc-panel'), false);
      $('e-mcc').focus();
    });
    list.appendChild(b);
  });
}
$('btn-mcc-list').addEventListener('click', () => {
  const panel = $('mcc-panel');
  const willShow = panel.classList.contains('hidden');
  show(panel, willShow);
  if (willShow) {
    if (!mccList.length) {
      $('mcc-list').innerHTML = '<div class="empty">Daftar MCC belum termuat (server tidak menjawab /api/mcc).</div>';
    } else {
      renderMCCList($('mcc-search').value);
    }
    $('mcc-search').focus();
  }
});
$('mcc-search').addEventListener('input', (e) => renderMCCList(e.target.value));
async function loadMCC() {
  try {
    const j = await api('/api/mcc');
    mccList = j.items || [];
    mccMap = {};
    mccList.forEach((it) => { mccMap[it.code] = it.name; });
  } catch (e) { mccList = []; mccMap = {}; }
  updateMCCName();
}
loadMCC();

// ---- Tabs ----
document.querySelectorAll('.tab').forEach((t) => {
  t.addEventListener('click', () => {
    document.querySelectorAll('.tab').forEach((x) => x.classList.remove('on'));
    t.classList.add('on');
    ['camera', 'upload', 'text'].forEach((k) => show($('tab-' + k), k === t.dataset.tab));
  });
});
$('payload-input').addEventListener('input', (e) => { $('char-count').textContent = e.target.value.trim().length; });

// ---- Tag 62 opsional ----
const tag62Fields = ['01', '02', '03', '04', '05', '06', '07', '08', '09'];
function fillTag62Fields() {
  const t62 = (current && current.tag62) || {};
  tag62Fields.forEach((k) => { $('e-t62-' + k).value = t62[k] || ''; });
}
$('e-tag62-toggle').addEventListener('change', (e) => {
  // Perubahan di field dibuang saat toggle diganti: isi ulang dari asli.
  fillTag62Fields();
  show($('tag62-fields'), e.target.checked);
});

// ---- Load QRIS ----
function applyParsed(p, source) {
  current = p; original = p;
  show($('info-empty'), false); show($('info-table'), true);
  $('i-merchant').textContent = p.merchant + '  •  ' + p.mode;
  $('i-city').textContent = p.city + '  /  ' + p.postal;
  $('i-currency').textContent = p.currency_name + '  •  Negara ' + p.country;
  $('i-mcc').textContent = p.mcc + ' — ' + p.mcc_name;
  $('i-issuer').textContent = p.issuer + '  •  PAN ' + p.pan + '  •  ' + p.criteria;
  $('i-nmid').textContent = p.nmid || '-';
  $('i-amount').textContent = p.amount ? fmtRp(p.amount) + '  •  Mode awal: ' + p.mode + ' (' + p.mode_code + ')' : '—  •  Mode awal: ' + p.mode + ' (' + p.mode_code + ')';
  $('i-fee').textContent = p.tip ? (p.tip_desc + (p.fee_fixed ? ' Rp' + p.fee_fixed : '') + (p.fee_percent ? ' ' + p.fee_percent + '%' : '')) : 'Tanpa biaya (Rp 0)';
  $('i-crc').textContent = (p.crc_valid ? '✓ Valid — ' : '✗ Tidak valid — ') + p.crc;
  const t62 = Object.entries(p.tag62 || {}).map(([k, v]) => k + ' ' + v).join('  •  ') || '—';
  $('i-tag62').textContent = t62;
  $('i-raw').textContent = p.raw_tlv;
  // Fill edit form.
  $('e-merchant').value = p.merchant; $('e-city').value = p.city; $('e-postal').value = p.postal;
  $('e-mcc').value = p.mcc; $('e-country').value = p.country; $('e-amount').value = p.amount || '';
  $('e-mode').value = p.mode === 'Dynamic' ? 'dynamic' : 'static';
  $('e-fee').value = p.tip === '01' ? 'prompt' : p.tip === '02' ? 'fixed' : p.tip === '03' ? 'percent' : 'none';
  $('e-fee-value').value = p.fee_fixed || p.fee_percent || '';
  // Tag 62: reset ke kondisi awal — toggle tidak dicentang, field tersembunyi.
  $('e-tag62-toggle').checked = false;
  show($('tag62-fields'), false);
  fillTag62Fields();
  $('e-pan').value = p.pan || '-'; $('e-nmid').value = p.nmid || '-';
  updateCounts();
  // Save prompt (di kartu 02 ini) — tabel yang muncul sudah jadi konfirmasi load sukses.
  $('save-name').value = p.merchant;
  show($('save-prompt'), true);
  show($('info-msg'), false);
  showCard('card-info');
}
function updateCounts() {
  $('e-merchant-count').textContent = $('e-merchant').value.length + ' / 25 karakter';
  $('e-city-count').textContent = $('e-city').value.length + ' / 15 karakter';
  updateMCCName();
  $('e-amount-text').textContent = $('e-amount').value ? fmtRp($('e-amount').value) : '';
}
['e-merchant', 'e-city', 'e-mcc', 'e-amount'].forEach((id) => $(id).addEventListener('input', updateCounts));
$('e-fee').addEventListener('change', () => show($('e-fee-value'), $('e-fee').value === 'fixed' || $('e-fee').value === 'percent'));

$('btn-load').addEventListener('click', async () => {
  const active = document.querySelector('.tab.on').dataset.tab;
  try {
    if (active === 'text') {
      const payload = $('payload-input').value.trim();
      if (!payload) throw new Error('Tempel payload QRIS dulu.');
      const p = await api('/api/parse', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ payload }) });
      applyParsed(p, 'teks');
    } else if (active === 'upload') {
      const f = $('file-input').files[0];
      if (!f) throw new Error('Pilih file gambar QRIS dulu (tab Upload Gambar).');
      const fd = new FormData(); fd.append('image', f);
      const p = await api('/api/decode', { method: 'POST', body: fd });
      if (p.parse_error) throw new Error('QR terbaca tapi payload tidak valid: ' + p.parse_error);
      applyParsed(p, 'upload');
    } else {
      throw new Error('Pakai tombol "Ambil & Baca QR" saat kamera jalan, atau pindah ke tab Upload/Teks.');
    }
  } catch (e) { msg($('read-msg'), '✗ ' + e.message, false); }
});
$('file-input').addEventListener('change', async () => {
  const f = $('file-input').files[0];
  if (!f) return;
  try {
    const fd = new FormData(); fd.append('image', f);
    const p = await api('/api/decode', { method: 'POST', body: fd });
    if (p.parse_error) throw new Error('QR terbaca tapi payload tidak valid: ' + p.parse_error);
    applyParsed(p, 'upload');
  } catch (e) { msg($('read-msg'), '✗ ' + e.message, false); }
});
$('btn-save-yes').addEventListener('click', async () => {
  if (!current) return;
  const name = $('save-name').value.trim() || current.merchant;
  try {
    await api('/api/saved', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name, payload: current.payload, source: 'teks' }) });
    show($('save-prompt'), false);
    msg($('info-msg'), '✓ Tersimpan sebagai "' + name + '".', true);
    loadSaved();
  } catch (e) { msg($('info-msg'), '✗ Gagal simpan: ' + e.message + ' (nama duplikat? coba nama lain)', false); }
});
$('btn-save-no').addEventListener('click', () => show($('save-prompt'), false));

// ---- Kamera ----
$('btn-camera').addEventListener('click', async () => {
  try {
    cameraStream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } });
    $('camera').srcObject = cameraStream;
    await $('camera').play();
  } catch (e) { msg($('read-msg'), '✗ Kamera tidak bisa dibuka: ' + e.message, false); }
});
$('btn-stop-camera').addEventListener('click', () => {
  if (cameraStream) { cameraStream.getTracks().forEach((t) => t.stop()); cameraStream = null; }
});
$('btn-capture').addEventListener('click', async () => {
  const v = $('camera');
  if (!v.srcObject) { msg($('read-msg'), '✗ Nyalakan kamera dulu (tombol Mulai Kamera).', false); return; }
  try {
    // Coba BarcodeDetector di browser dulu.
    if ('BarcodeDetector' in window) {
      const det = new BarcodeDetector({ formats: ['qr_code'] });
      const codes = await det.detect(v);
      if (codes.length) {
        const p = await api('/api/parse', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ payload: codes[0].rawValue }) });
        applyParsed(p, 'kamera');
        return;
      }
    }
    // Fallback: kirim satu frame ke server lokal.
    const c = document.createElement('canvas');
    c.width = v.videoWidth; c.height = v.videoHeight;
    c.getContext('2d').drawImage(v, 0, 0);
    const blob = await new Promise((res) => c.toBlob(res, 'image/png'));
    const fd = new FormData(); fd.append('image', blob, 'frame.png');
    const p = await api('/api/decode', { method: 'POST', body: fd });
    if (p.parse_error) throw new Error('QR terbaca tapi payload tidak valid: ' + p.parse_error);
    applyParsed(p, 'kamera');
  } catch (e) { msg($('read-msg'), '✗ ' + e.message, false); }
});

// ---- Generate ----
$('btn-generate').addEventListener('click', async () => {
  if (!current) { msg($('edit-msg'), '✗ Load QRIS dulu di langkah 01.', false); return; }
  const body = {
    payload: current.payload, mode: $('e-mode').value, amount: $('e-amount').value.trim(),
    fee: $('e-fee').value, fee_value: $('e-fee-value').value.trim(),
    merchant: $('e-merchant').value, set_merchant: true,
    city: $('e-city').value, set_city: true,
    postal: $('e-postal').value, set_postal: true,
    country: $('e-country').value, set_country: true,
    mcc: $('e-mcc').value, set_mcc: true,
  };
  // Tag 62 hanya dikirim bila toggle dicentang. Tidak dicentang = kunci
  // tag62 tidak ada di body, jadi server mempertahankan Tag 62 asli.
  if ($('e-tag62-toggle').checked) {
    const orig = current.tag62 || {};
    const tag62 = {};
    tag62Fields.forEach((k) => {
      const v = $('e-t62-' + k).value.trim();
      if (v && v !== (orig[k] || '')) tag62[k] = v;   // diubah / baru
      else if (!v && orig[k]) tag62[k] = '-';          // dikosongkan = hapus
    });
    body.tag62 = tag62;
  }
  try {
    const p = await api('/api/convert', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
    result = p;
    show($('result-empty'), false); show($('result-box'), true);
    $('r-qr').src = '/api/qr?payload=' + encodeURIComponent(p.payload) + '&size=512';
    $('r-merchant').textContent = p.merchant;
    $('r-city').textContent = p.city + ' • ' + p.postal;
    $('r-amount').textContent = p.amount ? fmtRp(p.amount) : 'Tanpa nominal tetap';
    const feeTxt = p.tip === '02' ? fmtRp(p.fee_fixed) : p.tip === '03' ? p.fee_percent + '%' : 'Rp 0';
    $('r-fee').textContent = 'Biaya: ' + feeTxt + '  •  Total: ' + (p.amount ? fmtRp(p.amount) : 'Sesuai nominal pembayaran');
    $('r-payload').textContent = p.payload;
    $('p-merchant').textContent = p.merchant; $('p-city').textContent = p.city;
    $('p-amount').textContent = p.amount ? fmtRp(p.amount) : '';
    $('p-qr').src = '/api/qr?payload=' + encodeURIComponent(p.payload) + '&size=512';
    showCard('card-result');
  } catch (e) { msg($('edit-msg'), '✗ Gagal generate: ' + e.message, false); }
});
$('btn-reset').addEventListener('click', () => { if (original) { applyParsed(original, 'teks'); showCard('card-edit'); } });
$('btn-copy').addEventListener('click', async () => {
  if (!result) return;
  await navigator.clipboard.writeText(result.payload);
  msg($('result-msg'), '✓ Payload disalin.', true);
});
function download(url, name) { const a = document.createElement('a'); a.href = url; a.download = name; a.click(); }
$('btn-dl-png').addEventListener('click', () => { if (result) download('/api/qr?payload=' + encodeURIComponent(result.payload) + '&size=1024', 'qris-dynamic-' + result.merchant + '.png'); });
$('btn-dl-svg').addEventListener('click', () => { if (result) download('/api/qr-svg?payload=' + encodeURIComponent(result.payload), 'qris-dynamic-' + result.merchant + '.svg'); });
$('btn-wa').addEventListener('click', () => {
  if (!result) return;
  const text = 'QRIS ' + result.merchant + ' — ' + (result.amount ? fmtRp(result.amount) : 'tanpa nominal tetap') + '\n' + result.payload;
  window.open('https://wa.me/?text=' + encodeURIComponent(text), '_blank');
  alert('WhatsApp hanya bisa mengirim teks (wa.me tidak bisa melampirkan gambar). Gambar QR bisa di-download lalu dilampirkan manual.');
});
$('btn-print').addEventListener('click', () => showCard('card-print'));
$('btn-print-page').addEventListener('click', () => window.print());
$('r-use-logo').addEventListener('change', (e) => {
  show($('r-logo'), e.target.checked);
  if (e.target.checked) $('r-logo-file').click();
});

// ---- Tersimpan ----
async function updateSavedCount() {
  try {
    const j = await api('/api/saved');
    const n = (j.items || []).length;
    $('nav-saved-count').textContent = n ? '(' + n + ')' : '';
  } catch (e) { /* jumlah di menu tidak kritis; biarkan kosong */ }
}
async function loadSaved() {
  try {
    const q = $('saved-search').value.trim();
    const mode = $('saved-filter-mode').value;
    const j = await api('/api/saved?q=' + encodeURIComponent(q) + '&mode=' + encodeURIComponent(mode));
    const list = $('saved-list');
    list.innerHTML = '';
    if (!j.items || !j.items.length) { list.innerHTML = '<div class="empty">Belum ada QRIS tersimpan.</div>'; updateSavedCount(); return; }
    j.items.forEach((it) => {
      const d = document.createElement('div');
      d.className = 'saved-card';
      d.innerHTML = '<b></b><div class="meta"></div><button class="act" data-a="use">Pakai</button><button class="act" data-a="edit">✏️ Edit nama</button><button class="del" data-a="del">Hapus</button>';
      d.querySelector('b').textContent = it.name;
      d.querySelector('.meta').textContent = it.merchant + ' • ' + it.city + ' • ' + it.mode + ' • ' + new Date(it.saved_at).toLocaleDateString('id-ID');
      d.querySelector('[data-a="use"]').addEventListener('click', async () => {
        const p = await api('/api/parse', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ payload: it.payload }) });
        applyParsed(p, 'teks');
      });
      d.querySelector('[data-a="edit"]').addEventListener('click', async () => {
        const name = prompt('Nama baru untuk "' + it.name + '":', it.name);
        if (!name || name === it.name) return;
        try {
          await api('/api/saved', { method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ old: it.name, new: name }) });
          loadSaved();
        } catch (e) { msg($('saved-msg'), '✗ ' + e.message, false); }
      });
      d.querySelector('[data-a="del"]').addEventListener('click', async () => {
        if (!confirm('Yakin hapus "' + it.name + '"?')) return;
        await api('/api/saved?name=' + encodeURIComponent(it.name), { method: 'DELETE' });
        loadSaved();
      });
      list.appendChild(d);
    });
    updateSavedCount();
  } catch (e) { msg($('saved-msg'), '✗ ' + e.message, false); }
}
$('saved-search').addEventListener('input', loadSaved);
$('saved-filter-mode').addEventListener('change', loadSaved);
$('btn-export').addEventListener('click', () => download('/api/saved/export', 'backup-qris.json'));
$('btn-import').addEventListener('click', () => $('import-file').click());
$('import-file').addEventListener('change', async () => {
  const f = $('import-file').files[0];
  if (!f) return;
  const fd = new FormData(); fd.append('file', f);
  try {
    const j = await api('/api/saved/import?overwrite=0', { method: 'POST', body: fd });
    msg($('saved-msg'), '✓ ' + j.message, true);
    loadSaved();
  } catch (e) { msg($('saved-msg'), '✗ ' + e.message, false); }
});

// Kartu awal: 01 Baca QRIS.
showCard('card-read');
loadSaved();

// PWA: daftarkan service worker bila ada.
if ('serviceWorker' in navigator) {
  navigator.serviceWorker.register('/sw.js').catch(() => {});
}
