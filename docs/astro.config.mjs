import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
// A custom domain replaces `site` and drops `base`; nothing else changes.
const SITE_BASE = '/ritari';

export default defineConfig({
  site: 'https://cndreisbach.github.io',
  base: SITE_BASE,
  integrations: [
    starlight({
      title: 'Ritari',
      description:
        'Long-term memory for AI agents, kept as plain OKF markdown files that you own.',
      logo: {
        light: './src/assets/mark-light.svg',
        dark: './src/assets/mark-dark.svg',
        alt: 'Ritari',
      },
      favicon: '/favicon.svg',
      social: [
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/cndreisbach/ritari',
        },
      ],
      customCss: ['./src/styles/custom.css'],
      components: {
        Hero: './src/components/Hero.astro',
      },
      editLink: {
        baseUrl: 'https://github.com/cndreisbach/ritari/edit/main/docs/',
      },
      sidebar: [
        {
          label: 'Start here',
          items: [
            { label: 'Why Ritari', slug: 'start/why-ritari' },
            { label: 'Install', slug: 'start/install' },
            { label: 'Quick start', slug: 'start/quick-start' },
          ],
        },
        {
          label: 'Guides',
          items: [
            { label: 'Everyday use', slug: 'guides/everyday-use' },
            { label: 'With your agent', slug: 'guides/with-your-agent' },
            { label: 'Maintaining a knowledge base', slug: 'guides/maintaining' },
          ],
        },
        {
          label: 'Reference',
          items: [
            { label: 'Concepts and file format', slug: 'reference/concepts' },
            { label: 'Command reference', slug: 'reference/cli' },
            {
              label: 'Specification',
              link: 'https://github.com/cndreisbach/ritari/blob/main/SPECIFICATION.md',
            },
          ],
        },
      ],
    }),
  ],
});
