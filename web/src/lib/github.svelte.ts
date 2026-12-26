// GitHub link for the HireMeToday fork. No star count is fetched: the
// upstream project's stars are not HireMeToday proof, so the badge renders
// the icon link without a number.

const REPO = 'dunsin2018/HireMe';
export const GITHUB_URL = `https://github.com/${REPO}`;

class GithubStarsStore {
  count = $state<number | null>(null);

  /** Kept for callers that mount the badge; deliberately fetches nothing. */
  async load() {}
}

export const githubStars = new GithubStarsStore();

/** Compact star count: 10870 → "10.9k", 987 → "987". */
export function formatStars(n: number): string {
  if (n < 1000) return String(n);
  return `${(n / 1000).toFixed(1).replace(/\.0$/, '')}k`;
}
