import { describe, expect, it } from 'vitest';
import { collectionPageRobots, jobPageRobots } from './seo';

describe('jobPageRobots', () => {
  it('leaves an open posting indexable, whatever other collections it carries', () => {
    expect(jobPageRobots({ collections: [] })).toBeUndefined();
    expect(jobPageRobots({ collections: ['yc', 'bigtech'] })).toBeUndefined();
  });

  it('keeps a closed posting out of search results', () => {
    expect(jobPageRobots({ closed_at: '2026-10-01T00:00:00Z', collections: [] })).toBe('noindex, follow');
  });

  it("keeps a talent network's posting out of search results", () => {
    expect(jobPageRobots({ collections: ['yc', 'talent-networks'] })).toBe('noindex, follow');
  });
});

describe('collectionPageRobots', () => {
  it('keeps the talent-networks landing out of search results, like its postings', () => {
    expect(collectionPageRobots('talent-networks')).toBe('noindex, follow');
  });

  it('leaves every other landing indexable', () => {
    expect(collectionPageRobots('yc')).toBeUndefined();
    expect(collectionPageRobots('remote-worldwide')).toBeUndefined();
  });
});
