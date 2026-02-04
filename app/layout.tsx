import type { Metadata } from 'next';
import { Inter } from 'next/font/google';
import './globals.css';
import Header from '@/components/Header';
import Footer from '@/components/Footer';

const inter = Inter({ subsets: ['latin'] });

export const metadata: Metadata = {
  title: 'Blueboyturqoise - Natural Gemstones & Crystals',
  description: 'Hand-selected collection of beautiful gemstones and crystals. Each piece is unique with its own energy and beauty.',
  keywords: ['gemstones', 'crystals', 'minerals', 'amethyst', 'quartz', 'healing crystals'],
  openGraph: {
    title: 'Blueboyturqoise - Natural Gemstones & Crystals',
    description: 'Hand-selected collection of beautiful gemstones and crystals',
    type: 'website',
    images: ['/og-image.jpg'],
  },
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body className={inter.className}>
        <Header />
        <main className="min-h-screen">{children}</main>
        <Footer />
      </body>
    </html>
  );
}
