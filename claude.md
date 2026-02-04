# Claude Context - Blueboyturqoise Gemstone Website

Last updated: 2026-02-03

## About This Project

**Blueboyturqoise** - A modern, mobile-first mockup website for showcasing a curated collection of natural gemstones and crystals. Built for a friend's Instagram-based gem business.

**Status:** Mockup complete - ready for deployment and feedback

**Brand:** Blueboyturqoise (@blueboyturqoise on Instagram)

---

## Project Structure

```
finance-report/ (will be renamed)
├── .claude/              # Claude Code configuration
├── app/                  # Next.js App Router pages
│   ├── page.tsx         # Homepage with hero + featured products
│   ├── collection/      # Full product gallery
│   ├── about/           # About page
│   ├── product/[id]/    # Dynamic product pages
│   ├── layout.tsx       # Root layout with Header/Footer
│   └── globals.css      # Global styles
├── components/          # React components
│   ├── Header.tsx       # Navigation with brand logo
│   ├── Footer.tsx       # Footer with contact info
│   ├── Hero.tsx         # Homepage hero section
│   ├── ProductCard.tsx  # Individual product card
│   └── ProductGrid.tsx  # Responsive product grid
├── lib/
│   └── products.ts      # Product data (currently hardcoded)
├── public/images/       # Product images (placeholder URLs for now)
└── claude.md            # This file
```

---

## Tech Stack

**Language:** TypeScript
**Framework:** Next.js 14 (App Router)
**Styling:** Tailwind CSS
**Deployment:** Vercel
**Images:** Unsplash (placeholders) → will use actual product photos

---

## Design System

### Color Palette (Turquoise Theme)
- **Primary:** `#14B8A6` (Turquoise)
- **Accent:** `#0D9488` (Deep Teal)
- **Secondary:** `#22D3EE` (Light Cyan)
- **Background:** `#FFFFFF` (White)
- **Blue-Gray:** `#F0F9FF` (Light Blue-Gray accents)
- **Slate:** `#1E293B` (Dark text)

### Typography
- **Font:** Inter (Google Fonts)
- **Headings:** Bold, large sizes
- **Body:** Clean, readable

### Layout
- **Mobile:** 1 column grid
- **Tablet:** 2 columns
- **Desktop:** 3-4 columns
- **Features:** Hover effects, smooth transitions, card-based design

---

## Development Preferences

### Code Style
- TypeScript for type safety
- React Server Components (Next.js 14 App Router)
- Tailwind utility classes for styling
- Clean component structure
- Mobile-first responsive design

### Git Workflow
- Descriptive commit messages
- Include Co-Authored-By attribution
- Main branch for production

---

## Current Status

### Completed
- [x] Next.js 14 project setup with TypeScript + Tailwind
- [x] Color scheme and design system
- [x] Homepage with hero section
- [x] Product grid and card components
- [x] Collection page (full gallery)
- [x] Dynamic product detail pages
- [x] About page
- [x] Header with navigation
- [x] Footer with contact info
- [x] 8 placeholder products with Unsplash images
- [x] Mobile-responsive design
- [x] Instagram CTAs throughout
- [x] 404 page
- [x] README documentation

### Next Steps (Post-Deployment)
- [ ] Deploy to Vercel
- [ ] Get feedback from friend
- [ ] Replace placeholder images with actual product photos
- [ ] Decide on Airtable integration (optional)
- [ ] Add custom domain (if desired)
- [ ] Consider adding product filtering/search

---

## Product Data

### Current Approach (Mockup)
- Hardcoded in `lib/products.ts`
- 8 placeholder products with descriptions, prices, dimensions
- Unsplash images (free, high-quality gemstone photos)

### Product Interface
```typescript
interface Product {
  id: string
  name: string
  price: number
  description: string
  image: string
  dimensions?: string
  status: 'available' | 'sold'
}
```

### Future: Airtable Integration (Optional)
If the friend wants to manage products via Airtable:
1. Install `airtable` package
2. Add `.env.local` with API credentials
3. Replace `lib/products.ts` data fetching
4. Enable ISR for automatic updates
5. Migration should take ~30 minutes

The Product interface stays the same, making it easy to swap data sources.

---

## Deployment

### Vercel (Recommended)
1. Push to GitHub repo
2. Import in Vercel dashboard
3. Auto-detects Next.js settings
4. Deploy with one click
5. Get shareable URL

### Custom Domain
- Can add custom domain in Vercel settings
- Example: `blueboyturqoise.com`

---

## Key Features

### Mobile-First Design
- Optimized for Instagram traffic (mobile users)
- Touch-friendly buttons and cards
- Fast-loading optimized images
- Responsive navigation

### Instagram Integration
- Links to @blueboyturqoise throughout
- "Message on Instagram" CTAs
- Email contact as alternative
- Brand logo in header

### Product Showcase
- Beautiful grid layout
- Hover effects with lift + glow
- High-quality images (next/image optimization)
- Individual product pages with details
- "You May Also Like" recommendations

### Contact Options
- Instagram DM links
- Email contact (contact@blueboyturqoise.com)
- Multiple CTAs throughout site
- Personal touch messaging

---

## Notes

### Architecture Decisions
- **Next.js 14 App Router:** Modern, fast, Vercel-optimized
- **Static Generation:** Fast page loads, good SEO
- **Hardcoded Data (for now):** Simple mockup, easy to migrate to CMS later
- **Tailwind CSS:** Rapid styling, consistent design
- **TypeScript:** Type safety, better DX

### Known Limitations (Mockup Phase)
- Using placeholder images from Unsplash (not actual products)
- No backend or database (static site)
- No admin panel for content management
- No shopping cart or checkout (Instagram DM for purchases)
- Email is placeholder (contact@blueboyturqoise.com)

### Future Enhancements (If Needed)
- Airtable integration for dynamic content
- Product search and filtering
- Image gallery/lightbox on product pages
- Blog/news section
- Newsletter signup
- Analytics integration
- SEO optimization with real content

---

## Image Sources

All placeholder images sourced from:
- [Unsplash](https://unsplash.com/s/photos/gemstone) - Free, high-quality photos
- Attribution included in footer

When ready for production, replace with:
- Actual product photos
- Consistent photography style
- Multiple angles per product
- High-resolution images

---

## Contact Flow

**Current Setup:**
1. User browses collection
2. Finds product they like
3. Clicks "Message on Instagram" or "Send Email"
4. Direct communication with seller
5. Payment and shipping arranged directly

**Future Consideration:**
- Could add Shopify/payment integration if business scales
- For now, Instagram DM keeps it personal and simple
