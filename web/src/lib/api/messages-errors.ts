import type { Language } from '#lib/i18n.svelte.js';

type Pair = readonly [english: string, spanish: string];

// Stable wire codes only; don't infer meaning by matching arbitrary provider or library text.
export const apiErrorMessages: Readonly<Partial<Record<string, Pair>>> = Object.freeze({
	unauthenticated: ['Sign in to continue.', 'Inicia sesión para continuar.'],
	session_required: [
		'Sign in through this browser to continue.',
		'Inicia sesión desde este navegador para continuar.'
	],
	browser_session_required: [
		'Sign in through this browser to manage devices.',
		'Inicia sesión desde este navegador para gestionar tus dispositivos.'
	],
	totp_required: ['Enter your authenticator code.', 'Introduce el código de autenticación.'],
	device_limit: [
		'Revoke an existing device credential before creating another.',
		'Revoca una credencial de dispositivo antes de crear otra.'
	],
	subsonic_unavailable: [
		'OpenSubsonic credentials are unavailable on this server.',
		'Las credenciales de OpenSubsonic no están disponibles en este servidor.'
	],
	forbidden: [
		'Your account cannot perform this action.',
		'Tu cuenta no tiene permiso para esta acción.'
	],
	wrong_password: ['The current password is incorrect.', 'La contraseña actual no es correcta.'],
	rate_limited: ['Too many attempts. Try again later.', 'Demasiados intentos. Prueba más tarde.'],
	file_delete_failed: [
		'Some files could not be deleted, so they stay in the library. Check the folder permissions.',
		'Algunos archivos no se pudieron borrar y siguen en la biblioteca. Revisa los permisos de la carpeta.'
	],
	not_found: ['The requested item was not found.', 'No se encontró el elemento solicitado.'],
	avatar_not_found: ['Your profile photo was not found.', 'No se encontró tu foto de perfil.'],
	version_not_found: [
		'The requested version was not found.',
		'No se encontró la versión solicitada.'
	],
	invalid_json: ['The server could not read the request.', 'El servidor no pudo leer la petición.'],
	database_unavailable: [
		'The library database is unavailable right now.',
		'La base de datos de la biblioteca no está disponible en este momento.'
	],
	library_unavailable: [
		'The library is unavailable right now.',
		'La biblioteca no está disponible en este momento.'
	],
	catalog_unavailable: [
		'The external catalog is unavailable right now.',
		'El catálogo externo no está disponible en este momento.'
	],
	search_unavailable: [
		'Podcast search is unavailable right now.',
		'La búsqueda de pódcasts no está disponible en este momento.'
	],
	provider_search_timeout: [
		'The external search took too long to respond.',
		'La búsqueda externa tardó demasiado en responder.'
	],
	provider_search_failed: [
		'The external search could not be completed.',
		'No se pudo completar la búsqueda externa.'
	],
	auth_unavailable: [
		'Sign-in could not be verified right now.',
		'No se pudo comprobar el inicio de sesión en este momento.'
	],
	streaming_unavailable: [
		'Streaming is unavailable right now.',
		'La reproducción en línea no está disponible en este momento.'
	],
	playback_unavailable: [
		'Playback is unavailable right now.',
		'La reproducción no está disponible en este momento.'
	],
	lyrics_unavailable: [
		'Lyrics are unavailable right now.',
		'Las letras no están disponibles en este momento.'
	],
	cannot_revoke_current: [
		'Choose “Sign out” to end this browser’s session.',
		'Pulsa «Cerrar sesión» para salir de este navegador.'
	],
	already_subscribed: [
		'You already subscribe to this podcast feed.',
		'Ya tienes una suscripción a este canal de pódcast.'
	],
	import_pending: [
		'The download is already being saved to the library.',
		'La descarga ya se está guardando en la biblioteca.'
	],
	internal_error: [
		'Something went wrong on the server. Try again later.',
		'Ha ocurrido un error en el servidor. Prueba más tarde.'
	]
});

// These shared codes don't identify a field. Refine only known exact first-party literals.
const knownValidation = new Map<string, Pair>([
	['track_ids is required', ['Select at least one track.', 'Selecciona al menos una pista.']],
	[
		'entryID must be a number',
		[
			'The playlist entry ID must be numeric.',
			'El identificador de la pista en la lista debe ser numérico.'
		]
	],
	[
		'entrada no válida',
		['Check the values you entered.', 'Revisa los valores que has introducido.']
	],
	[
		'nombre de copia no válido',
		['Enter a valid backup name.', 'Indica un nombre de copia válido.']
	],
	['q is required', ['Enter something to search for.', 'Introduce un término de búsqueda.']],
	[
		'feed_url is required',
		['Enter the podcast feed URL.', 'Introduce la URL del canal de pódcast.']
	],
	[
		'la URL del feed debe ser http o https',
		[
			'The podcast feed URL must use HTTP or HTTPS.',
			'La URL del canal de pódcast debe usar HTTP o HTTPS.'
		]
	],
	[
		'limit no es un número válido',
		[
			'The result limit must be a valid number.',
			'El límite de resultados debe ser un número válido.'
		]
	],
	[
		'revisa los datos de la canción o la decisión de revisión',
		[
			'Check the song details or the review decision.',
			'Revisa los datos de la canción o la decisión de revisión.'
		]
	],
	[
		'indica un usuario válido (2–64 caracteres, sin espacios ni dos puntos)',
		[
			'Enter a valid username (2–64 characters, no spaces or colons).',
			'Indica un usuario válido (2–64 caracteres, sin espacios ni dos puntos).'
		]
	],
	[
		'indica un usuario válido (2–64 caracteres, sin espacios ni dos puntos) o un rol válido',
		[
			'Enter a valid username (2–64 characters, no spaces or colons) or select a valid role.',
			'Indica un usuario válido (2–64 caracteres, sin espacios ni dos puntos) o un rol válido.'
		]
	],
	[
		'La letra no puede estar vacía.',
		['Enter lyrics before saving.', 'La letra no puede estar vacía.']
	]
]);

const knownCredentials = new Map<string, Pair>([
	[
		'username and password are required',
		['Enter both a username and password.', 'Introduce un nombre de usuario y una contraseña.']
	],
	[
		'usuario o contraseña incorrectos',
		['Incorrect username or password.', 'Usuario o contraseña incorrectos.']
	],
	['contraseña incorrecta', ['Incorrect password.', 'Contraseña incorrecta.']],
	[
		'contraseña o código incorrectos',
		[
			'Incorrect password or authenticator code.',
			'Contraseña o código de autenticación incorrectos.'
		]
	]
]);

const httpMessages: Readonly<Partial<Record<number, Pair>>> = {
	401: apiErrorMessages.unauthenticated,
	403: apiErrorMessages.forbidden,
	404: apiErrorMessages.not_found,
	429: apiErrorMessages.rate_limited,
	503: ['The server is temporarily unavailable.', 'El servidor no está disponible temporalmente.']
};

export function localizeApiError(
	language: Language,
	status: number,
	code: string,
	rawMessage?: string
): string {
	const pair =
		code === 'invalid_input'
			? knownValidation.get(rawMessage ?? '')
			: code === 'invalid_credentials'
				? knownCredentials.get(rawMessage ?? '')
				: Object.hasOwn(apiErrorMessages, code)
					? apiErrorMessages[code]
					: undefined;
	const localeIndex = language === 'es' ? 1 : 0;
	if (pair) return pair[localeIndex];
	// Unknown application errors may have actionable input or provider detail. Preserve them.
	if (rawMessage) return rawMessage;
	if (httpMessages[status]) return httpMessages[status][localeIndex];
	return language === 'es'
		? `La petición falló (HTTP ${status}).`
		: `The request failed (HTTP ${status}).`;
}
