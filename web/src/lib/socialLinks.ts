import { GITHUB_URL } from './github.svelte';

// HireMeToday is a fork of HireMeToday (see README). The only external profile linked
// is the upstream repository, as fork credit. Upstream's LinkedIn, Telegram
// and Discord are not HireMeToday's and must not be linked as if they were.
export const SOCIAL_LINKS: { provider: string; label: string; href: string }[] = [
  { provider: 'github', label: 'GitHub (upstream HireMeToday)', href: GITHUB_URL },
];
