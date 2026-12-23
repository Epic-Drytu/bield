import { expect, test } from 'bun:test';
import { statusMeta, toneClass } from './status.js';

test('healthy dots and badges follow the healthy color, and the other tones do not', () => {
	expect(statusMeta.online.dot).toBe('bg-healthy');
	expect(statusMeta.online.ring).toBe('border-healthy');
	expect(statusMeta.online.text).toBe('text-fg-muted');
	expect(toneClass.green).toBe('border-healthy/15 bg-healthy/5 text-healthy');

	expect(statusMeta.attention.dot).toBe('bg-amber');
	expect(statusMeta.offline.dot).toBe('bg-red-fg');
	expect(statusMeta.unknown.dot).toBe('bg-fg-faint');
	expect(toneClass.amber).not.toContain('healthy');
	expect(toneClass.red).not.toContain('healthy');
	expect(toneClass.green).not.toContain('lamp');
});
