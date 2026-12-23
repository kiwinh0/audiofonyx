import { isMessageKey, translate, type Language, type MessageKey } from '#lib/i18n.svelte.js';

// Texts the server sends with a code that covers several cases. Every other code
// has its own text, "apiError.<code>".
const knownValidation = new Map<string, MessageKey>([
	['el tipo de token no es válido', 'apiInput.theTokenTypeIsNotValid'],
	['la caducidad solo se admite en tokens multimedia', 'apiInput.onlyMediaTokensCanExpire'],
	['indica un nombre válido para el dispositivo', 'apiInput.enterAValidNameForTheDevice'],
	[
		'No encontramos esa carpeta en el servidor. Comprueba la ruta e inténtalo de nuevo.',
		'apiInput.thatFolderWasNotFoundOnThe'
	],
	[
		'La ruta corresponde a un archivo. Selecciona una carpeta del servidor.',
		'apiInput.thatPathIsAFileChooseA'
	],
	[
		'Audiofonyx no puede acceder a esa carpeta. Revisa los permisos del servicio o elige otra carpeta.',
		'apiInput.audiofonyxCannotAccessThatFolderCheckThe'
	],
	[
		'No se pudieron guardar las carpetas. Revisa la ruta y el tipo de contenido.',
		'apiInput.theFoldersCouldNotBeSavedCheck'
	],
	['track_ids is required', 'apiInput.selectAtLeastOneTrack'],
	['entryID must be a number', 'apiInput.thePlaylistEntryIdMustBeNumeric'],
	['entrada no válida', 'apiInput.checkTheValuesYouEntered'],
	['nombre de copia no válido', 'apiInput.enterAValidBackupName'],
	['q is required', 'apiInput.enterSomethingToSearchFor'],
	['feed_url is required', 'apiInput.enterThePodcastFeedUrl'],
	['la URL del feed debe ser http o https', 'apiInput.thePodcastFeedUrlMustUseHttp'],
	['limit no es un número válido', 'apiInput.theResultLimitMustBeAValid'],
	[
		'revisa los datos de la canción o la decisión de revisión',
		'apiInput.checkTheSongDetailsOrTheReview'
	],
	[
		'indica un usuario válido (2–64 caracteres, sin espacios ni dos puntos)',
		'apiInput.enterAValidUsername264CharactersNo'
	],
	[
		'indica un usuario válido (2–64 caracteres, sin espacios ni dos puntos) o un rol válido',
		'apiInput.enterAValidUsername264CharactersNo2'
	],
	['La letra no puede estar vacía.', 'apiInput.enterLyricsBeforeSaving']
]);

const knownCredentials = new Map<string, MessageKey>([
	['username and password are required', 'apiInput.enterBothAUsernameAndPassword'],
	['usuario o contraseña incorrectos', 'apiInput.incorrectUsernameOrPassword'],
	['contraseña incorrecta', 'apiInput.incorrectPassword'],
	['contraseña o código incorrectos', 'apiInput.incorrectPasswordOrAuthenticatorCode']
]);

const httpMessages: Readonly<Partial<Record<number, MessageKey>>> = {
	401: 'apiError.unauthenticated',
	403: 'apiError.forbidden',
	404: 'apiError.not_found',
	429: 'apiError.rate_limited',
	503: 'apiError.unavailable'
};

function keyFor(code: string, rawMessage: string): MessageKey | undefined {
	if (code === 'invalid_input' || code === 'invalid_directories')
		return knownValidation.get(rawMessage);
	if (code === 'invalid_credentials') return knownCredentials.get(rawMessage);
	const key = `apiError.${code}`;
	return isMessageKey(key) ? key : undefined;
}

export function localizeApiError(
	language: Language,
	status: number,
	code: string,
	rawMessage?: string
): string {
	const key = keyFor(code, rawMessage ?? '');
	if (key) return translate(language, key);
	// Unknown application errors may have actionable input or provider detail. Preserve them.
	if (rawMessage) return rawMessage;
	return translate(language, httpMessages[status] ?? 'apiError.failed', { status });
}
