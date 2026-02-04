# Deployment Guide - Blueboyturqoise Website

This guide walks through deploying the Blueboyturqoise gemstone website to Vercel.

## Prerequisites

- GitHub account
- Vercel account (free tier is sufficient)
- Git installed locally

## Step 1: Push to GitHub

1. Create a new repository on GitHub (e.g., `blueboyturqoise-website`)

2. Initialize git and push the code:

```bash
git init
git add .
git commit -m "Initial commit: Blueboyturqoise gemstone website mockup

- Next.js 14 with TypeScript and Tailwind CSS
- Homepage with hero section and featured products
- Collection page with full product gallery
- Dynamic product detail pages
- About page with brand story
- 8 placeholder products with Unsplash images
- Mobile-first responsive design
- Instagram integration throughout

Co-Authored-By: Claude Sonnet 4.5 <noreply@anthropic.com>"

git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/blueboyturqoise-website.git
git push -u origin main
```

## Step 2: Deploy to Vercel

### Option A: Via Vercel Dashboard (Recommended for first deployment)

1. Go to [vercel.com](https://vercel.com) and sign in
2. Click "Add New Project"
3. Import your GitHub repository
4. Vercel will auto-detect Next.js and configure:
   - **Framework Preset:** Next.js
   - **Build Command:** `npm run build`
   - **Output Directory:** `.next`
   - **Install Command:** `npm install`
5. Click "Deploy"
6. Wait 2-3 minutes for deployment to complete
7. Your site will be live at `https://your-project.vercel.app`

### Option B: Via Vercel CLI

```bash
# Install Vercel CLI globally
npm i -g vercel

# Deploy from project directory
vercel

# Follow prompts:
# - Set up and deploy: Y
# - Link to existing project: N
# - Project name: blueboyturqoise
# - Directory: ./
# - Override settings: N

# Deploy to production
vercel --prod
```

## Step 3: Custom Domain (Optional)

If you want a custom domain like `blueboyturqoise.com`:

1. In Vercel project settings, go to "Domains"
2. Add your custom domain
3. Update your domain's DNS settings with the provided records:
   - **A Record:** `76.76.21.21`
   - **CNAME Record:** `cname.vercel-dns.com`
4. Wait for DNS propagation (can take 24-48 hours)

## Step 4: Environment Variables (Future)

When you add Airtable integration later:

1. In Vercel project settings, go to "Environment Variables"
2. Add:
   - `AIRTABLE_API_KEY`: Your Airtable API key
   - `AIRTABLE_BASE_ID`: Your Airtable base ID
3. Redeploy for changes to take effect

## Continuous Deployment

Vercel automatically deploys on every push to `main`:

1. Make changes locally
2. Commit and push to GitHub:
   ```bash
   git add .
   git commit -m "Update: description of changes"
   git push
   ```
3. Vercel deploys automatically
4. Check deployment status in Vercel dashboard

## Preview Deployments

Every pull request gets a preview deployment:

1. Create a new branch:
   ```bash
   git checkout -b feature/new-products
   ```
2. Make changes and push
3. Create PR on GitHub
4. Vercel creates preview URL for testing
5. Merge PR when ready → auto-deploys to production

## Build Verification

Before deploying, test the production build locally:

```bash
# Build for production
npm run build

# Start production server
npm start

# Visit http://localhost:3000
```

## Troubleshooting

### Build Fails on Vercel

- Check build logs in Vercel dashboard
- Ensure `package.json` has correct scripts
- Verify all dependencies are in `dependencies`, not `devDependencies`

### Images Not Loading

- Vercel supports next/image optimization by default
- External images from Unsplash should work automatically
- If using custom images, add domains to `next.config.ts`

### Custom Domain Not Working

- Verify DNS records are correct
- Wait 24-48 hours for DNS propagation
- Use `dig yourdomain.com` to check DNS status

## Performance Tips

The site is already optimized, but you can:

1. **Analytics:** Add Vercel Analytics in project settings
2. **Speed Insights:** Enable Web Vitals tracking
3. **Edge Functions:** Already using Next.js edge runtime
4. **Image Optimization:** Already configured with next/image

## Cost

**Current setup is FREE:**
- Vercel Free Tier includes:
  - Unlimited deployments
  - Automatic HTTPS
  - Global CDN
  - 100 GB bandwidth/month
  - Custom domains

**Paid tiers only needed if:**
- You exceed 100 GB bandwidth/month
- Need team collaboration features
- Want commercial support

## Next Steps After Deployment

1. Share the URL with your friend for feedback
2. Replace placeholder images with actual product photos
3. Update product data in `lib/products.ts`
4. Consider Airtable integration for easier content management
5. Add Google Analytics or Vercel Analytics
6. Monitor traffic and performance

## Support

- [Vercel Documentation](https://vercel.com/docs)
- [Next.js Deployment Docs](https://nextjs.org/docs/deployment)
- [Vercel Community](https://github.com/vercel/vercel/discussions)

---

**Your site is ready to deploy! The entire process takes about 5 minutes.** 🚀
