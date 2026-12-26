import { render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import McpSetup from './McpSetup.svelte';

const url = vi.hoisted(() => new URL('https://hiremetoday.ca/mcp'));
vi.mock('$app/state', () => ({ page: { url } }));

describe('McpSetup', () => {
  it('opens Grok Build from the existing Cursor link and offers the new directory listing', () => {
    url.search = '?host=cursor';
    render(McpSetup);

    expect(screen.getByRole('button', { name: 'Grok Build' }).getAttribute('aria-pressed')).toBe('true');
    expect(screen.getByRole('link', { name: /Add to Grok Build/ }).getAttribute('href')).toBe(
      'https://grok-build.directory/plugins/HireMe-mcp',
    );
    expect(screen.getByText('~/.cursor/mcp.json')).toBeTruthy();
  });

  it('opens Antigravity CLI from the existing Gemini CLI link with the new install command', () => {
    url.search = '?host=gemini-cli';
    render(McpSetup);

    expect(screen.getByRole('button', { name: 'Antigravity CLI' }).getAttribute('aria-pressed')).toBe('true');
    expect(screen.getByText('agy mcp add --type http HireMeToday https://hiremetoday.ca/api/v1/mcp')).toBeTruthy();
  });
});
