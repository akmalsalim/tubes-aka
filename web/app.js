// Controller Frontend Minimalis (Pilihan Preset, Graf Perbandingan, Tabel Populasi)

let chartMode = 'scale'; // 'scale' | 'period'
let chartInstance = null;
let lastSimData = null;
let lastBenchData = null;
let lastBenchThreshold = null;

const fmtInt = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 });

function formatPop(v) {
  return fmtInt.format(Math.round(v));
}

function formatMs(ms) {
  if (ms === null || ms === undefined || Number.isNaN(ms)) return '-';
  if (ms < 0.01) return ms.toFixed(4);
  if (ms < 1) return ms.toFixed(3);
  if (ms < 100) return ms.toFixed(2);
  return ms.toFixed(1);
}

function showError(msg) {
  const box = document.getElementById('error-box');
  box.textContent = msg;
  box.classList.remove('hidden');
}

function hideError() {
  document.getElementById('error-box').classList.add('hidden');
}

// ============================================================================
// 1. Muat Daftar Preset ke Dropdown
// ============================================================================

async function loadPresets() {
  const res = await fetch('/api/presets');
  const data = await res.json();
  const select = document.getElementById('preset-select');
  select.innerHTML = '';

  const grpBPS = document.createElement('optgroup');
  grpBPS.label = 'Data Asli BPS 2022 (Provinsi & Wilayah)';
  const grpScale = document.createElement('optgroup');
  grpScale.label = 'Skala Besar (Disagregasi 34 Provinsi BPS 2022)';

  for (const p of data.presets) {
    const opt = document.createElement('option');
    const dim = p.size === p.paddedSize ? `${p.size}×${p.size}` : `${p.size}→${p.paddedSize}`;
    opt.value = p.id;
    opt.textContent = `${p.name} [${dim}]`;
    if (p.id === data.defaultPresetId) opt.selected = true;
    (p.category === 'bps' ? grpBPS : grpScale).appendChild(opt);
  }

  select.appendChild(grpBPS);
  select.appendChild(grpScale);
}

// ============================================================================
// 2. Jalankan Perhitungan Preset & Graf Skalabilitas
// ============================================================================

async function runCalculation(forceBenchmark = false) {
  hideError();
  const btn = document.getElementById('btn-run');
  const presetId = document.getElementById('preset-select').value;
  const periods = parseInt(document.getElementById('periods-input').value, 10) || 5;
  const threshold = parseInt(document.getElementById('threshold-select').value, 10) || 64;

  btn.disabled = true;
  btn.textContent = 'Menghitung...';

  try {
    const simRes = await fetch('/api/simulate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ presetId, periods, threshold }),
    });
    const simData = await simRes.json();
    if (!simRes.ok) throw new Error(simData.error || 'Gagal menjalankan simulasi.');

    lastSimData = simData;
    renderSummary(simData);
    renderTable(simData);

    // Jalankan benchmark skalabilitas saat awal atau saat threshold berubah
    if (forceBenchmark || lastBenchData === null || lastBenchThreshold !== threshold) {
      const benchRes = await fetch('/api/benchmark', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ threshold }),
      });
      const benchData = await benchRes.json();
      if (!benchRes.ok) throw new Error(benchData.error || 'Gagal mengukur graf skalabilitas.');
      lastBenchData = benchData;
      lastBenchThreshold = threshold;
    }

    renderChart();
  } catch (err) {
    showError(err.message || 'Gagal terhubung ke server.');
  } finally {
    btn.disabled = false;
    btn.textContent = 'Hitung';
  }
}

// ============================================================================
// 3. Render Ringkasan & Graf Perbandingan (Chart.js)
// ============================================================================

function renderSummary(d) {
  const dim = d.originalSize === d.paddedSize
    ? `${d.originalSize}×${d.originalSize}`
    : `${d.originalSize}×${d.originalSize} → ${d.paddedSize}×${d.paddedSize}`;
  const errTxt = d.maxAbsError === 0 ? '0' : d.maxAbsError.toExponential(2);

  document.getElementById('summary-line').textContent =
    `${d.presetName} (${dim}) | Standar O(n³): ${formatMs(d.standardMs)} ms | Strassen (th=${d.threshold}): ${formatMs(d.strassenMs)} ms | Max Error: ${errTxt}`;
}

function renderChart() {
  const noticeBox = document.getElementById('notice-box');
  let labels = [];
  let stdVals = [];
  let strVals = [];
  let xLabel = '';
  let strTitle = '';

  if (chartMode === 'scale') {
    if (!lastBenchData) return;
    if (lastBenchData.notice) {
      noticeBox.textContent = lastBenchData.notice;
      noticeBox.classList.remove('hidden');
    } else {
      noticeBox.classList.add('hidden');
    }
    labels = lastBenchData.points.map((p) => p.label);
    stdVals = lastBenchData.points.map((p) => p.standardMs);
    strVals = lastBenchData.points.map((p) => (p.skippedStrassen ? null : p.strassenMs));
    xLabel = 'Ukuran Matriks (n × n)';
    strTitle = `Strassen O(n^log₂7) [th=${lastBenchData.threshold}]`;
  } else {
    noticeBox.classList.add('hidden');
    if (!lastSimData) return;
    labels = lastSimData.periodCurve.map((p) => `k = ${p.period}`);
    stdVals = lastSimData.periodCurve.map((p) => p.standardMs);
    strVals = lastSimData.periodCurve.map((p) => p.strassenMs);
    xLabel = `Periode Proyeksi — ${lastSimData.presetName}`;
    strTitle = `Strassen O(n^log₂7) [th=${lastSimData.threshold}]`;
  }

  if (chartInstance) chartInstance.destroy();

  const ctx = document.getElementById('comparison-chart').getContext('2d');
  chartInstance = new Chart(ctx, {
    type: 'line',
    data: {
      labels,
      datasets: [
        {
          label: 'Standard Iterative O(n³)',
          data: stdVals,
          borderColor: '#1d4ed8',
          backgroundColor: '#1d4ed8',
          borderWidth: 2,
          pointRadius: 4,
          tension: 0.15,
        },
        {
          label: strTitle,
          data: strVals,
          borderColor: '#0f766e',
          backgroundColor: '#0f766e',
          borderWidth: 2,
          pointRadius: 4,
          tension: 0.15,
        },
      ],
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      interaction: { mode: 'index', intersect: false },
      plugins: {
        legend: { position: 'top' },
        tooltip: {
          callbacks: {
            label: (c) => c.parsed.y === null
              ? `${c.dataset.label}: dilewati`
              : `${c.dataset.label}: ${formatMs(c.parsed.y)} ms`,
          },
        },
      },
      scales: {
        x: { title: { display: true, text: xLabel } },
        y: {
          beginAtZero: true,
          title: { display: true, text: 'Waktu Eksekusi (ms)' },
        },
      },
    },
  });
}

// ============================================================================
// 4. Render Tabel Populasi
// ============================================================================

function renderTable(d) {
  document.getElementById('table-formula').innerHTML = `P<sub>${d.periods}</sub> = P<sub>0</sub> &times; M<sup>${d.periods}</sup>`;
  document.getElementById('col-pk').innerHTML = `P<sub>${d.periods}</sub>`;
  document.getElementById('table-meta').textContent = `${d.projections.length} wilayah (satuan jiwa)`;

  const tbody = document.getElementById('pop-tbody');
  const rowsHtml = d.projections.map((row, idx) => {
    const cls = row.deltaPop > 0.5 ? 'pos' : (row.deltaPop < -0.5 ? 'neg' : '');
    const sign = row.deltaPop > 0.5 ? '+' : '';
    const pctSign = row.changePercent > 0 ? '+' : '';
    return `
      <tr>
        <td class="col-no">${idx + 1}</td>
        <td>${row.region}</td>
        <td class="num">${formatPop(row.initialPop)}</td>
        <td class="num">${formatPop(row.projectedPop)}</td>
        <td class="num ${cls}">${sign}${formatPop(row.deltaPop)}</td>
        <td class="num ${cls}">${pctSign}${row.changePercent.toFixed(2)}%</td>
      </tr>
    `;
  }).join('');
  tbody.innerHTML = rowsHtml;

  document.getElementById('pop-tfoot').innerHTML = `
    <tr>
      <td></td>
      <td>Total Keseluruhan</td>
      <td class="num">${formatPop(d.totalInitial)}</td>
      <td class="num">${formatPop(d.totalProj)}</td>
      <td class="num">0</td>
      <td class="num">0.00%</td>
    </tr>
  `;
}

// ============================================================================
// Inisialisasi Event & Load Awal
// ============================================================================

document.addEventListener('DOMContentLoaded', async () => {
  document.getElementById('preset-form').addEventListener('submit', (e) => {
    e.preventDefault();
    runCalculation(false);
  });

  document.getElementById('btn-mode-scale').addEventListener('click', () => {
    chartMode = 'scale';
    document.getElementById('btn-mode-scale').classList.add('active');
    document.getElementById('btn-mode-period').classList.remove('active');
    renderChart();
  });

  document.getElementById('btn-mode-period').addEventListener('click', () => {
    chartMode = 'period';
    document.getElementById('btn-mode-period').classList.add('active');
    document.getElementById('btn-mode-scale').classList.remove('active');
    renderChart();
  });

  await loadPresets();
  await runCalculation(true);
});
