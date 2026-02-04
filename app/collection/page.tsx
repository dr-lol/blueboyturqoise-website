import ProductGrid from '@/components/ProductGrid';
import { products } from '@/lib/products';

export const metadata = {
  title: 'Collection - Blueboyturqoise',
  description: 'Browse our complete collection of natural gemstones and crystals.',
};

export default function CollectionPage() {
  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12">
      <div className="text-center mb-12">
        <h1 className="text-4xl sm:text-5xl font-bold text-slate mb-4">
          Our Full Collection
        </h1>
        <p className="text-lg text-gray-600 max-w-2xl mx-auto">
          Browse all available gemstones and crystals. Each piece is unique and hand-selected
          for its exceptional quality and beauty.
        </p>
      </div>

      <div className="mb-8 flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center space-x-2">
          <span className="text-gray-600">
            {products.filter(p => p.status === 'available').length} of {products.length} available
          </span>
        </div>

        <div className="flex items-center space-x-4">
          <label className="text-sm text-gray-600">Sort by:</label>
          <select className="border border-gray-300 rounded-lg px-4 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary">
            <option>Featured</option>
            <option>Price: Low to High</option>
            <option>Price: High to Low</option>
            <option>Newest</option>
          </select>
        </div>
      </div>

      <ProductGrid products={products} />

      <div className="mt-16 bg-blue-gray rounded-2xl p-8 text-center">
        <h2 className="text-2xl font-bold text-slate mb-4">
          Looking for Something Specific?
        </h2>
        <p className="text-gray-600 mb-6">
          Can't find what you're looking for? Reach out to us! We're always adding new pieces
          and can help you find the perfect gemstone.
        </p>
        <div className="flex flex-col sm:flex-row items-center justify-center gap-4">
          <a
            href="https://instagram.com/blueboyturqoise"
            target="_blank"
            rel="noopener noreferrer"
            className="bg-gradient-to-r from-primary to-accent text-white px-6 py-3 rounded-full font-semibold hover:shadow-lg transition-all duration-300"
          >
            Message on Instagram
          </a>
          <a
            href="mailto:contact@blueboyturqoise.com"
            className="border-2 border-primary text-primary px-6 py-3 rounded-full font-semibold hover:bg-primary hover:text-white transition-all duration-300"
          >
            Send Email
          </a>
        </div>
      </div>
    </div>
  );
}
