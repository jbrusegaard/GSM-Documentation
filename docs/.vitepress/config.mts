import { defineConfig } from 'vitepress'

// Links are root-relative; VitePress prepends `base` automatically.
// Maintenance: enabling `cleanUrls` would 404 docs/index.md's hardcoded
// `withBase('/…html')` CTA hrefs — drop their `.html` suffixes if you do.
export default defineConfig({
  lang: 'en-US',
  title: 'GraphStructManager',
  description:
    'Type-safe, chainable query builder for Gremlin graph databases in Go',
  base: '/graph-struct-manager-docs/',
  themeConfig: {
    nav: [
      { text: 'Home', link: '/' },
      { text: 'Getting Started', link: '/getting-started' },
      {
        text: 'Concepts',
        items: [
          { text: 'Models & Tags', link: '/concepts/models' },
          { text: 'Interfaces & Extensibility', link: '/concepts/interfaces' },
          { text: 'Queries', link: '/concepts/queries' },
          { text: 'Writes', link: '/concepts/writes' },
          { text: 'Edges', link: '/concepts/edges' },
          { text: 'Relations & Preload', link: '/concepts/relations' },
          {
            text: 'Transactions & Hooks',
            link: '/concepts/transactions-hooks',
          },
          {
            text: 'Raw Gremlin & Debugging',
            link: '/concepts/raw-and-debugging',
          },
        ],
      },
      { text: 'Gremlin to GSM', link: '/gremlin-to-gsm' },
      {
        text: 'Guides',
        items: [
          { text: 'Serialization', link: '/guides/serialization' },
          { text: 'Custom Labels', link: '/guides/labels' },
          {
            text: 'Unmapped Properties',
            link: '/guides/unmapped-properties',
          },
          {
            text: 'Last-Modified Tracking',
            link: '/guides/last-modified',
          },
          { text: 'IDs', link: '/guides/ids' },
          { text: 'Logger', link: '/guides/logger' },
          { text: 'Error Handling', link: '/guides/errors' },
        ],
      },
      {
        text: 'Reference',
        items: [
          { text: 'Comparator Operators', link: '/reference/operators' },
          { text: 'Config', link: '/reference/config' },
          { text: 'Environment Variables', link: '/reference/environment' },
          { text: 'Errors', link: '/reference/errors' },
        ],
      },
    ],
    sidebar: [
      { text: 'Home', link: '/' },
      { text: 'Getting Started', link: '/getting-started' },
      {
        text: 'Concepts',
        collapsed: false,
        items: [
          { text: 'Models & Tags', link: '/concepts/models' },
          { text: 'Interfaces & Extensibility', link: '/concepts/interfaces' },
          { text: 'Queries', link: '/concepts/queries' },
          { text: 'Writes', link: '/concepts/writes' },
          { text: 'Edges', link: '/concepts/edges' },
          { text: 'Relations & Preload', link: '/concepts/relations' },
          {
            text: 'Transactions & Hooks',
            link: '/concepts/transactions-hooks',
          },
          {
            text: 'Raw Gremlin & Debugging',
            link: '/concepts/raw-and-debugging',
          },
        ],
      },
      { text: 'Gremlin to GSM', link: '/gremlin-to-gsm' },
      {
        text: 'Guides',
        collapsed: false,
        items: [
          { text: 'Serialization', link: '/guides/serialization' },
          { text: 'Custom Labels', link: '/guides/labels' },
          {
            text: 'Unmapped Properties',
            link: '/guides/unmapped-properties',
          },
          {
            text: 'Last-Modified Tracking',
            link: '/guides/last-modified',
          },
          { text: 'IDs', link: '/guides/ids' },
          { text: 'Logger', link: '/guides/logger' },
          { text: 'Error Handling', link: '/guides/errors' },
        ],
      },
      {
        text: 'Reference',
        collapsed: false,
        items: [
          { text: 'Comparator Operators', link: '/reference/operators' },
          { text: 'Config', link: '/reference/config' },
          { text: 'Environment Variables', link: '/reference/environment' },
          { text: 'Errors', link: '/reference/errors' },
        ],
      },
    ],
    socialLinks: [
      {
        icon: 'github',
        link: 'https://github.com/jbrusegaard/graph-struct-manager',
      },
    ],
    search: { provider: 'local' },
    editLink: false,
  },
})
