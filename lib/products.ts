export interface Product {
  id: string;
  name: string;
  price: number;
  description: string;
  image: string;
  dimensions?: string;
  status: 'available' | 'sold';
}

export const products: Product[] = [
  {
    id: '1',
    name: 'Amethyst Cluster',
    price: 45,
    description: 'Stunning purple amethyst cluster with deep color saturation. Known for its calming properties and beautiful crystalline structure. Perfect for meditation spaces.',
    image: 'https://images.unsplash.com/photo-1574856344991-aaa31b6f4ce3?w=800&q=80',
    dimensions: '4" x 3" x 2.5"',
    status: 'available',
  },
  {
    id: '2',
    name: 'Rose Quartz Heart',
    price: 28,
    description: 'Smooth polished rose quartz carved into a heart shape. Soft pink hues symbolize love and compassion. A perfect gift or addition to any crystal collection.',
    image: 'https://images.unsplash.com/photo-1615800001234-f5e1220c711e?w=800&q=80',
    dimensions: '2.5" x 2.5" x 1"',
    status: 'available',
  },
  {
    id: '3',
    name: 'Citrine Point',
    price: 35,
    description: 'Natural citrine crystal point with golden yellow coloring. Known as the "success stone" for its energizing properties. Natural termination with beautiful clarity.',
    image: 'https://images.unsplash.com/photo-1611689342806-0863700ce1e4?w=800&q=80',
    dimensions: '3.5" tall',
    status: 'available',
  },
  {
    id: '4',
    name: 'Labradorite Palm Stone',
    price: 22,
    description: 'Mesmerizing labradorite with blue and green flash. Smooth oval shape perfect for holding during meditation. Each stone displays unique color play.',
    image: 'https://images.unsplash.com/photo-1582719478250-c89cae4dc85b?w=800&q=80',
    dimensions: '2" x 1.5"',
    status: 'available',
  },
  {
    id: '5',
    name: 'Black Tourmaline Raw',
    price: 18,
    description: 'Raw black tourmaline specimen with natural striated texture. Prized for its protective and grounding energy. Unpolished, natural formation.',
    image: 'https://images.unsplash.com/photo-1610701596007-11502861dcfa?w=800&q=80',
    dimensions: '3" x 2" x 1.5"',
    status: 'available',
  },
  {
    id: '6',
    name: 'Clear Quartz Sphere',
    price: 52,
    description: 'Highly polished clear quartz sphere with excellent clarity. Known as the "master healer" crystal. Includes display stand. Beautiful rainbow inclusions when held to light.',
    image: 'https://images.unsplash.com/photo-1518709594023-6eab9bab7b23?w=800&q=80',
    dimensions: '3" diameter',
    status: 'available',
  },
  {
    id: '7',
    name: "Tiger's Eye Tumbled Set",
    price: 15,
    description: 'Set of 5 polished tiger\'s eye stones with golden chatoyant bands. Smooth tumbled finish perfect for pocket stones or crystal grids. Rich brown and gold coloring.',
    image: 'https://images.unsplash.com/photo-1603047687212-c6fb515b4cfe?w=800&q=80',
    dimensions: '1-1.5" each',
    status: 'available',
  },
  {
    id: '8',
    name: 'Celestite Geode',
    price: 68,
    description: 'Rare celestite geode with pale blue crystal formations inside. Delicate and ethereal appearance. Known for promoting peace and mental clarity.',
    image: 'https://images.unsplash.com/photo-1635096054280-e00e5b2e5b93?w=800&q=80',
    dimensions: '5" x 4" x 3"',
    status: 'available',
  },
];

export function getProductById(id: string): Product | undefined {
  return products.find(product => product.id === id);
}

export function getFeaturedProducts(count: number = 6): Product[] {
  return products.slice(0, count);
}
