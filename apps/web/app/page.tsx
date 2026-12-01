import type { Metadata } from 'next';
import Link from 'next/link';
import { BrandMark } from '@/components/ui';

export const metadata: Metadata = {
  title: 'Ratu Kriuk — Sistem Pencatatan Pesanan Terpadu',
  description:
    'Aplikasi internal untuk menyatukan pesanan pelanggan, impor marketplace, status pesanan, packing, dan produksi.',
};

const PILLARS = [
  {
    title: 'Pesanan & Impor CSV',
    desc: 'Gabungkan input pesanan manual dan unggah ekspor marketplace dalam satu inbox terpusat.',
  },
  {
    title: 'Antrian Packing',
    desc: 'Tim packing melihat daftar item yang harus dikemas dan menandai paket siap kirim.',
  },
  {
    title: 'Catatan Produksi',
    desc: 'Rekam batch produksi harian dalam kilogram untuk memantau ketersediaan stok varian.',
  },
];

export default function Home() {
  return (
    <main className="min-h-screen bg-off-white flex flex-col justify-between px-6 py-8 sm:px-10">
      <header className="max-w-5xl w-full mx-auto flex items-center justify-between">
        <BrandMark size="sm" />
        <Link
          href="/login"
          className="text-sm font-semibold text-orange-600 hover:text-orange-700"
        >
          Masuk
        </Link>
      </header>

      <section className="max-w-5xl w-full mx-auto my-auto py-16">
        <div className="max-w-2xl">
          <span className="inline-flex items-center rounded-full bg-orange-50 border border-orange-200 px-3 py-1 text-xs font-semibold text-orange-700 mb-5">
            Sistem Operasional Internal
          </span>
          <h1 className="text-4xl sm:text-5xl font-bold text-charcoal tracking-tight leading-[1.12]">
            Kelola pesanan, packing, dan produksi Ratu Kriuk dalam satu alur.
          </h1>
          <p className="text-base sm:text-lg text-gray-600 mt-4 leading-relaxed">
            Dari pencatatan pesanan manual dan impor marketplace hingga konfirmasi packing dan batch produksi harian.
          </p>
          <div className="mt-8 flex flex-wrap items-center gap-3">
            <Link
              href="/login"
              className="inline-flex items-center justify-center bg-orange-600 text-white px-6 py-3 rounded-lg text-sm font-semibold hover:bg-orange-700 transition-colors shadow-sm"
            >
              Masuk ke Aplikasi
            </Link>
            <Link
              href="/dashboard"
              className="inline-flex items-center justify-center bg-white border border-hairline text-charcoal px-5 py-3 rounded-lg text-sm font-medium hover:bg-gray-50 transition-colors"
            >
              Buka Dashboard
            </Link>
          </div>
        </div>

        <div className="grid sm:grid-cols-3 gap-4 mt-14">
          {PILLARS.map((item) => (
            <div
              key={item.title}
              className="bg-white rounded-xl border border-hairline shadow-card p-5"
            >
              <h2 className="font-semibold text-charcoal">{item.title}</h2>
              <p className="text-sm text-gray-500 mt-1.5 leading-relaxed">{item.desc}</p>
            </div>
          ))}
        </div>
      </section>

      <footer className="max-w-5xl w-full mx-auto text-xs text-gray-400">
        Ratu Kriuk &mdash; Sistem Pencatatan Pesanan Terpadu
      </footer>
    </main>
  );
}
