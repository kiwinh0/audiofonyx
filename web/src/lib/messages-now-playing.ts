export const messagesNowPlaying = {
	'deviceResume.open': ['Continue from another device', 'Continuar desde otro dispositivo'],
	'deviceResume.explain': [
		'Copy a saved queue and position here. The other device will keep playing.',
		'Copia aquí una cola y su posición. La reproducción del otro dispositivo no cambia.'
	],
	'deviceResume.review': ['Review saved queue', 'Revisar cola guardada'],
	'deviceResume.confirmTitle': [
		'Copy saved queue to this device?',
		'¿Copiar la cola guardada a este dispositivo?'
	],
	'deviceResume.confirmMessage': [
		'This replaces the queue here and leaves “{title}” paused at the saved position.',
		'Esto sustituye la cola de este dispositivo y deja «{title}» en pausa en la posición guardada.'
	],
	'deviceResume.copy': ['Copy and leave paused', 'Copiar y dejar en pausa'],
	'deviceResume.cancel': ['Cancel', 'Cancelar'],
	'deviceResume.pause': [
		'Pause playback here before copying a queue.',
		'Pausa la reproducción aquí antes de copiar una cola.'
	],
	'deviceResume.conflict': [
		'The saved queue or the player here changed. Review it again before copying.',
		'La cola guardada o el reproductor de aquí cambiaron. Revísala de nuevo antes de copiar.'
	],
	'deviceResume.failure': [
		'The saved queue could not be loaded. Nothing was changed in this player.',
		'No se pudo cargar la cola guardada. No cambió nada en este reproductor.'
	],
	'library.compilationLabel': ['Compilation', 'Recopilatorio'],
	'player.expand': ['Expand now playing', 'Ampliar Ahora suena'],
	'player.collapse': ['Collapse now playing', 'Plegar Ahora suena'],
	'player.queueAlbum': ['Add “{title}” to the queue', 'Añadir «{title}» a la cola'],
	'player.views': ['Now playing views', 'Vistas de Ahora suena'],
	'player.artwork': ['Artwork', 'Portada'],
	'player.buffering': ['Buffering', 'Cargando audio'],
	'player.speed': ['Playback speed', 'Velocidad de reproducción'],
	'player.back15': ['Go back 15 seconds', 'Retroceder 15 segundos'],
	'player.forward30': ['Go forward 30 seconds', 'Avanzar 30 segundos'],
	'player.position': ['{current} of {duration}', '{current} de {duration}'],
	'player.audioInfo': ['Source audio information', 'Información del audio original'],
	'player.channelCount': ['{count} ch', '{count} canales'],
	'player.addFavorite': ['Add to favorites', 'Añadir a favoritos'],
	'player.removeFavorite': ['Remove from favorites', 'Quitar de favoritos'],
	'player.favoriteError': [
		'Favorites could not be updated.',
		'No se pudieron actualizar los favoritos.'
	]
} as const;
