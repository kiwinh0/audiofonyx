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
	invalid_state: [
		'This is not possible in the current state. Refresh and try again.',
		'No es posible en el estado actual. Actualiza y vuelve a intentarlo.'
	],
	method_not_allowed: [
		'The server does not support this action.',
		'El servidor no admite esta acción.'
	],
	invalid_content_type: [
		'The server could not read the request.',
		'El servidor no pudo leer la petición.'
	],
	invalid_id: ['The item ID is not valid.', 'El identificador no es válido.'],
	invalid_cursor: ['Refresh the list and try again.', 'Actualiza la lista y vuelve a intentarlo.'],
	origin_invalid: [
		'Open Audiofonyx from its usual address.',
		'Abre Audiofonyx desde su dirección habitual.'
	],
	setup_origin_invalid: [
		'Open the setup page from the same address.',
		'Abre la instalación desde la misma dirección.'
	],
	setup_code_invalid: [
		'Use the setup link or code from the installer.',
		'Usa el enlace o código de configuración del instalador.'
	],
	https_proxy_configuration: [
		'Check the server HTTPS and proxy configuration.',
		'Comprueba la configuración HTTPS y del proxy del servidor.'
	],
	updates_install_failed: [
		'The update could not be installed. The server has not been changed.',
		'No se pudo instalar la actualización. El servidor sigue como estaba.'
	],
	already_initialized: ['Audiofonyx is already set up.', 'Audiofonyx ya está configurado.'],
	totp_already_enabled: [
		'Two-factor authentication is already on.',
		'La autenticación en dos pasos ya está activada.'
	],
	totp_not_initialized: [
		'Generate a two-factor secret first.',
		'Genera primero un secreto para los dos pasos.'
	],
	invalid_code: ['Incorrect authenticator code.', 'Código de autenticación incorrecto.'],
	cannot_delete_self: [
		'You cannot delete your own account.',
		'No puedes borrar tu propio usuario.'
	],
	cannot_edit_self: [
		'You cannot edit your own account here.',
		'No puedes editar tu propio usuario desde este panel.'
	],
	last_admin: [
		'The last administrator cannot be deleted or change role.',
		'El último administrador no se puede borrar ni cambiar de rol.'
	],
	already_exists: ['That username is already in use.', 'Ese nombre de usuario ya existe.'],
	avatar_format: ['Choose a PNG or JPEG image.', 'Elige una imagen PNG o JPEG.'],
	avatar_too_large: [
		'The image cannot be larger than 2 MB.',
		'La imagen no puede superar los 2 MB.'
	],
	avatar_dimensions: [
		'The image cannot be larger than 2048 × 2048 pixels.',
		'La imagen no puede superar los 2048 × 2048 píxeles.'
	],
	invalid_avatar: [
		'The file is not a valid PNG or JPEG image.',
		'El archivo no es una imagen PNG o JPEG válida.'
	],
	catalog_timeout: [
		'The catalogue took too long to respond.',
		'El catálogo tardó demasiado en responder.'
	],
	playlist_changed: [
		'The playlist changed. Reload it before reordering.',
		'La lista ha cambiado. Recárgala antes de ordenar.'
	],
	request_already_reviewed: [
		'This request has already been reviewed.',
		'Esta petición ya se ha revisado.'
	],
	downloads_active: [
		'Some episodes are queued or downloading. Wait for them to finish before deleting the subscription.',
		'Hay episodios en cola o descargándose. Espera a que terminen para eliminar la suscripción.'
	],
	blocked_host: [
		'The feed or episode points to a local or private address that is not allowed.',
		'El canal o episodio apunta a una dirección local o privada no permitida.'
	],
	scan_in_progress: [
		'A library scan is already running.',
		'Ya hay un escaneo de la biblioteca en marcha.'
	],
	confirmation_required: [
		'Confirm the restore explicitly.',
		'Confirma explícitamente la restauración.'
	],
	invalid_schedule: [
		'The backup interval must be between 0 (off) and 720 hours.',
		'El intervalo de copias debe estar entre 0 (desactivado) y 720 horas.'
	],
	invalid_backup: [
		'The backup is not a valid SQLite database.',
		'La copia no es una base de datos SQLite válida.'
	],
	unknown_tool: ['Unknown tool.', 'Herramienta desconocida.'],
	unsupported_platform: [
		'There are no binaries for this platform.',
		'No hay binarios para esta plataforma.'
	],
	no_asset: [
		'The release has no file for this platform.',
		'La versión publicada no tiene un archivo para esta plataforma.'
	],
	not_installed: ['That version is not installed.', 'Esa versión no está instalada.'],
	invalid_version: ['The version is not valid.', 'La versión no es válida.'],
	pinned: [
		'The tool is pinned. Unpin it before changing version.',
		'La herramienta está fijada. Quita la fijación antes de cambiar de versión.'
	],
	no_previous: [
		'There is no previous version to go back to.',
		'No hay una versión anterior a la que volver.'
	],
	invalid_stream_profile: [
		'The streaming format or bitrate is not supported.',
		'El formato o la calidad de reproducción no son compatibles.'
	],
	invalid_stream_position: [
		'The playback position is not valid.',
		'La posición de reproducción no es válida.'
	],
	stream_position_out_of_bounds: [
		'The position is beyond the end of the track.',
		'La posición supera el final de la pista.'
	],
	seekable_track_limit: [
		'This track is too large to convert. Play the original instead.',
		'La pista es demasiado grande para convertirla. Reproduce el original.'
	],
	transcoding_busy: [
		'The server is already converting too many tracks. Try again shortly.',
		'El servidor ya está convirtiendo demasiadas pistas. Prueba en un momento.'
	],
	transcoding_unavailable: [
		'MP3 conversion is not available on this server.',
		'La conversión a MP3 no está disponible en este servidor.'
	],
	transcoding_failed: [
		'The audio file could not be converted.',
		'No se pudo convertir el archivo de audio.'
	],
	invalid_playback: ['The playback state is not valid.', 'El estado de reproducción no es válido.'],
	playback_conflict: [
		'The playback state changed on another device.',
		'El estado de reproducción cambió en otro dispositivo.'
	],
	playback_account_mismatch: [
		'This playback belongs to another account.',
		'Esta reproducción pertenece a otra cuenta.'
	],
	playback_instance_mismatch: [
		'This playback belongs to another server.',
		'Esta reproducción pertenece a otro servidor.'
	],
	playback_publish_scope_mismatch: [
		'This queue belongs to another account or server.',
		'Esta cola pertenece a otra cuenta o a otro servidor.'
	],
	invalid_listen_event: [
		'The listening event is not valid.',
		'El registro de escucha no es válido.'
	],
	listen_account_mismatch: [
		'This listening event belongs to another account.',
		'Este registro de escucha pertenece a otra cuenta.'
	],
	listen_instance_mismatch: [
		'This listening event belongs to another server.',
		'Este registro de escucha pertenece a otro servidor.'
	],
	listen_threshold_not_met: [
		'The track was not played for long enough to count.',
		'La pista no ha sonado lo suficiente para contar.'
	],
	listen_event_conflict: [
		'This listening event was already recorded.',
		'Este registro de escucha ya existe.'
	],
	updates_disabled: ['Updates are not configured.', 'Las actualizaciones no están configuradas.'],
	updates_notice_only: [
		'This installation only checks for new versions.',
		'Esta instalación solo comprueba si hay versiones nuevas.'
	],
	updates_busy: ['An update is already in progress.', 'Ya hay una actualización en marcha.'],
	updates_verification_failed: [
		'The official update could not be verified.',
		'No se pudo verificar la actualización oficial.'
	],
	updates_apply_unavailable: [
		'This installation cannot apply updates right now.',
		'Esta instalación no puede aplicar actualizaciones ahora mismo.'
	],
	updates_apply_queued: [
		'An update is already waiting to be applied.',
		'Ya hay una actualización en espera.'
	],
	updates_launcher_outdated: [
		'Run the installer once on the server before this version.',
		'Ejecuta una vez el instalador en el servidor antes de esta versión.'
	],
	updates_migration_unavailable: [
		'The migration is not enabled, or the recovery confirmation is missing.',
		'La migración no está habilitada o falta confirmar la recuperación.'
	],
	updates_invalid_version: [
		'The update version is not valid.',
		'La versión de actualización no es válida.'
	],
	updates_invalid_staging: [
		'The prepared package could not be verified.',
		'No se pudo verificar el paquete preparado.'
	],
	updates_schema_migration_required: [
		'This version needs a database migration.',
		'Esta versión requiere una migración de la base de datos.'
	],
	updates_schema_migration_not_required: [
		'This version does not need a database migration.',
		'Esta versión no requiere una migración de la base de datos.'
	],
	updates_schema_history_incompatible: [
		'The migration history of this version is not compatible.',
		'El historial de migraciones de esta versión no es compatible.'
	],
	updates_compatibility_unavailable: [
		'Compatibility with the database could not be checked.',
		'No se pudo comprobar la compatibilidad con la base de datos.'
	],
	internal_error: [
		'Something went wrong on the server. Try again later.',
		'Ha ocurrido un error en el servidor. Prueba más tarde.'
	]
});

// These shared codes don't identify a field. Refine only known exact first-party literals.
const knownValidation = new Map<string, Pair>([
	[
		'el tipo de token no es válido',
		['The token type is not valid.', 'El tipo de token no es válido.']
	],
	[
		'la caducidad solo se admite en tokens multimedia',
		['Only media tokens can expire.', 'Solo los tokens multimedia admiten caducidad.']
	],
	[
		'indica un nombre válido para el dispositivo',
		['Enter a valid name for the device.', 'Indica un nombre válido para el dispositivo.']
	],
	[
		'No encontramos esa carpeta en el servidor. Comprueba la ruta e inténtalo de nuevo.',
		[
			'That folder was not found on the server. Check the path and try again.',
			'No encontramos esa carpeta en el servidor. Comprueba la ruta e inténtalo de nuevo.'
		]
	],
	[
		'La ruta corresponde a un archivo. Selecciona una carpeta del servidor.',
		[
			'That path is a file. Choose a folder on the server.',
			'La ruta corresponde a un archivo. Selecciona una carpeta del servidor.'
		]
	],
	[
		'Audiofonyx no puede acceder a esa carpeta. Revisa los permisos del servicio o elige otra carpeta.',
		[
			'Audiofonyx cannot access that folder. Check the service permissions or choose another folder.',
			'Audiofonyx no puede acceder a esa carpeta. Revisa los permisos del servicio o elige otra carpeta.'
		]
	],
	[
		'No se pudieron guardar las carpetas. Revisa la ruta y el tipo de contenido.',
		[
			'The folders could not be saved. Check the path and the content type.',
			'No se pudieron guardar las carpetas. Revisa la ruta y el tipo de contenido.'
		]
	],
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
		code === 'invalid_input' || code === 'invalid_directories'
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
