import Link from 'next/link';
import Image from 'next/image';
import { Product } from '@/lib/products';

interface ProductCardProps {
  product: Product;
}

export default function ProductCard({ product }: ProductCardProps) {
  return (
    <Link href={`/product/${product.id}`}>
      <div className="group relative bg-white rounded-lg overflow-hidden shadow-md hover:shadow-xl transition-all duration-300 transform hover:-translate-y-2 border border-gray-100 hover:border-primary">
        <div className="relative aspect-square overflow-hidden bg-blue-gray">
          <Image
            src={product.image}
            alt={product.name}
            fill
            className="object-cover group-hover:scale-110 transition-transform duration-500"
            sizes="(max-width: 768px) 100vw, (max-width: 1200px) 50vw, 33vw"
          />
          {product.status === 'sold' && (
            <div className="absolute inset-0 bg-black bg-opacity-50 flex items-center justify-center">
              <span className="bg-red-500 text-white px-4 py-2 rounded-full font-semibold">
                SOLD
              </span>
            </div>
          )}
        </div>

        <div className="p-4">
          <h3 className="text-lg font-semibold text-slate mb-1 group-hover:text-primary transition-colors">
            {product.name}
          </h3>

          {product.dimensions && (
            <p className="text-xs text-gray-500 mb-2">{product.dimensions}</p>
          )}

          <p className="text-sm text-gray-600 line-clamp-2 mb-3">
            {product.description}
          </p>

          <div className="flex items-center justify-between">
            <span className="text-2xl font-bold text-primary">
              ${product.price}
            </span>

            {product.status === 'available' && (
              <span className="text-sm text-accent font-medium px-3 py-1 bg-blue-gray rounded-full">
                Available
              </span>
            )}
          </div>
        </div>

        <div className="absolute inset-0 border-2 border-transparent group-hover:border-primary rounded-lg pointer-events-none transition-colors duration-300"></div>
      </div>
    </Link>
  );
}
