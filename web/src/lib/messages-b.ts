export const messagesB = {
	'updates.apply': ['Request managed update', 'Solicitar actualización gestionada'],
	'updates.migration': ['Request schema-capable update', 'Solicitar actualización con migración'],
	'updates.migrationWarning': [
		'The local manager may stop the server and migrate the database for {version}. This option does not tell you whether the version requires a migration. Check the release notes.',
		'El gestor local puede detener el servidor y migrar la base de datos para {version}. Esta opción no indica si la versión requiere una migración. Consulta las notas de la versión.'
	],
	'updates.migrationAck': [
		'I have verified a separate backup, reviewed the recovery steps, and planned downtime.',
		'He verificado una copia independiente, revisado los pasos de recuperación y previsto una interrupción.'
	],
	'updates.migrationPassword': ['Current password', 'Contraseña actual'],
	'updates.migrationTotp': [
		'Authenticator code, if enabled',
		'Código del autenticador, si está activado'
	],
	'updates.migrationAuth': [
		'Check your password and authenticator code and try again.',
		'Comprueba la contraseña y el código del autenticador y vuelve a intentarlo.'
	],
	'updates.migrationCancel': ['Cancel', 'Cancelar'],
	'updates.requiresMaintenance': [
		'This release changes the database schema. This installation cannot apply that change from the web. Back up your data and follow the documented Linux maintenance procedure. This request did not queue an update.',
		'Esta versión cambia el esquema de la base de datos. Esta instalación no puede aplicar ese cambio desde la web. Haz una copia de seguridad y sigue el procedimiento de mantenimiento para Linux. Esta solicitud no ha puesto ninguna actualización en cola.'
	],
	'updates.incompatibleHistory': [
		'The database migration histories do not match. Do not retry from the web. Review the documented maintenance and recovery steps. This request did not queue an update.',
		'Los historiales de migración de la base de datos no coinciden. No reintentes desde la web. Revisa los pasos de mantenimiento y recuperación de la documentación. Esta solicitud no ha puesto ninguna actualización en cola.'
	],
	'updates.compatibilityUnavailable': [
		'Update compatibility could not be established. Check the local manager and release documentation. This request did not queue an update.',
		'No se pudo confirmar la compatibilidad de la actualización. Revisa el gestor local y la documentación de la versión. Esta solicitud no ha puesto ninguna actualización en cola.'
	],
	'updates.maintenanceGuide': [
		'Linux maintenance and recovery guide',
		'Guía de mantenimiento y recuperación para Linux'
	],
	'updates.applyProblem': [
		'Could not request the update. Check the pending status before trying again.',
		'No se pudo solicitar la actualización. Comprueba el estado antes de reintentar.'
	],
	'updates.applyConfirm': [
		'Request that the local manager update to {version}? It may stop the server. A queued request does not mean installation succeeded.',
		'¿Solicitar que el gestor local actualice a {version}? Puede detener el servidor. Una solicitud en cola no significa que se haya instalado.'
	],
	'updates.queued': [
		'{version} is queued for the local update manager. Installation has not been confirmed.',
		'{version} está en cola para el gestor local. La instalación no está confirmada.'
	],
	'updates.downloading': [
		'Downloading and verifying the package…',
		'Descargando y verificando el paquete…'
	],
	'updates.requesting': [
		'Sending the request to the local update manager…',
		'Enviando la solicitud al gestor local…'
	],
	'updates.confirming': [
		'Waiting for the server to respond with {version}. It may disconnect during the restart.',
		'Esperando a que el servidor responda con {version}. Puede desconectarse durante el reinicio.'
	],
	'updates.installed': [
		'The server is now running {version}.',
		'El servidor ya está ejecutando {version}.'
	],
	'updates.uncertain': [
		'Could not confirm that the server is running {version}. Check again or review the local manager’s status. Do not start another update yet.',
		'No se pudo confirmar que el servidor ejecute {version}. Vuelve a comprobarlo o revisa el estado del gestor local. No inicies otra actualización todavía.'
	],
	'updates.lastObserved': [
		'The last response was from {version}.',
		'La última respuesta fue de {version}.'
	],
	'updates.migrationNotRequired': [
		'This release does not need a database migration. The migration request did not queue an update.',
		'Esta versión no necesita migrar la base de datos. La solicitud de migración no ha puesto ninguna actualización en cola.'
	],
	'updates.verifyAgain': [
		'Check installed version again',
		'Volver a comprobar la versión instalada'
	],
	'updates.reload': ['Reload Audiofonyx', 'Recargar Audiofonyx'],
	'updates.unknownRequest': [
		'The request was not confirmed. You can check the running version without submitting it again.',
		'No se confirmó la solicitud. Puedes comprobar la versión en marcha sin volver a enviarla.'
	],
	'updates.heading': ['Release updates', 'Actualizaciones'],
	'updates.description': [
		'Check signed Audiofonyx releases. This page never installs an update automatically.',
		'Comprueba versiones firmadas de Audiofonyx. Esta página nunca instala una actualización automáticamente.'
	],
	'updates.check': ['Check for updates', 'Buscar actualizaciones'],
	'updates.checking': ['Checking…', 'Comprobando…'],
	'updates.stage': ['Prepare verified download', 'Preparar descarga verificada'],
	'updates.viewRelease': ['View {version}', 'Ver {version}'],
	'updates.external': [
		'This installation is notice-only. With Docker, update the image through your container tools.',
		'Esta instalación solo muestra avisos. Si usas Docker, actualiza la imagen desde tus herramientas de contenedores.'
	],
	'updates.none': ['No newer version is available.', 'No hay ninguna versión más reciente.'],
	'updates.betas': ['Beta channel', 'Canal beta'],
	'updates.betasHelp': [
		'Betas arrive earlier and may be unstable. Stable versions are always offered.',
		'Las betas llegan antes y pueden ser inestables. Las versiones estables se ofrecen siempre.'
	],
	'updates.betasError': [
		'The beta channel could not be changed.',
		'No se pudo cambiar el canal beta.'
	],
	'updates.launcherOutdated': [
		'{version} is available. To install it, run the installer once on the server. After that, updates will work from this page again.',
		'{version} está disponible. Para instalarla, ejecuta una vez el instalador en el servidor. Después, las actualizaciones volverán a funcionar desde esta página.'
	],
	'updates.launcherGuide': ['How to run the installer', 'Cómo ejecutar el instalador'],
	'updates.prepared': [
		'Verified bundle prepared on the server. Nothing has been installed.',
		'Paquete verificado y preparado en el servidor. No se ha instalado nada.'
	],
	'updates.unconfigured': [
		'Configure the trusted release public key on the server to enable checks.',
		'Configura en el servidor la clave pública de confianza de las versiones para activar la comprobación.'
	],
	'updates.error': [
		'The official update could not be verified.',
		'No se pudo verificar la actualización oficial.'
	],

	'settings.admin': ['Server administration', 'Administración del servidor'],
	'settings.title': ['Settings', 'Ajustes'],
	'settings.folders': ['Folders', 'Carpetas'],
	'settings.libraryFolders': ['Library folders', 'Carpetas de la biblioteca'],
	'settings.serverInfo': ['Server information', 'Información del servidor'],
	'settings.checking': ['Checking permissions…', 'Comprobando permisos…'],
	'settings.denied': [
		'Only administrators can access this section.',
		'Solo los administradores pueden acceder a esta sección.'
	],
	'settings.home': ['Back to Home', 'Volver al inicio'],
	'settings.back': ['Back to Administration', 'Volver a Administración'],
	'settings.add': ['Add folder', 'Añadir carpeta'],
	'settings.folderHelp': [
		'Add the server folders where you store music or podcasts.',
		'Añade las carpetas del servidor donde guardas música o pódcasts.'
	],
	'settings.music': ['Music', 'Música'],
	'settings.podcasts': ['Podcasts', 'Podcasts'],
	'settings.automatic': ['Automatic', 'Automática'],
	'settings.noFolders': [
		'No folders have been configured yet.',
		'Todavía no hay ninguna carpeta configurada.'
	],
	'settings.autoHelp': [
		'Automatic folders are created in the Audiofonyx data directory at startup.',
		'Las carpetas automáticas viven dentro de los datos de Audiofonyx y se crean al arrancar.'
	],
	'settings.scanHelp': [
		'Use “Scan library” in the Library to scan your folders.',
		'El botón «Escanear biblioteca» está en la Biblioteca.'
	],
	'settings.addHelp': [
		'Choose a path on this machine and the type of content it will hold.',
		'Elige una ruta de este equipo y qué tipo de contenido guardará.'
	],
	'settings.cancel': ['Cancel', 'Cancelar'],
	'settings.path': ['Folder path', 'Ruta de la carpeta'],
	'settings.pathExample': ['/path/to/another/folder', '/ruta/a/otra/carpeta'],
	'settings.pathHelp': ['Absolute path on this machine.', 'Ruta absoluta en este equipo.'],
	'settings.kind': ['Content type', 'Tipo de contenido'],
	'settings.musicHelp': ['Albums and tracks', 'Álbumes y canciones'],
	'settings.podcastHelp': ['Downloaded episodes', 'Episodios descargados'],
	'settings.loading': ['Loading…', 'Cargando…'],
	'settings.unavailable': ['Status unavailable', 'Estado no disponible'],
	'settings.configured': ['Configured', 'Configurado'],
	'settings.unconfigured': ['Not configured', 'Sin configurar'],
	'settings.credentialsHelp': [
		'Use these credentials to connect an OpenSubsonic client. The password will not be shown again.',
		'Usa estas credenciales para conectar un cliente OpenSubsonic. La contraseña no se vuelve a mostrar.'
	],
	'settings.username': ['Username', 'Usuario'],
	'settings.password': ['Password', 'Contraseña'],
	'settings.choosePassword': ['Choose a password', 'Elige una contraseña'],
	'settings.save': ['Save credentials', 'Guardar credenciales'],
	'settings.replace': [
		'Updating replaces the previous password.',
		'Actualizar sustituye la contraseña anterior.'
	],
	'settings.clientUrl': ['Client address', 'Dirección para tu cliente'],
	'settings.loadError': ['Could not load settings.', 'No se pudieron cargar los ajustes.'],
	'settings.needCredentials': [
		'Enter a username and password.',
		'Introduce un usuario y una contraseña.'
	],
	'settings.saved': [
		'Credentials saved. You can now connect your OpenSubsonic client.',
		'Credenciales guardadas. Ya puedes conectar tu cliente OpenSubsonic.'
	],
	'settings.saveError': ['Could not save credentials.', 'No se pudieron guardar las credenciales.'],
	'settings.foldersError': ['Could not save folders.', 'No se pudieron guardar las carpetas.'],
	'tools.title': ['Tools', 'Herramientas'],
	'tools.readError': [
		'Could not read the tools status.',
		'No se pudo leer el estado de las herramientas.'
	],
	'tools.actionError': ['The operation failed.', 'La operación falló.'],
	'tools.checked': ['Checked for updates.', 'Actualizaciones comprobadas.'],
	'tools.autoOn': ['Automatic updates enabled.', 'Actualización automática activada.'],
	'tools.autoOff': ['Automatic updates disabled.', 'Actualización automática desactivada.'],
	'tools.diagnosisUpdated': ['Diagnostics updated.', 'Diagnóstico actualizado.'],
	'tools.latestActivated': [
		'The latest version was installed and activated.',
		'Última versión instalada y activada.'
	],
	'tools.unpinned': ['Version unpinned.', 'Pin retirado.'],
	'tools.restored': ['The previous version was restored.', 'Se restauró la versión anterior.'],
	'tools.managed': ['Managed', 'Gestionada'],
	'tools.system': ['System', 'Sistema'],
	'tools.missing': ['Not found', 'No encontrada'],
	'tools.updates': ['Tool updates', 'Actualizaciones de herramientas'],
	'tools.auto': ['Automatic updates', 'Actualización automática'],
	'tools.check': ['Check for updates', 'Comprobar actualizaciones'],
	'tools.diagnostics': ['Diagnostics', 'Diagnóstico'],
	'tools.oK': ['All checks passed', 'Todo bien'],
	'tools.issues': ['Issues detected', 'Con incidencias'],
	'tools.review': ['Check again', 'Volver a revisar'],
	'tools.versions': ['Versions and dependencies', 'Versiones y dependencias'],
	'tools.pinned': ['Pinned', 'Fijada'],
	'tools.currentLabel': ['Active:', 'Activa:'],
	'tools.tested': ['Tested version:', 'Versión probada:'],
	'tools.latest': ['Latest available:', 'Última disponible:'],
	'tools.managedVersions': ['Managed versions', 'Versiones gestionadas'],
	'tools.noneManaged': [
		'No managed versions yet. The system version will be used if available.',
		'Todavía no hay versiones gestionadas. Se usará la del sistema si existe.'
	],
	'tools.active': ['Active', 'Activa'],
	'tools.unpin': ['Unpin', 'Desfijar'],
	'tools.pin': ['Pin', 'Fijar'],
	'tools.use': ['Use', 'Usar'],
	'tools.installLatest': ['Install latest', 'Instalar última'],
	'tools.findLatest': [
		'Check for updates to see if a new version is available.',
		'Comprueba actualizaciones para ver si hay una nueva.'
	],
	'tools.version': ['version', 'versión'],
	'tools.installUse': ['Install and use', 'Instalar y usar'],
	'tools.validationHelp': [
		'Audiofonyx checks managed versions before activating them and keeps the previous version.',
		'Audiofonyx comprueba las versiones gestionadas antes de activarlas y conserva la anterior.'
	],
	'settings.folderType': ['Folder type: {path}', 'Tipo de la carpeta {path}'],
	'settings.removeFolder': ['Remove folder {path}', 'Quitar carpeta {path}'],
	'settings.readOnly': [
		'Supports token and password authentication. Read-only access to the catalog, search, streaming with range requests, and cover art.',
		'Compatible con autenticación por token y contraseña. Solo lectura: catálogo, búsqueda, streaming con Range y carátulas.'
	],
	'settings.locationOne': ['{count} location', '{count} ubicación'],
	'settings.locationOther': ['{count} locations', '{count} ubicaciones'],
	'tools.installed': [
		'Version {version} was installed and activated.',
		'Versión {version} instalada y activada.'
	],
	'tools.activated': ['Version {version} activated.', 'Versión {version} activada.'],
	'tools.pinnedVersion': ['Version {version} pinned.', 'Versión {version} fijada.'],
	'tools.checkedAt': ['Last checked: {date}', 'Última revisión: {date}'],
	'tools.rollback': ['Roll back to {version}', 'Volver a {version}'],
	'tools.currentVersion': ['Up to date with {version}', 'Al día con {version}'],
	'tools.install': ['Install {version}', 'Instalar {version}'],
	'tools.installVersion': ['Install a version of {tool}', 'Instalar versión de {tool}'],
	'tools.systemProvided': [
		'Provided by the system (image or runtime). Audiofonyx does not download or update it here.',
		'La aporta el sistema (imagen o entorno de ejecución). Audiofonyx no la descarga ni la actualiza desde aquí.'
	],
	'tools.pinnedHelp': [
		'Pinned to {version}. Unpin to update or switch versions.',
		'Fijada a {version}. Desfíjala para actualizar o cambiar de versión.'
	],
	'serverInfo.cpuScope': ['System usage', 'Uso del sistema'],
	'serverInfo.memory': ['Memory', 'Memoria'],
	'serverInfo.memoryScope': ['System RAM', 'RAM del sistema'],
	'serverInfo.disk': ['Disk', 'Disco'],
	'serverInfo.diskScope': ['Volume where data is stored', 'Volumen donde se guardan los datos'],
	'serverInfo.unavailable': ['Unavailable', 'No disponible'],
	'serverInfo.underMinute': ['Less than 1 min', 'Menos de 1 min'],
	'serverInfo.usage': ['Resource usage', 'Uso de recursos'],
	'serverInfo.loading': ['Checking…', 'Comprobando…'],
	'serverInfo.refreshing': [
		'Readings from this session, every 5 s',
		'Lecturas de esta sesión, cada 5 s'
	],
	'serverInfo.partial': ['Partial data', 'Datos parciales'],
	'serverInfo.used': ['Used', 'Usado'],
	'serverInfo.available': ['Available', 'Disponible'],
	'serverInfo.free': ['Free', 'Libre'],
	'serverInfo.total': ['Total', 'Total'],
	'serverInfo.firstReading': ['First reading', 'Primera lectura'],
	'serverInfo.recent': ['Recent activity', 'Evolución reciente'],
	'serverInfo.platform': ['Platform', 'Plataforma'],
	'serverInfo.uptime': ['Uptime', 'Tiempo en marcha'],
	'serverInfo.latest': [' · last reading', ' · última lectura'],
	'serverInfo.noRefresh': ['Not updating.', 'Sin actualización.'],
	'serverInfo.staleAvailable': [
		' Showing the last available readings.',
		' Se muestran las últimas lecturas disponibles.'
	],
	'serverInfo.lastReading': ['Last reading · {time}', 'Última lectura · {time}'],
	'serverInfo.environment': ['Version and environment', 'Versión y entorno'],
	'serverInfo.installed': ['Installed version', 'Versión instalada'],
	'serverInfo.reading': ['Loading…', 'Consultando…'],
	'serverInfo.musicLibrary': ['Music library', 'Biblioteca musical'],
	'serverInfo.musicScope': [
		'One music catalog, organized by folder. Podcasts are not included.',
		'Un catálogo musical, organizado por carpetas. No incluye pódcasts.'
	],
	'serverInfo.readingMusic': ['Loading the library…', 'Consultando la biblioteca…'],
	'serverInfo.musicTotals': ['Music library totals', 'Totales de la biblioteca musical'],
	'serverInfo.tracks': ['Tracks', 'Pistas'],
	'serverInfo.albums': ['Albums', 'Álbumes'],
	'serverInfo.artists': ['Artists', 'Artistas'],
	'serverInfo.indexedSize': ['Indexed storage', 'Espacio indexado'],
	'serverInfo.storageByFolder': [
		'Indexed track storage by folder',
		'Espacio de las pistas indexadas por carpeta'
	],
	'serverInfo.unassigned': ['No folder assigned', 'Sin carpeta asignada'],
	'serverInfo.libraryFailure': [
		'Could not load the library.',
		'No se pudo consultar la biblioteca.'
	],
	'serverInfo.lastScan': ['Last scan', 'Último escaneo'],
	'serverInfo.running': ['In progress', 'En curso'],
	'serverInfo.failed': ['Failed', 'Falló'],
	'serverInfo.noScan': ['No scan recorded', 'No hay un escaneo registrado'],
	'serverInfo.readErrors': ['Some files could not be read', 'Con archivos que no se pudieron leer'],
	'serverInfo.unknownScanDate': [
		'Completed · date unavailable',
		'Completado · fecha no disponible'
	],
	'serverInfo.library': ['Library', 'Biblioteca'],
	'serverInfo.backups': ['Backups and storage', 'Copias y almacenamiento'],
	'serverInfo.podcasts': ['Podcasts', 'Pódcasts'],
	'serverInfo.loadingPodcasts': ['Loading podcasts…', 'Consultando pódcasts…'],
	'serverInfo.noShows': ['No subscribed shows.', 'No hay programas suscritos.'],
	'serverInfo.podcastTotals': ['Podcast totals', 'Totales de pódcasts'],
	'serverInfo.shows': ['Shows', 'Programas'],
	'serverInfo.episodes': ['Episodes', 'Episodios'],
	'serverInfo.downloaded': ['Downloaded', 'Descargados'],
	'serverInfo.audioStorage': ['Audio storage', 'Espacio del audio'],
	'serverInfo.podcastsError': [
		'Could not load podcasts.',
		'No se pudieron consultar los pódcasts.'
	],
	'serverInfo.toPodcasts': ['Go to Podcasts', 'Ir a Pódcasts'],
	'serverInfo.musicFolderOne': ['{count} music folder', '{count} carpeta de música'],
	'serverInfo.musicFolderOther': ['{count} music folders', '{count} carpetas de música'],
	'serverInfo.trackOne': ['{count} track', '{count} pista'],
	'serverInfo.trackOther': ['{count} tracks', '{count} pistas'],
	'maintenance.loadError': [
		'Could not load storage information.',
		'No se pudo leer el almacenamiento.'
	],
	'maintenance.createError': ['Could not create the backup.', 'No se pudo crear la copia.'],
	'maintenance.deleteTitle': ['Delete backup', 'Borrar copia'],
	'maintenance.delete': ['Delete', 'Borrar'],
	'maintenance.deleteError': ['Could not delete the backup.', 'No se pudo borrar la copia.'],
	'maintenance.optimized': ['Database optimized.', 'Base de datos optimizada.'],
	'maintenance.optimizeError': [
		'Could not optimize the database.',
		'No se pudo optimizar la base de datos.'
	],
	'maintenance.autoOff': ['Automatic backups disabled.', 'Copias automáticas desactivadas.'],
	'maintenance.scheduleError': [
		'Could not save the backup schedule.',
		'No se pudo guardar la frecuencia de las copias.'
	],
	'maintenance.integrityError': ['integrity check failed', 'integridad no válida'],
	'maintenance.verifyError': ['Could not verify the backup.', 'No se pudo verificar la copia.'],
	'maintenance.scheduleRestore': ['Schedule restore', 'Programar restauración'],
	'maintenance.schedule': ['Schedule', 'Programar'],
	'maintenance.restoreError': [
		'Could not schedule the restore.',
		'No se pudo programar la restauración.'
	],
	'maintenance.restoreCancelled': [
		'Scheduled restore cancelled.',
		'Restauración programada cancelada.'
	],
	'maintenance.cancelError': [
		'Could not cancel the restore.',
		'No se pudo cancelar la restauración.'
	],
	'maintenance.clearCovers': ['Clear cover art cache', 'Limpiar caché de carátulas'],
	'maintenance.clearConfirm': [
		'Clear the cover art cache? Covers will be regenerated when needed.',
		'¿Limpiar la caché de carátulas? Las portadas se regenerarán cuando se necesiten.'
	],
	'maintenance.clear': ['Clear', 'Limpiar'],
	'maintenance.clearError': [
		'Could not clear the cover art cache.',
		'No se pudo limpiar la caché de carátulas.'
	],
	'maintenance.title': ['Maintenance', 'Mantenimiento'],
	'maintenance.optimize': ['Optimize database', 'Optimizar DB'],
	'maintenance.create': ['Create backup', 'Crear copia'],
	'maintenance.system': ['System', 'Sistema'],
	'maintenance.heading': ['Backups and storage', 'Copias y almacenamiento'],
	'maintenance.description': [
		'See what uses storage, create a database backup, and download it. Your original music files are not changed.',
		'Consulta el espacio que ocupa cada cosa, crea una copia consistente de SQLite y descárgala. Las pistas originales de tu biblioteca no se tocan.'
	],
	'maintenance.library': ['Library', 'Biblioteca'],
	'maintenance.database': ['Database', 'Base de datos'],
	'maintenance.tools': ['Tools', 'Herramientas'],
	'maintenance.toolsHelp': [
		'yt-dlp, QuickJS-ng and their manifests in data/tools.',
		'yt-dlp, QuickJS-ng y sus manifiestos en data/tools.'
	],
	'maintenance.cache': ['Backups and cache', 'Copias y caché'],
	'maintenance.clearCache': ['Clear cache', 'Limpiar caché'],
	'maintenance.freeSpace': ['Free space', 'Espacio libre'],
	'maintenance.freeHelp': [
		'Available on the volume where data is stored.',
		'Disponible en el volumen donde se guardan los datos.'
	],
	'maintenance.auto': ['Automatic backups', 'Copias automáticas'],
	'maintenance.frequency': ['Frequency', 'Frecuencia'],
	'maintenance.disabled': ['Off', 'Desactivado'],
	'maintenance.six': ['Every 6 hours', 'Cada 6 horas'],
	'maintenance.twelve': ['Every 12 hours', 'Cada 12 horas'],
	'maintenance.day': ['Every 24 hours', 'Cada 24 horas'],
	'maintenance.week': ['Every 7 days', 'Cada 7 días'],
	'maintenance.save': ['Save', 'Guardar'],
	'maintenance.backup': ['Backups', 'Copias de seguridad'],
	'maintenance.back': ['Back to Administration', 'Volver a Administración'],
	'maintenance.cancelRestore': ['Cancel restore', 'Cancelar restauración'],
	'maintenance.empty': [
		'No backups yet. Use “Create backup” to make the first one.',
		'Todavía no hay copias. Crea la primera con el botón «Crear copia».'
	],
	'maintenance.verify': ['Verify', 'Verificar'],
	'maintenance.restore': ['Restore', 'Restaurar'],
	'maintenance.download': ['Download', 'Descargar'],
	'maintenance.created': ['Backup created: {name}.', 'Copia creada: {name}.'],
	'maintenance.deleteConfirm': ['Delete backup “{name}”?', '¿Borrar la copia «{name}»?'],
	'maintenance.deleted': ['Backup deleted: {name}.', 'Copia borrada: {name}.'],
	'maintenance.autoEvery': [
		'Automatic backups: every {hours} hours.',
		'Copias automáticas: cada {hours} horas.'
	],
	'maintenance.valid': [
		'Valid backup: {name} · schema v{schema} · SHA-256 {hash}…',
		'Copia válida: {name} · esquema v{schema} · sha256 {hash}…'
	],
	'maintenance.invalid': [
		'Backup “{name}” did not pass verification: {reason}.',
		'La copia «{name}» no superó la verificación: {reason}.'
	],
	'maintenance.restoreConfirm': [
		'Schedule a restore from “{name}”? It will run on server restart, after a backup of the current database is saved. Sign in again after restoration.',
		'¿Programar la restauración de «{name}»? Se aplicará al reiniciar el servidor y antes se guardará una copia de seguridad de la base de datos actual.'
	],
	'maintenance.restoreScheduled': [
		'Restore scheduled: “{name}”. Restart the server to apply it.',
		'Restauración programada: «{name}». Detén y reinicia el servidor para aplicarla.'
	],
	'maintenance.cacheCleared': [
		'Cover art cache cleared: {size} freed.',
		'Caché de carátulas limpiada: {size} liberados.'
	],
	'maintenance.missing': [
		'Missing tracks: {count}. Their files are no longer on disk.',
		'Pistas ausentes: {count}. Sus archivos ya no están en disco.'
	],
	'maintenance.staging': [
		'Temporary files: {staging} · Covers: {covers}.',
		'Archivos temporales: {staging} · Carátulas: {covers}.'
	],
	'maintenance.autoHelp': [
		'When the latest backup is older than the interval, a new one is created automatically. The server checks every minute and retains the latest 20.',
		'Si la última copia es más antigua que el intervalo, se crea una nueva automáticamente. El servidor comprueba cada minuto y se conservan las últimas 20.'
	],
	'maintenance.backupHelp': [
		'A backup contains the complete SQLite database. Music files are not included.',
		'Una copia es un archivo SQLite completo de la base de datos. Los archivos de música no se incluyen.'
	],
	'maintenance.pending': [
		'Restore pending: {name}. It will run on server restart, after a backup of the current database is saved. Sign in again after restoration.',
		'Restauración pendiente: {name}. Se aplicará al reiniciar el servidor y antes se guardará una copia de la base actual. Vuelve a iniciar sesión después de restaurar.'
	],
	'maintenance.restoreHelp': [
		'“Restore” verifies and schedules the backup. On restart, the current database is backed up and replaced with the selected copy. Scheduled restoration signs everyone out of their browser sessions. You can also restore a backup manually while the server is stopped. The latest 20 backups are kept, with a SHA-256 checksum shown for each.',
		'«Restaurar» verifica y programa la copia. Al reiniciar, se guarda una copia de la base de datos actual y se sustituye por la elegida. La restauración programada cierra todas las sesiones del navegador. También puedes restaurarla manualmente con el servidor parado. Se conservan las últimas 20 copias y cada una muestra su SHA-256.'
	],
	'maintenance.trackOne': ['{count} track', '{count} pista'],
	'maintenance.trackOther': ['{count} tracks', '{count} pistas'],
	'maintenance.albumOne': ['{count} album', '{count} álbum'],
	'maintenance.albumOther': ['{count} albums', '{count} álbumes'],
	'maintenance.artistOne': ['{count} artist', '{count} artista'],
	'maintenance.artistOther': ['{count} artists', '{count} artistas'],
	'maintenance.copyOne': ['{count} backup', '{count} copia'],
	'maintenance.copyOther': ['{count} backups', '{count} copias'],
	'requests.pageTitle': ['Requests', 'Peticiones']
} as const;
