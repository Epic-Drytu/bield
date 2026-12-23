// One shared switch, so the menu and the document stay in step.

import { Persisted } from '#lib/files/persisted.svelte.js';
import { healthyGreenKey } from '#lib/healthy.js';

/** Off until the account menu turns it on. This browser only. */
export const healthyGreen = new Persisted(healthyGreenKey, false);
