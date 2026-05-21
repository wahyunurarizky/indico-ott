import { useEffect, useMemo, useState } from 'react';
import type { SubmitEventHandler } from 'react';
import './App.css';

type SubscribeResponse = {
  activationToken: string;
  subscriptionRequestId: string;
  provider?: string;
  message?: string;
};

type StatusResponse = {
  subscriptionRequestId: string;
  userId: string;
  provider: string;
  plan: string;
  subscriptionStatus: string;
  activatedAt?: string;
  message?: string;
};

const API_BASE = import.meta.env.VITE_API_BASE_URL || '';
const apiUrl = (path: string) => `${API_BASE}${path}`;
const STORAGE_KEY = 'activationToken';

const getRoute = () => {
  const hash = window.location.hash.replace('#', '');
  if (hash === 'activation' || hash === 'status') return hash;
  return 'subscribe';
};

function App() {
  const [route, setRoute] = useState(getRoute());
  const [token, setToken] = useState<string | null>(() => localStorage.getItem(STORAGE_KEY));

  useEffect(() => {
    const onHashChange = () => setRoute(getRoute());
    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  }, []);

  useEffect(() => {
    if (token) localStorage.setItem(STORAGE_KEY, token);
    else localStorage.removeItem(STORAGE_KEY);
  }, [token]);

  useEffect(() => {
    if ((route === 'activation' || route === 'status') && !token) {
      window.location.hash = 'subscribe';
    }
  }, [route, token]);

  const navigate = (newRoute: string) => {
    window.location.hash = newRoute;
  };

  const page = useMemo(() => {
    if (route === 'activation') return <ActivationPage token={token!} onActivated={() => navigate('status')} />;
    if (route === 'status') return <StatusPage token={token!} onBack={() => navigate('subscribe')} />;
    return (
      <SubscribePage
        onSubscribed={(newToken) => {
          setToken(newToken);
          navigate('activation');
        }}
      />
    );
  }, [route, token]);

  return <div className='app-shell'>{page}</div>;
}

function SubscribePage({ onSubscribed }: { onSubscribed: (token: string) => void }) {
  const [userId, setUserId] = useState('user-123');
  const [provider, setProvider] = useState('NETPLAY');
  const [plan, setPlan] = useState('PREMIUM_30D');
  const [msisdn, setMsisdn] = useState('6281234567890');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const submit: SubmitEventHandler<HTMLFormElement> = async (event) => {
    event.preventDefault();
    setError(null);
    setLoading(true);

    try {
      const response = await fetch(apiUrl('/api/subscribe'), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ userId, provider, plan, msisdn })
      });
      if (!response.ok) {
        const body = await response.json().catch(() => null);
        throw new Error(body?.error || `${response.status} ${response.statusText}`);
      }
      const data = (await response.json()) as SubscribeResponse;
      if (!data.activationToken) throw new Error('Token belum diterima dari server');
      onSubscribed(data.activationToken);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Terjadi kesalahan jaringan');
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className='page page-subscribe'>
      <section className='hero-panel'>
        <div className='hero-top'>
          <button className='back-btn' type='button' disabled>
            ←
          </button>
          <div className='status-bar'>
            <span>9:41</span>
            <span>• • •</span>
          </div>
        </div>
        <div className='hero-brand'>
          <span className='brand-logo'>NETPLAY</span>
          <span className='brand-subtitle'>ORIGINALS</span>
        </div>
      </section>

      <section className='content-panel'>
        <h1>Indico x Netplay</h1>
        <p className='hero-copy'>Klik tombol untuk simulasi subscribe. Setelah dapat token, kamu akan diarahkan ke halaman aktivasi.</p>

        <form className='form-grid' onSubmit={submit}>
          <label className='field'>
            <span>Nama pengguna</span>
            <input value={userId} onChange={(e) => setUserId(e.target.value)} placeholder='user-123' required />
          </label>
          <label className='field'>
            <span>Nomor telepon (msisdn)</span>
            <input value={msisdn} onChange={(e) => setMsisdn(e.target.value)} placeholder='6281234567890' required />
          </label>
          <label className='field'>
            <span>Provider</span>
            <select value={provider} onChange={(e) => setProvider(e.target.value)}>
              <option value='NETPLAY'>NETPLAY</option>
              <option value='DISNEPLAY'>DISNEPLAY</option>
            </select>
          </label>
          <label className='field'>
            <span>Paket</span>
            <select value={plan} onChange={(e) => setPlan(e.target.value)}>
              <option value='PREMIUM_30D'>PREMIUM_30D</option>
              <option value='PREMIUM_7D'>PREMIUM_7D</option>
            </select>
          </label>

          {error && <div className='alert'>Error: {error}</div>}

          <button className='primary-button' type='submit' disabled={loading}>
            {loading ? 'Memproses...' : 'Simulasi Subscribe'}
          </button>
        </form>

        <div className='notice-card'>
          <h2>Syarat & Ketentuan</h2>
          <ol>
            <li>Pelanggan otomatis berlangganan NETPLAY PREMIUM BULANAN selama 24 bulan.</li>
            <li>Pelanggan otomatis berlangganan NETPLAY PREMIUM BULANAN sejak berlangganan paket.</li>
            <li>Berhenti kapan saja di netplay.com/account lalu pilih “Kelola Langganan”.</li>
          </ol>
        </div>
      </section>
    </main>
  );
}

function ActivationPage({ token, onActivated }: { token: string; onActivated: () => void }) {
  const [checked, setChecked] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const activate = async () => {
    setError(null);
    setLoading(true);
    try {
      const response = await fetch(apiUrl('/api/activate'), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ activationToken: token })
      });
      if (!response.ok) {
        const body = await response.json().catch(() => null);
        throw new Error(body?.error || `${response.status} ${response.statusText}`);
      }
      onActivated();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Terjadi kesalahan aktivasi');
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className='page page-activation'>
      <section className='hero-panel hero-panel-activation'>
        <div className='hero-top'>
          <button className='back-btn' type='button' onClick={() => (window.location.hash = 'subscribe')}>
            ←
          </button>
          <div className='status-bar'>
            <span>9:41</span>
            <span>• • •</span>
          </div>
        </div>
        <div className='hero-brand'>
          <span className='brand-logo'>NETPLAY</span>
          <span className='brand-subtitle'>ORIGINALS</span>
        </div>
      </section>

      <section className='content-panel'>
        <h1>Indico x Netplay</h1>
        <p className='hero-copy warning'>Benefit Netplay Anda hanya dapat digunakan setelah langganan Netplay di luar Indico Anda dihentikan.</p>

        <div className='info-card'>
          <div>
            <p className='label'>Token aktivasi</p>
            <p className='token-value'>{token}</p>
          </div>
          <div className='pill'></div>
        </div>

        <div className='notice-card notice-card-compact'>
          <h2>PEMBERITAHUAN</h2>
          <div className='notice-row'>
            <p>Dengan membeli paket ini, Anda menyetujui untuk berlangganan Netplay Premium sesuai dengan syarat dan ketentuan yang berlaku.</p>
            <label className='checkbox-box'>
              <input type='checkbox' checked={checked} onChange={(e) => setChecked(e.target.checked)} />
              <span />
            </label>
          </div>
        </div>

        {error && <div className='alert'>Error: {error}</div>}

        <button className='primary-button full-width' type='button' disabled={!checked || loading} onClick={activate}>
          {loading ? 'Mengaktifkan...' : 'Aktivasi Sekarang'}
        </button>
      </section>
    </main>
  );
}

function StatusPage({ token, onBack }: { token: string; onBack: () => void }) {
  const [status, setStatus] = useState<StatusResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchStatus = async () => {
      setLoading(true);
      setError(null);
      try {
        const response = await fetch(apiUrl(`/api/subscription-status?activationToken=${encodeURIComponent(token)}`));
        if (!response.ok) {
          const body = await response.json().catch(() => null);
          throw new Error(body?.error || `${response.status} ${response.statusText}`);
        }
        setStatus((await response.json()) as StatusResponse);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Terjadi kesalahan saat mengambil status');
      } finally {
        setLoading(false);
      }
    };
    fetchStatus();
  }, [token]);

  return (
    <main className='page page-status'>
      <section className='status-header'>
        <button className='back-link' type='button' onClick={onBack}>
          ← Kembali ke subscribe
        </button>
      </section>

      <section className='status-card'>
        <h1>Status Langganan</h1>
        {loading && <p className='loader'>Memuat data...</p>}
        {error && <div className='alert'>Error: {error}</div>}
        {status && (
          <div className='status-grid'>
            <div>
              <span>Nama pengguna</span>
              <strong>{status.userId}</strong>
            </div>
            <div>
              <span>Provider</span>
              <strong>{status.provider}</strong>
            </div>
            <div>
              <span>Paket</span>
              <strong>{status.plan}</strong>
            </div>
            <div>
              <span>Status</span>
              <strong>{status.subscriptionStatus}</strong>
            </div>
            {status.activatedAt && (
              <div>
                <span>Tanggal aktif</span>
                <strong>{new Date(status.activatedAt).toLocaleString()}</strong>
              </div>
            )}
            <div className='full-row'>
              <span>Subscription Request ID</span>
              <strong>{status.subscriptionRequestId}</strong>
            </div>
          </div>
        )}
      </section>
    </main>
  );
}

export default App;
