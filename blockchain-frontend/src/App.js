import React, { useState, useEffect, useCallback } from 'react';
import './App.css';

const API = 'http://localhost:8080/api';

/* ─── reusable block card ─── */
function BlockCard({ block, searchQuery }) {
  const fmt = (h) => (h && h.length > 20 ? h.slice(0, 14) + '...' + h.slice(-14) : h);

  const copy = (text) => {
    navigator.clipboard.writeText(text).catch(() => {});
  };

  const isHit = searchQuery
    ? (tx) => tx.toLowerCase().includes(searchQuery.toLowerCase())
    : () => false;

  return (
    <div className={`block-card ${searchQuery ? 'search-hit' : ''}`}>
      {/* header */}
      <div className="block-card-header">
        <div className="block-card-header-left">
          <span className="block-num">#{block.index}</span>
          {block.index === 0 && <span className="badge badge-genesis">Genesis</span>}
        </div>
        <span className="block-time">{new Date(block.timestamp).toLocaleString()}</span>
      </div>

      {/* field grid */}
      <div className="block-grid">
        <div className="block-field">
          <span className="field-label">Nonce</span>
          <span className="field-value">{block.nonce}</span>
        </div>
        <div className="block-field">
          <span className="field-label">Index (Height)</span>
          <span className="field-value">{block.index}</span>
        </div>
        <div className="block-field full">
          <span className="field-label">Hash</span>
          <span className="field-value mono" title="Click to copy" onClick={() => copy(block.hash)}>
            {fmt(block.hash)}
          </span>
        </div>
        <div className="block-field full">
          <span className="field-label">Previous Hash</span>
          <span className="field-value mono" title="Click to copy" onClick={() => copy(block.prevHash)}>
            {block.prevHash === '0' ? '0  (Genesis)' : fmt(block.prevHash)}
          </span>
        </div>
        <div className="block-field full">
          <span className="field-label">Merkle Root</span>
          <span className="field-value mono" title="Click to copy" onClick={() => copy(block.merkleRoot)}>
            {fmt(block.merkleRoot)}
          </span>
        </div>
        <div className="block-field full">
          <span className="field-label">Transactions ({block.transactions ? block.transactions.length : 0})</span>
          <div className="tx-chips">
            {block.transactions && block.transactions.map((tx, i) => (
              <span key={i} className={`tx-chip ${isHit(tx) ? 'highlighted' : ''}`}>{tx}</span>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

/* ─── pending list ─── */
function PendingList({ items }) {
  if (!items || items.length === 0) {
    return <p className="empty-state">No pending transactions yet.</p>;
  }
  return (
    <ul className="pending-list">
      {items.map((tx, i) => (
        <li key={i} className="pending-item">
          <span className="dot" />
          {tx}
        </li>
      ))}
    </ul>
  );
}

/* ═══════════════════  APP  ═══════════════════ */
function App() {
  const [chain, setChain] = useState([]);
  const [pending, setPending] = useState([]);
  const [txInput, setTxInput] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [searchResults, setSearchResults] = useState(null);
  const [mining, setMining] = useState(false);
  const [toast, setToast] = useState(null);
  const [tab, setTab] = useState('blockchain');

  /* toast helper */
  const notify = (msg, type = 'success') => {
    setToast({ msg, type });
    setTimeout(() => setToast(null), 3500);
  };

  /* data fetchers */
  const loadChain = useCallback(async () => {
    try {
      const r = await fetch(`${API}/blockchain`);
      const d = await r.json();
      setChain(d.chain || []);
    } catch {
      notify('Cannot reach the Go backend on port 8080.', 'error');
    }
  }, []);

  const loadPending = useCallback(async () => {
    try {
      const r = await fetch(`${API}/pending`);
      const d = await r.json();
      setPending(d.pendingTransactions || []);
    } catch { /* silent */ }
  }, []);

  useEffect(() => { loadChain(); loadPending(); }, [loadChain, loadPending]);

  /* actions */
  const addTx = async () => {
    const val = txInput.trim();
    if (!val) { notify('Enter a transaction first.', 'error'); return; }
    try {
      const r = await fetch(`${API}/transaction`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ transaction: val }),
      });
      if (r.ok) {
        notify(`Transaction added: "${val}"`);
        setTxInput('');
        loadPending();
      } else {
        const d = await r.json();
        notify(d.error || 'Failed.', 'error');
      }
    } catch { notify('Server error.', 'error'); }
  };

  const mine = async () => {
    setMining(true);
    try {
      const r = await fetch(`${API}/mine`, { method: 'POST' });
      const d = await r.json();
      if (r.ok) {
        notify(d.message);
        loadChain();
        loadPending();
      } else {
        notify(d.error || 'Mining failed.', 'error');
      }
    } catch { notify('Server error.', 'error'); }
    setMining(false);
  };

  const search = async () => {
    const q = searchInput.trim();
    if (!q) { notify('Enter a search query.', 'error'); return; }
    try {
      const r = await fetch(`${API}/search?q=${encodeURIComponent(q)}`);
      const d = await r.json();
      setSearchResults(d);
    } catch { notify('Server error.', 'error'); }
  };

  /* ─── render ─── */
  return (
    <div className="App">

      {/* ───── HEADER ───── */}
      <header className="header">
        <h1><span className="accent">Hassan Mustafa</span> Blockchain</h1>
        <p className="subtitle">Roll Number: 22L-6871 &nbsp;|&nbsp; Proof of Work Blockchain in Go</p>
        <div className="header-stats">
          <div className="stat-pill">Blocks <span className="stat-val">{chain.length}</span></div>
          <div className="stat-pill">Pending <span className="stat-val">{pending.length}</span></div>
          <div className="stat-pill">Difficulty <span className="stat-val">2</span></div>
        </div>
      </header>

      {/* ───── TOAST ───── */}
      {toast && (
        <div className="toast-wrap">
          <div className={`toast ${toast.type}`}>
            <span className="toast-icon">{toast.type === 'error' ? '\u26A0' : '\u2714'}</span>
            {toast.msg}
          </div>
        </div>
      )}

      {/* ───── TABS ───── */}
      <nav className="tabs">
        {[
          { id: 'blockchain',   label: 'View Blockchain' },
          { id: 'transactions', label: 'Add Transactions' },
          { id: 'mine',         label: 'Mine Block' },
          { id: 'search',       label: 'Search' },
        ].map(t => (
          <button
            key={t.id}
            className={`tab ${tab === t.id ? 'active' : ''}`}
            onClick={() => { setTab(t.id); loadChain(); loadPending(); }}
          >
            {t.label}
          </button>
        ))}
      </nav>

      {/* ───── CONTENT ───── */}
      <main className="main-content">

        {/* ── View Blockchain ── */}
        {tab === 'blockchain' && (
          <section>
            <h2 className="section-title">Complete Blockchain</h2>
            <p className="section-desc">
              Every block shows its Index, Timestamp, Transactions, Previous Hash, Hash, Nonce, and Merkle Root.
              Click any hash to copy it.
            </p>
            <div className="blockchain-list">
              {chain.map((b, i) => (
                <React.Fragment key={i}>
                  <BlockCard block={b} />
                  {i < chain.length - 1 && (
                    <div className="chain-connector"><div className="connector-line" /></div>
                  )}
                </React.Fragment>
              ))}
            </div>
          </section>
        )}

        {/* ── Add Transactions ── */}
        {tab === 'transactions' && (
          <section>
            <h2 className="section-title">Add Transactions</h2>
            <p className="section-desc">
              Add transaction data as a string. It will be queued until the next block is mined.
            </p>

            <div className="panel">
              <div className="panel-title"><span className="icon">+</span> New Transaction</div>
              <div className="form-row">
                <input
                  className="input-field"
                  placeholder="e.g. Alice sends 5 BTC to Bob"
                  value={txInput}
                  onChange={e => setTxInput(e.target.value)}
                  onKeyDown={e => e.key === 'Enter' && addTx()}
                />
                <button className="btn btn-primary" onClick={addTx}>Add</button>
              </div>
            </div>

            <div className="pending-wrap">
              <p className="pending-header">
                Pending Transactions &nbsp;<span className="count">{pending.length}</span>
              </p>
              <PendingList items={pending} />
            </div>
          </section>
        )}

        {/* ── Mine Block ── */}
        {tab === 'mine' && (
          <section>
            <h2 className="section-title">Mine a New Block</h2>
            <p className="section-desc">
              Mining runs the Proof of Work algorithm to find a nonce that produces a hash with the
              required number of leading zeros. All pending transactions will be packaged into the new block.
            </p>

            <div className="panel">
              <div className="panel-title"><span className="icon">&#9881;</span> Transactions Queued</div>
              <PendingList items={pending} />
            </div>

            <button
              className={`btn btn-mine ${mining ? 'mining' : ''}`}
              onClick={mine}
              disabled={mining || pending.length === 0}
            >
              {mining ? 'Mining\u2026' : '\u26CF  Mine Block'}
            </button>
          </section>
        )}

        {/* ── Search ── */}
        {tab === 'search' && (
          <section>
            <h2 className="section-title">Search Blockchain</h2>
            <p className="section-desc">
              Search for any data stored in the blockchain. Matching transactions are highlighted.
            </p>

            <div className="panel">
              <div className="panel-title"><span className="icon">&#128269;</span> Query</div>
              <div className="form-row">
                <input
                  className="input-field"
                  placeholder="e.g. 22L-6871"
                  value={searchInput}
                  onChange={e => setSearchInput(e.target.value)}
                  onKeyDown={e => e.key === 'Enter' && search()}
                />
                <button className="btn btn-primary" onClick={search}>Search</button>
              </div>
            </div>

            {searchResults && (
              <div>
                <p className="results-header">
                  Results for <span className="query">"{searchResults.query}"</span>
                  &nbsp;&mdash;&nbsp;<span className="count">{searchResults.count}</span> block{searchResults.count !== 1 ? 's' : ''} found
                </p>

                {searchResults.count === 0 ? (
                  <p className="empty-state">No blocks contain "{searchResults.query}"</p>
                ) : (
                  <div className="blockchain-list">
                    {searchResults.results.map((b, i) => (
                      <BlockCard key={i} block={b} searchQuery={searchResults.query} />
                    ))}
                  </div>
                )}
              </div>
            )}
          </section>
        )}
      </main>

      {/* ───── FOOTER ───── */}
      <footer className="footer">
        Hassan Mustafa Blockchain &nbsp;|&nbsp; 22L-6871 &nbsp;|&nbsp; Built with Go &amp; React
      </footer>
    </div>
  );
}

export default App;
