import Hero from '@/components/Hero';
import ProductGrid from '@/components/ProductGrid';
import { getFeaturedProducts } from '@/lib/products';
import Link from 'next/link';

export default function Home() {
  const featuredProducts = getFeaturedProducts(6);

  return (
    <>
      <Hero />

      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
        <div className="text-center mb-12">
          <h2 className="text-3xl sm:text-4xl font-bold text-slate mb-4">
            Featured Collection
          </h2>
          <p className="text-gray-600 max-w-2xl mx-auto">
            Explore our carefully curated selection of gemstones and crystals.
            Each piece is photographed to show its true beauty and character.
          </p>
        </div>

        <ProductGrid products={featuredProducts} />

        <div className="text-center mt-12">
          <Link
            href="/collection"
            className="inline-block bg-gradient-to-r from-primary to-accent text-white px-8 py-3 rounded-full font-semibold hover:shadow-lg transition-all duration-300 transform hover:-translate-y-1"
          >
            View Full Collection
          </Link>
        </div>
      </section>

      <section className="bg-blue-gray py-16">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="bg-white rounded-2xl shadow-lg p-8 sm:p-12">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-8 items-center">
              <div>
                <h2 className="text-3xl font-bold text-slate mb-4">
                  Ready to Start Your Collection?
                </h2>
                <p className="text-gray-600 mb-6">
                  Connect with us on Instagram or send an email to inquire about any of our pieces.
                  We're happy to provide additional photos, measurements, or answer any questions.
                </p>
                <div className="space-y-3">
                  <a
                    href="https://instagram.com/blueboyturqoise"
                    target="_blank"
                    rel="noopener noreferrer"
                    className="flex items-center space-x-3 text-primary hover:text-accent transition-colors"
                  >
                    <svg className="w-6 h-6" fill="currentColor" viewBox="0 0 24 24">
                      <path d="M12 2.163c3.204 0 3.584.012 4.85.07 3.252.148 4.771 1.691 4.919 4.919.058 1.265.069 1.645.069 4.849 0 3.205-.012 3.584-.069 4.849-.149 3.225-1.664 4.771-4.919 4.919-1.266.058-1.644.07-4.85.07-3.204 0-3.584-.012-4.849-.07-3.26-.149-4.771-1.699-4.919-4.92-.058-1.265-.07-1.644-.07-4.849 0-3.204.013-3.583.07-4.849.149-3.227 1.664-4.771 4.919-4.919 1.266-.057 1.645-.069 4.849-.069zm0-2.163c-3.259 0-3.667.014-4.947.072-4.358.2-6.78 2.618-6.98 6.98-.059 1.281-.073 1.689-.073 4.948 0 3.259.014 3.668.072 4.948.2 4.358 2.618 6.78 6.98 6.98 1.281.058 1.689.072 4.948.072 3.259 0 3.668-.014 4.948-.072 4.354-.2 6.782-2.618 6.979-6.98.059-1.28.073-1.689.073-4.948 0-3.259-.014-3.667-.072-4.947-.196-4.354-2.617-6.78-6.979-6.98-1.281-.059-1.69-.073-4.949-.073zm0 5.838c-3.403 0-6.162 2.759-6.162 6.162s2.759 6.163 6.162 6.163 6.162-2.759 6.162-6.163c0-3.403-2.759-6.162-6.162-6.162zm0 10.162c-2.209 0-4-1.79-4-4 0-2.209 1.791-4 4-4s4 1.791 4 4c0 2.21-1.791 4-4 4zm6.406-11.845c-.796 0-1.441.645-1.441 1.44s.645 1.44 1.441 1.44c.795 0 1.439-.645 1.439-1.44s-.644-1.44-1.439-1.44z"/>
                    </svg>
                    <span className="font-medium">@blueboyturqoise</span>
                  </a>
                  <a
                    href="mailto:contact@blueboyturqoise.com"
                    className="flex items-center space-x-3 text-primary hover:text-accent transition-colors"
                  >
                    <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                    </svg>
                    <span className="font-medium">contact@blueboyturqoise.com</span>
                  </a>
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div className="bg-blue-gray rounded-lg p-6 text-center">
                  <div className="text-3xl font-bold text-primary mb-2">8+</div>
                  <div className="text-sm text-gray-600">Unique Pieces</div>
                </div>
                <div className="bg-blue-gray rounded-lg p-6 text-center">
                  <div className="text-3xl font-bold text-primary mb-2">100%</div>
                  <div className="text-sm text-gray-600">Authentic</div>
                </div>
                <div className="bg-blue-gray rounded-lg p-6 text-center">
                  <div className="text-3xl font-bold text-primary mb-2">Fast</div>
                  <div className="text-sm text-gray-600">Response</div>
                </div>
                <div className="bg-blue-gray rounded-lg p-6 text-center">
                  <div className="text-3xl font-bold text-primary mb-2">Care</div>
                  <div className="text-sm text-gray-600">Packaged</div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>
    </>
  );
}
