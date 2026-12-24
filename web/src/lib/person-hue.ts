/** The colour of a person without a picture. The same name gives the same one in every page. */
export function personHue(name: string): number {
	let hash = 0;
	for (const char of name) hash = (hash * 31 + (char.codePointAt(0) ?? 0)) % 360;
	return hash;
}
