# Blueboyturqoise - Gemstone Collection Website

A beautiful, modern mockup website for showcasing a curated collection of natural gemstones and crystals. Built with Next.js 14 and Tailwind CSS, optimized for mobile users (especially Instagram traffic).

## Features

- 🎨 **Modern Design** - Clean, minimal layout with turquoise accent colors
- 📱 **Mobile-First** - Fully responsive, optimized for Instagram users
- ⚡ **Fast Performance** - Next.js 14 with image optimization
- 🖼️ **Beautiful Gallery** - Grid-based product showcase with hover effects
- 💎 **Product Pages** - Detailed individual product pages
- 🔗 **Instagram Integration** - Direct links to @blueboyturqoise
- 📧 **Contact Options** - Instagram DM and email CTAs

## Tech Stack

- **Framework:** Next.js 14 (App Router)
- **Styling:** Tailwind CSS
- **Language:** TypeScript
- **Deployment:** Vercel-ready
- **Images:** Optimized with next/image

## Project Structure

```
├── app/
│   ├── page.tsx              # Homepage with hero + featured products
│   ├── collection/           # Full product gallery
│   ├── about/                # About page
│   ├── product/[id]/         # Dynamic product detail pages
│   ├── layout.tsx            # Root layout with Header/Footer
│   └── globals.css           # Global styles
├── components/
│   ├── Header.tsx            # Navigation with brand logo
│   ├── Footer.tsx            # Footer with contact info
│   ├── Hero.tsx              # Homepage hero section
│   ├── ProductCard.tsx       # Individual product card
│   └── ProductGrid.tsx       # Responsive product grid
├── lib/
│   └── products.ts           # Product data (hardcoded for mockup)
└── public/
    └── images/               # Product images
```

## Getting Started

### Prerequisites

- Node.js 18+ and npm

### Installation

```bash
# Install dependencies
npm install

# Run development server
npm run dev

# Build for production
npm run build

# Start production server
npm start
```

Open [http://localhost:3000](http://localhost:3000) to view the site.

## Product Data

Currently using hardcoded product data in `lib/products.ts` with 8 placeholder products. Each product includes:

- Name and description
- Price
- Dimensions
- Status (available/sold)
- High-quality image URLs from Unsplash

### Future: Airtable Integration

The architecture is designed to easily add Airtable as a CMS:

1. Install Airtable SDK: `npm install airtable`
2. Add environment variables to `.env.local`:
   ```
   AIRTABLE_API_KEY=your_key
   AIRTABLE_BASE_ID=your_base_id
   ```
3. Replace hardcoded data in `lib/products.ts` with Airtable API calls
4. Enable ISR (Incremental Static Regeneration) for automatic updates

The `Product` interface remains the same, making migration seamless.

## Deployment

### Deploy to Vercel (Recommended)

1. Push code to GitHub repository
2. Import project in [Vercel Dashboard](https://vercel.com)
3. Vercel auto-detects Next.js and configures build settings
4. Deploy with one click

Your site will be live at `https://your-project.vercel.app`

### Custom Domain

In Vercel project settings, add a custom domain (e.g., `blueboyturqoise.com`)

## Customization

### Colors

Edit `tailwind.config.ts` to change the color scheme:

```typescript
colors: {
  primary: '#14B8A6',    // Turquoise
  accent: '#0D9488',     // Deep teal
  secondary: '#22D3EE',  // Light cyan
}
```

### Products

Edit `lib/products.ts` to add/modify products:

```typescript
{
  id: '9',
  name: 'Your Gemstone',
  price: 50,
  description: 'Description here...',
  image: 'https://...',
  dimensions: '3" x 2"',
  status: 'available',
}
```

### Content

- **Homepage Hero:** `components/Hero.tsx`
- **About Page:** `app/about/page.tsx`
- **Contact Info:** `components/Footer.tsx`

## Image Credits

Placeholder images sourced from [Unsplash](https://unsplash.com) for demonstration purposes. Replace with actual product photos in production.

## Browser Support

- Chrome/Edge (latest)
- Firefox (latest)
- Safari (latest)
- Mobile browsers (iOS Safari, Chrome Mobile)

## License

Private project for Blueboyturqoise.

---

**Built with ❤️ using Next.js and Tailwind CSS**
