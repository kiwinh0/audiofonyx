/** Extract one restrained palette tint without exposing source artwork or keeping its pixels. */
export function coverPalette(pixels: Uint8ClampedArray): string | null {
	let red = 0;
	let green = 0;
	let blue = 0;
	let weight = 0;
	for (let index = 0; index + 3 < pixels.length; index += 4) {
		const [r, g, b, alpha] = pixels.subarray(index, index + 4);
		const high = Math.max(r, g, b);
		const low = Math.min(r, g, b);
		if (alpha < 200 || high < 20 || low > 232) continue;
		const contribution = 0.1 + (high - low) / 255;
		red += r * contribution;
		green += g * contribution;
		blue += b * contribution;
		weight += contribution;
	}
	if (!weight) return null;
	return `rgb(${Math.round(red / weight)} ${Math.round(green / weight)} ${Math.round(blue / weight)})`;
}

export function sampleCoverPalette(image: HTMLImageElement): string | null {
	try {
		const canvas = document.createElement('canvas');
		canvas.width = 16;
		canvas.height = 16;
		const context = canvas.getContext('2d', { willReadFrequently: true });
		if (!context) return null;
		context.drawImage(image, 0, 0, 16, 16);
		return coverPalette(context.getImageData(0, 0, 16, 16).data);
	} catch {
		// If artwork is unavailable or unreadable, use the theme's neutral fallback.
		return null;
	}
}
