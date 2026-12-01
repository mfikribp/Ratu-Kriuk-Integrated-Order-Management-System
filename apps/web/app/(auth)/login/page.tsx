'use client';

import { useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/lib/auth-context';
import { BrandMark } from '@/components/ui';
import Link from 'next/link';

const DEMO_ACCOUNTS = [
  { label: 'Admin', username: 'admin', password: 'admin123', role: 'Pesanan & Katalog' },
  { label: 'Packing', username: 'packing', password: 'packing123', role: 'Kemas Pesanan' },
  { label: 'Produksi', username: 'production', password: 'production123', role: 'Catat Batch' },
];

export default function LoginPage() {
  const router = useRouter();
  const { login, isLoading, isAuthenticated } = useAuth();

  useEffect(() => {
    if (isAuthenticated) {
      router.push('/dashboard');
    }
  }, [isAuthenticated, router]);

  const [formData, setFormData] = useState({ username: '', password: '' });
  const [error, setError] = useState('');
  const [showPassword, setShowPassword] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    if (!formData.username || !formData.password) {
      setError('Username dan password harus diisi');
      return;
    }

    try {
      await login(formData.username, formData.password);
      router.push('/dashboard');
    } catch (err: any) {
      setError(err.message || 'Login gagal. Periksa kembali kredensial Anda.');
    }
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setFormData({ ...formData, [e.target.name]: e.target.value });
  };

  const fillDemo = (username: string, password: string) => {
    setError('');
    setFormData({ username, password });
  };

  return (
    <div className="min-h-screen bg-off-white grid lg:grid-cols-12">
      {/* Left Brand Showcase */}
      <div className="hidden lg:flex lg:col-span-5 relative overflow-hidden bg-[#1f1713] text-white p-12 flex-col justify-between">
        <div
          className="pointer-events-none absolute -top-28 -right-28 h-96 w-96 rounded-full opacity-25 blur-3xl"
          style={{ background: 'radial-gradient(circle, #e86a2b 0%, transparent 70%)' }}
        />
        <div
          className="pointer-events-none absolute -bottom-32 -left-24 h-80 w-80 rounded-full opacity-20 blur-3xl"
          style={{ background: 'radial-gradient(circle, #d24e13 0%, transparent 70%)' }}
        />

        <div className="relative z-10">
          <Link href="/" className="inline-flex flex-col gap-0.5">
            <BrandMark dark />
            <span className="text-xs text-white/60 pl-[50px]">Operasional Internal</span>
          </Link>
        </div>

        <div className="relative z-10 space-y-6 my-auto py-12">
          <h1 className="text-3xl xl:text-4xl font-bold leading-tight tracking-tight text-white">
            Satu meja kerja untuk pesanan, packing, dan produksi harian.
          </h1>
          <p className="text-sm text-white/70 leading-relaxed max-w-md">
            Catat pesanan manual maupun impor marketplace dalam satu alur yang terpantau dari dapur produksi hingga paket siap kirim.
          </p>

          <div className="grid gap-3 pt-2 max-w-md">
            <div className="rounded-xl border border-white/10 bg-white/5 px-4 py-3">
              <p className="text-sm font-semibold text-white">Admin &amp; Owner</p>
              <p className="text-xs text-white/60 mt-0.5">Kelola pesanan, impor CSV marketplace, produk, dan pelanggan.</p>
            </div>
            <div className="rounded-xl border border-white/10 bg-white/5 px-4 py-3">
              <p className="text-sm font-semibold text-white">Tim Packing</p>
              <p className="text-xs text-white/60 mt-0.5">Pantau antrian pesanan diproses dan tandai paket selesai dikemas.</p>
            </div>
            <div className="rounded-xl border border-white/10 bg-white/5 px-4 py-3">
              <p className="text-sm font-semibold text-white">Tim Produksi</p>
              <p className="text-xs text-white/60 mt-0.5">Catat hasil batch produksi harian per varian produk dalam kilogram.</p>
            </div>
          </div>
        </div>

        <p className="relative z-10 text-xs text-white/40">
          Ratu Kriuk &copy; {new Date().getFullYear()}
        </p>
      </div>

      {/* Right Login Panel */}
      <div className="lg:col-span-7 flex flex-col justify-center items-center px-6 py-10 sm:px-10">
        <div className="w-full max-w-md">
          {/* Mobile Brand Header */}
          <div className="lg:hidden flex items-center justify-center gap-3 mb-8">
            <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-orange-600 text-white font-bold text-lg">
              RK
            </span>
            <div>
              <h1 className="text-xl font-bold text-charcoal leading-none">Ratu Kriuk</h1>
              <p className="text-xs text-gray-500 mt-1">Sistem Pencatatan Pesanan Terpadu</p>
            </div>
          </div>

          <div className="bg-white rounded-2xl border border-hairline shadow-card p-7 sm:p-9">
            <div className="mb-6">
              <h2 className="text-2xl font-bold text-charcoal tracking-tight">Masuk ke akun</h2>
              <p className="text-sm text-gray-500 mt-1">
                Masukkan username dan password sesuai peran Anda.
              </p>
            </div>

            <form onSubmit={handleSubmit} className="space-y-5">
              {error && (
                <div className="flex items-start gap-2.5 bg-red-50 border border-red-200 text-red-700 px-3.5 py-2.5 rounded-lg text-sm">
                  <svg
                    className="w-4 h-4 mt-0.5 shrink-0"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                  >
                    <circle cx="12" cy="12" r="10" />
                    <path d="M12 8v4" />
                    <path d="M12 16h.01" />
                  </svg>
                  <span>{error}</span>
                </div>
              )}

              <div>
                <label htmlFor="username" className="block text-sm font-medium text-charcoal mb-1.5">
                  Username
                </label>
                <input
                  id="username"
                  name="username"
                  type="text"
                  autoComplete="username"
                  value={formData.username}
                  onChange={handleChange}
                  className="w-full px-3.5 py-2.5 bg-white border border-gray-300 rounded-lg text-sm text-charcoal placeholder:text-gray-400 focus:outline-none focus:ring-2 focus:ring-orange-500/30 focus:border-orange-600 transition-colors"
                  placeholder="Contoh: admin"
                />
              </div>

              <div>
                <label htmlFor="password" className="block text-sm font-medium text-charcoal mb-1.5">
                  Password
                </label>
                <div className="relative">
                  <input
                    id="password"
                    name="password"
                    type={showPassword ? 'text' : 'password'}
                    autoComplete="current-password"
                    value={formData.password}
                    onChange={handleChange}
                    className="w-full pl-3.5 pr-11 py-2.5 bg-white border border-gray-300 rounded-lg text-sm text-charcoal placeholder:text-gray-400 focus:outline-none focus:ring-2 focus:ring-orange-500/30 focus:border-orange-600 transition-colors"
                    placeholder="Masukkan password"
                  />
                  <button
                    type="button"
                    onClick={() => setShowPassword(!showPassword)}
                    aria-label={showPassword ? 'Sembunyikan password' : 'Tampilkan password'}
                    className="absolute right-2.5 top-1/2 -translate-y-1/2 p-1.5 rounded-md text-gray-400 hover:text-charcoal hover:bg-gray-100 transition-colors"
                  >
                    {showPassword ? (
                      <svg className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
                        <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94" />
                        <path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19" />
                        <path d="m1 1 22 22" />
                      </svg>
                    ) : (
                      <svg className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
                        <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z" />
                        <circle cx="12" cy="12" r="3" />
                      </svg>
                    )}
                  </button>
                </div>
              </div>

              <button
                type="submit"
                disabled={isLoading}
                className="w-full bg-orange-600 text-white py-2.5 px-4 rounded-lg text-sm font-semibold hover:bg-orange-700 active:scale-[0.99] focus:outline-none focus:ring-2 focus:ring-orange-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-all"
              >
                {isLoading ? 'Memproses...' : 'Masuk'}
              </button>
            </form>

            <div className="mt-6 pt-5 border-t border-hairline">
              <p className="text-xs font-medium text-gray-500 mb-2.5">
                Akun demo cepat (klik untuk mengisi):
              </p>
              <div className="grid grid-cols-3 gap-2">
                {DEMO_ACCOUNTS.map((acc) => {
                  const selected = formData.username === acc.username;
                  return (
                    <button
                      key={acc.username}
                      type="button"
                      onClick={() => fillDemo(acc.username, acc.password)}
                      className={`text-left rounded-lg border px-2.5 py-2 transition-colors ${
                        selected
                          ? 'border-orange-500 bg-orange-50/70'
                          : 'border-hairline bg-off-white/60 hover:border-orange-200 hover:bg-orange-50/40'
                      }`}
                    >
                      <span className="block text-xs font-semibold text-charcoal">{acc.label}</span>
                      <span className="block text-[11px] text-gray-500 truncate">{acc.role}</span>
                    </button>
                  );
                })}
              </div>
            </div>
          </div>

          <div className="text-center mt-6">
            <Link href="/" className="text-sm font-medium text-orange-600 hover:text-orange-700">
              ← Kembali ke halaman utama
            </Link>
          </div>
        </div>
      </div>
    </div>
  );
}
