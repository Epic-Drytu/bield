import { readFileSync } from 'node:fs';
import { expect, test } from 'bun:test';
import { healthyAttribute, healthyGreenKey } from './healthy.js';

test('the switch is stored under the same kind of key as the other preferences', () => {
	expect(healthyGreenKey).toBe('bield.healthy.green');
});

test('the green option points at the text green and skips the light theme', () => {
	const css = readFileSync(new URL('../routes/layout.css', import.meta.url), 'utf8');
	expect(css).toContain("html[data-healthy='green']:not([data-theme='light'])");
	expect(css).toContain('--color-healthy: var(--color-green-fg)');
	expect(css).toContain('--color-healthy: var(--color-lamp)');
	// Charts and map lines keep these. The green option must not rewrite them.
	expect(css).toContain('--color-track: #4a4e54;');
	expect(css).toContain('--color-lamp: #dde7f3;');
});

test.each([
	[false, null, null],
	[false, undefined, null],
	[false, '/', null],
	[false, '/embed/map', null],
	[true, null, 'green'],
	[true, '/', 'green'],
	[true, '/devices/[id]', 'green'],
	[true, '/design', 'green'],
	[true, '/embed/map', null]
] as const)('data-healthy when enabled=%s on %s is %s', (enabled, routeId, want) => {
	expect(healthyAttribute(enabled, routeId)).toBe(want);
});
