// The account menu can paint healthy status green. Off, nothing changes.

/** Where this browser keeps the switch. Not a hub setting. */
export const healthyGreenKey = 'bield.healthy.green';

/**
 * `data-healthy` on `<html>`, or null to leave the lamp.
 * The map in another dashboard never changes, in either theme.
 */
export function healthyAttribute(
	enabled: boolean,
	routeId: string | null | undefined
): 'green' | null {
	if (!enabled || routeId === '/embed/map') {
		return null;
	}
	return 'green';
}
