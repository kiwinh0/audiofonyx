import { messagesPasskeys } from './messages-passkeys.js';
import { messagesN } from './messages-n.js';
import { messagesA } from './messages-a.js';
import { messagesB } from './messages-b.js';
// UI messages. Each key defines both English and Spanish.
// Keep runtime identifiers, metadata and user content outside this dictionary.
export const messages = {
  'setup.stepWelcome': ['Welcome', 'Bienvenida'],
  'setup.stepAccount': ['Account', 'Cuenta'],
  'setup.stepReady': ['Done', 'Fin'],
  'setup.avatarOptional': ['Profile photo (optional)', 'Foto de perfil (opcional)'],
  'setup.photoFormat': ['JPG or PNG, up to 2 MB.', 'JPG o PNG, hasta 2 MB.'],
  'setup.avatarSelected': ['Photo selected. It will be saved after account creation.', 'Foto seleccionada. Se guardará después de crear la cuenta.'],
  'setup.avatarSaving': ['Saving your profile photo…', 'Guardando tu foto de perfil…'],
  'setup.avatarSaved': ['Profile photo saved.', 'Foto de perfil guardada.'],
  'setup.avatarUnconfirmed': ['Your account is ready, but the photo could not be confirmed. Retry, remove it, or open Audiofonyx and manage it later.', 'Tu cuenta está lista, pero no se pudo confirmar la foto. Puedes reintentar, retirarla o entrar en Audiofonyx y gestionarla más adelante.'],
  'setup.avatarRetry': ['Retry photo upload', 'Reintentar guardar la foto'],
  'setup.avatarRemoving': ['Removing your profile photo…', 'Retirando tu foto de perfil…'],
  'setup.avatarRemoveProblem': ['The photo could not be removed right now. You can try again from your profile.', 'No se pudo retirar la foto ahora. Puedes volver a intentarlo desde tu perfil.'],
  'setup.pageTitle': ['Set up Audiofonyx', 'Configurar Audiofonyx'],
  'setup.progress': ['Server setup', 'Configuración del servidor'],
  'setup.welcome': ['Welcome to Audiofonyx', 'Te damos la bienvenida a Audiofonyx'],
  'setup.account': ['Your administrator account', 'Tu cuenta de administrador'],
  'setup.ready': ['All set', 'Todo listo'],
  'setup.welcomeHelp': ['Create the first administrator account to start using Audiofonyx.', 'Crea la primera cuenta de administrador para empezar a usar Audiofonyx.'],
  'setup.start': ['Get started', 'Empezar'],
  'setup.back': ['Back', 'Atrás'],
  'setup.continue': ['Continue', 'Continuar'],
  'setup.accountHelp': ['Use this account to sign in and manage your server.', 'Con esta cuenta podrás iniciar sesión y gestionar el servidor.'],
  'setup.accountCreatedHelp': ['Your account is already set up. You can change your details in My profile.', 'La cuenta ya está creada. Puedes cambiar tus datos desde Mi perfil.'],
  'setup.returnToDone': ['Return to Done', 'Volver a Fin'],
  'setup.accountInvalid': ['Use a username of 2–64 characters with no spaces or colons, and a password of at least 8 characters.', 'Usa un nombre de usuario de 2 a 64 caracteres sin espacios ni dos puntos y una contraseña de al menos 8 caracteres.'],
  'setup.rateLimited': ['Too many attempts. Wait a moment and try again.', 'Ha habido demasiados intentos. Espera un momento y vuelve a intentarlo.'],
  'setup.error': ['Could not create the administrator. Check your connection and try again.', 'No se pudo crear el administrador. Comprueba la conexión e inténtalo de nuevo.'],
  'setup.createAccount': ['Create account', 'Crear cuenta'],
  'setup.readyAdmin': ['Administrator account created', 'Cuenta de administrador creada'],
  'setup.readySession': ['Signed in', 'Sesión iniciada'],
  'setup.readyHelp': ['Add your music to start listening.', 'Añade tu música y empieza a escuchar.'],
  'setup.openApp': ['Open Audiofonyx', 'Entrar en Audiofonyx'],
  'search.artistOne': ['{count} artist', '{count} artista'],
  'search.artistMany': ['{count} artists', '{count} artistas'],
  'search.albumOne': ['{count} album', '{count} álbum'],
  'search.albumMany': ['{count} albums', '{count} álbumes'],
  'search.trackOne': ['{count} track', '{count} pista'],
  'search.trackMany': ['{count} tracks', '{count} pistas'],
  'search.resultOne': ['{count} result', '{count} resultado'],
  'search.resultMany': ['{count} results', '{count} resultados'],
  'player.trackPlayError': ['Could not play this track.', 'No se pudo reproducir esta pista.'],
  'player.trackLoadError': ['Could not load this track.', 'No se pudo cargar esta pista.'],
  'request.durationHelp': [
    'Providing the artist and duration helps rule out live versions, covers and other recordings. You can add the duration later if you don’t know it.',
    'El artista y la duración ayudan a rechazar versiones en directo, covers o grabaciones equivocadas. Puedes añadir la duración más tarde si no la sabes.'
  ],
  ...messagesA,
  ...messagesB,
  ...messagesN,
  ...messagesPasskeys,
  'inbox.sessionChecking': ['Checking session…', 'Comprobando la sesión…'],
  'inbox.signInPrompt': ['Sign in to see your notifications.', 'Inicia sesión para ver tus notificaciones.'],
  'auth.verifyAndEnter': ['Verify and sign in', 'Verificar y entrar'],
  'auth.passkeySignIn': ['Sign in with a passkey', 'Entrar con clave de acceso'],
  'auth.passwordSignIn': ['Use password', 'Usar contraseña'],
  'auth.passkeyConfirmAgain': ['Enter the code from your authenticator app. Then confirm the same passkey again.', 'Introduce el código de tu aplicación de autenticación y confirma la misma clave de acceso otra vez.'],
  "locale.title": [
    "Language",
    "Idioma"
  ],
  "locale.localPreference": [
    "This preference is saved in this browser.",
    "Esta preferencia se guarda en este navegador."
  ],
  "nav.home": [
    "Home",
    "Inicio"
  ],
  "nav.discover": [
    "Discover",
    "Descubrir"
  ],
  "nav.search": [
    "Search",
    "Buscar"
  ],
  "nav.library": [
    "Library",
    "Biblioteca"
  ],
  "nav.collection": [
    "Collection",
    "Colección"
  ],
  "nav.downloads": [
    "Downloads",
    "Descargas"
  ],
  "nav.podcasts": [
    "Podcasts",
    "Podcasts"
  ],
  "nav.settings": [
    "Settings",
    "Ajustes"
  ],
  "nav.tools": [
    "Tools",
    "Herramientas"
  ],
  "nav.requests": [
    "Requests",
    "Peticiones"
  ],
  "nav.main": [
    "Main navigation",
    "Navegación principal"
  ],
  "nav.side": [
    "Sidebar",
    "Navegación lateral"
  ],
  "nav.music": [
    "Your music",
    "Tu música"
  ],
  "nav.activity": [
    "My activity",
    "Mi actividad"
  ],
  "nav.more": [
    "More",
    "Más"
  ],
  "nav.closeMenu": [
    "Close menu",
    "Cerrar menú"
  ],
  "nav.skip": [
    "Skip to content",
    "Saltar al contenido"
  ],
  "nav.searchAll": [
    "Search all of Audiofonyx…",
    "Buscar en todo Audiofonyx…"
  ],
  "nav.searchLabel": [
    "Search the library and catalog",
    "Búsqueda global en la biblioteca y el catálogo"
  ],
  "nav.admin": [
    "Server administration",
    "Administración del servidor"
  ],
  "nav.checkPermissions": [
    "Checking permissions…",
    "Comprobando permisos…"
  ],
  "nav.adminOnly": [
    "Only administrators can access this section.",
    "Solo los administradores pueden acceder a esta sección."
  ],
  "nav.backHome": [
    "Back to home",
    "Volver al inicio"
  ],
  "nav.server": [
    "Server",
    "Servidor"
  ],
  "nav.online": [
    "Online",
    "En línea"
  ],
  "nav.offline": [
    "Offline",
    "Sin conexión"
  ],
  "nav.checking": [
    "Checking…",
    "Comprobando…"
  ],
  "nav.local": [
    "Local",
    "Local"
  ],
  "nav.appDescription": [
    "Audiofonyx: lightweight, self-hosted music under your control.",
    "Audiofonyx: tu música autoalojada, ligera y bajo tu control."
  ],
  "account.profile": [
    "My profile",
    "Mi perfil"
  ],
  "account.security": [
    "Security",
    "Seguridad"
  ],
  "account.sessions": [
    "Sessions",
    "Sesiones"
  ],
  "account.tokens": [
    "Tokens",
    "Tokens"
  ],
  "account.appearance": [
    "Appearance",
    "Apariencia"
  ],
  "account.menu": [
    "Profile menu",
    "Menú de perfil"
  ],
  "account.signOut": [
    "Sign out",
    "Cerrar sesión"
  ],
  "account.signOutFailed": [
    "Could not sign out.",
    "No se pudo cerrar la sesión."
  ],
  "account.users": [
    "Users",
    "Usuarios"
  ],
  "account.folders": [
    "Library folders",
    "Carpetas de la biblioteca"
  ],
  "account.storage": [
    "Backups and storage",
    "Copias y almacenamiento"
  ],
  "account.serverInfo": [
    "Server information",
    "Información del servidor"
  ],
  "account.access": [
    "Access and users",
    "Acceso y usuarios"
  ],
  "account.theme": [
    "Theme",
    "Tema"
  ],
  "account.themeLabel": [
    "Audiofonyx theme",
    "Tema de Audiofonyx"
  ],
  "account.light": [
    "Light",
    "Claro"
  ],
  "account.dark": [
    "Dark",
    "Oscuro"
  ],
  "account.system": [
    "System",
    "Sistema"
  ],
  "auth.title": [
    "Sign in · Audiofonyx",
    "Acceso · Audiofonyx"
  ],
  "auth.checking": [
    "Checking access…",
    "Comprobando acceso…"
  ],
  "auth.firstRun": [
    "First-time setup",
    "Primer arranque"
  ],
  "auth.private": [
    "Private access",
    "Acceso privado"
  ],
  "auth.createAdmin": [
    "Create administrator",
    "Crear administrador"
  ],
  "auth.welcome": [
    "Back to your listening room.",
    "Vuelve a tu sala."
  ],
  "auth.setupHelp": [
    "Create the first account to protect access to your server.",
    "Crea la primera cuenta para proteger el acceso a tu servidor."
  ],
  "auth.signInHelp": [
    "Use your username and password. Your session is saved in an HttpOnly cookie.",
    "Usa tu usuario y contraseña. La sesión queda guardada en una cookie HttpOnly."
  ],
  "auth.username": [
    "Username",
    "Usuario"
  ],
  "auth.password": [
    "Password",
    "Contraseña"
  ],
  "auth.repeat": [
    "Repeat password",
    "Repite la contraseña"
  ],
  "auth.minLength": [
    "At least 8 characters.",
    "Mínimo 8 caracteres."
  ],
  "auth.code": [
    "6-digit code",
    "Código de 6 dígitos"
  ],
  "auth.loginHeading": ["Sign in", "Iniciar sesión"],
  "auth.loginContext": ["Access your music library.", "Accede a tu biblioteca."],
  "auth.showPassword": ["Show password", "Mostrar contraseña"],
  "auth.hidePassword": ["Hide password", "Ocultar contraseña"],
  "auth.signIn": [
    "Sign in",
    "Entrar"
  ],
  "auth.retry": [
    "Retry",
    "Reintentar"
  ],
  "auth.footer": [
    "Audiofonyx · local, private access",
    "Audiofonyx · acceso local y privado"
  ],
  "auth.statusError": [
    "Could not read the access status.",
    "No se pudo leer el estado de acceso."
  ],
  "auth.missingCredentials": [
    "Enter your username and password.",
    "Escribe tu usuario y contraseña."
  ],
  "auth.mismatch": [
    "The passwords do not match.",
    "Las dos contraseñas no coinciden."
  ],
  "auth.enterCode": [
    "Enter your two-step verification code.",
    "Introduce el código de autenticación en dos pasos."
  ],
  "auth.error": [
    "Could not sign in.",
    "No se pudo iniciar sesión."
  ],
  "auth.invalid": [
    "Incorrect username or password.",
    "Usuario o contraseña incorrectos."
  ],
  "auth.invalidCode": [
    "The verification code is not valid.",
    "El código de verificación no es válido."
  ],
  "accent.title": [
    "Accent color",
    "Color de acento"
  ],
  "accent.description": [
    "Customize the color of controls and navigation in this browser.",
    "Personaliza el color de los controles y la navegación en este navegador."
  ],
  "accent.reset": [
    "Restore default color",
    "Restaurar color predeterminado"
  ],
  "accent.green": [
    "Green (default)",
    "Verde (predeterminado)"
  ],
  "accent.blue": [
    "Blue",
    "Azul"
  ],
  "accent.violet": [
    "Violet",
    "Violeta"
  ],
  "accent.amber": [
    "Amber",
    "Ámbar"
  ],
  "account.openSubsonic": [
    "OpenSubsonic",
    "OpenSubsonic"
  ],
  "action.done": [
    "Done",
    "Hecho"
  ],
  "action.cancel": [
    "Cancel",
    "Cancelar"
  ],
  "action.confirm": [
    "Confirm",
    "Confirmar"
  ],
  "action.save": [
    "Save changes",
    "Guardar cambios"
  ],
  "action.copy": [
    "Copy",
    "Copiar"
  ],
  "action.copied": [
    "Copied",
    "Copiado"
  ],
  "action.edit": [
    "Edit",
    "Editar"
  ],
  "action.remove": [
    "Delete",
    "Eliminar"
  ],
  "action.revoke": [
    "Revoke",
    "Revocar"
  ],
  "action.disable": [
    "Disable",
    "Desactivar"
  ],
  "account.adminBack": [
    "Back to server administration",
    "Volver a Administración del servidor"
  ],
  "account.profileSections": [
    "Profile sections",
    "Secciones de perfil"
  ],
  "account.adminRole": [
    "Administrator",
    "Administrador"
  ],
  "account.userRole": [
    "User",
    "Usuario"
  ],
  "account.role": [
    "Role",
    "Rol"
  ],
  "account.username": [
    "Username",
    "Nombre de usuario"
  ],
  "account.newPassMin": [
    "At least 8 characters",
    "Mínimo 8 caracteres"
  ],
  "account.userScope": [
    "User · library and own profile",
    "Usuario · biblioteca y su perfil"
  ],
  "account.adminScope": [
    "Administrator · full access",
    "Administrador · acceso total"
  ],
  "account.adminCapabilities": [
    ": full access.",
    ": acceso total."
  ],
  "account.userCapabilities": [
    ": library, requests, playlists, podcasts and own profile, with no settings or tools access.",
    ": biblioteca, adquisición, playlists, podcasts y su propio perfil, sin ajustes ni herramientas."
  ],
  "account.self": [
    "you",
    "tú"
  ],
  "account.addUser": [
    "Add user",
    "Añadir usuario"
  ],
  "account.editUser": [
    "Edit {name}",
    "Editar a {name}"
  ],
  "account.deleteUser": [
    "Delete {name}",
    "Eliminar a {name}"
  ],
  "account.createUser": [
    "Create user",
    "Crear usuario"
  ],
  "account.editUserHelp": [
    "You can change their username or role. Their password stays the same.",
    "Puedes cambiar su nombre o su rol. La contraseña no cambia."
  ],
  "account.createUserHelp": [
    "Create a local account. They will sign in with this username and password.",
    "Crea una cuenta local. Entrará con este usuario y contraseña."
  ],
  "account.createdUser": [
    "User created.",
    "Usuario creado."
  ],
  "account.updatedUser": [
    "User updated.",
    "Usuario actualizado."
  ],
  "account.removedUser": [
    "User deleted.",
    "Usuario eliminado."
  ],
  "account.deleteUserTitle": [
    "Delete user",
    "Eliminar usuario"
  ],
  "account.usernameNeeded": [
    "Enter a username.",
    "Escribe el nombre de usuario."
  ],
  "account.credentialsNeeded": [
    "Enter a username and password for the new user.",
    "Escribe usuario y contraseña para el nuevo usuario."
  ],
  "account.createUserError": [
    "Could not create the user.",
    "No se pudo crear el usuario."
  ],
  "account.updateUserError": [
    "Could not update the user.",
    "No se pudo actualizar el usuario."
  ],
  "account.deleteUserError": [
    "Could not delete the user.",
    "No se pudo eliminar el usuario."
  ],
  "avatar.change": [
    "Change photo",
    "Cambiar foto"
  ],
  "avatar.add": [
    "Add photo",
    "Añadir foto"
  ],
  "avatar.remove": [
    "Remove photo",
    "Quitar foto"
  ],
  "avatar.help": [
    "JPG or PNG, up to 2 MB.",
    "JPG o PNG, hasta 2 MB."
  ],
  "avatar.invalid": [
    "Choose a JPG or PNG image up to 2 MB.",
    "Elige una imagen JPG o PNG de hasta 2 MB."
  ],
  "avatar.error": [
    "Could not update the photo.",
    "No se pudo actualizar la foto."
  ],
  "tokens.created": [
    "Token created",
    "Token creado"
  ],
  "tokens.createTitle": [
    "Create access token",
    "Crear token de acceso"
  ],
  "tokens.copyOnce": [
    "Copy it now. It will not be shown again.",
    "Cópialo ahora. No se volverá a mostrar."
  ],
  "tokens.clientHelp": [
    "A token lets an HTTP client authenticate using Authorization: Bearer.",
    "Un token permite a un cliente HTTP autenticarse con Authorization: Bearer."
  ],
  "tokens.create": [
    "Create token",
    "Crear token"
  ],
  "tokens.copyNow": [
    "Copy this token now",
    "Copia este token ahora"
  ],
  "tokens.lost": [
    "It will not be shown again. If you lose it, revoke it and create another.",
    "No se volverá a mostrar. Si lo pierdes, revócalo y crea otro."
  ],
  "tokens.copied": [
    "Token copied to the clipboard.",
    "Token copiado al portapapeles."
  ],
  "tokens.label": [
    "Token name",
    "Nombre del token"
  ],
  "tokens.example": [
    "e.g. laptop or CLI client",
    "p. ej. portátil o cliente CLI"
  ],
  "tokens.labelHelp": [
    "The name helps you recognize it. The token is stored as a hash.",
    "El nombre solo te ayuda a reconocerlo. El token se guarda como hash."
  ],
  "tokens.title": [
    "Access tokens",
    "Tokens de acceso"
  ],
  "tokens.httpClients": [
    "For HTTP clients, send",
    "Para clientes HTTP: envía"
  ],
  "tokens.hashHelp": [
    ". Tokens are stored as hashes and cannot be read back.",
    ". Los tokens se guardan como hash y no se pueden volver a leer."
  ],
  "tokens.empty": [
    "No personal tokens yet.",
    "Todavía no hay tokens personales."
  ],
  "tokens.untitled": [
    "Unnamed token",
    "Token sin nombre"
  ],
  "tokens.lastUsed": [
    " · used {date}",
    " · usado {date}"
  ],
  "tokens.unused": [
    " · unused",
    " · sin usar"
  ],
  "tokens.labelRequired": [
    "Enter a name to recognize the token.",
    "Escribe un nombre para reconocer el token."
  ],
  "tokens.createError": [
    "Could not create the token.",
    "No se pudo crear el token."
  ],
  "tokens.copyError": [
    "Could not copy to the clipboard. Select the text manually.",
    "No se pudo copiar al portapapeles. Selecciona el texto manualmente."
  ],
  "tokens.revokeTitle": [
    "Revoke token",
    "Revocar token"
  ],
  "tokens.revoked": [
    "Token revoked.",
    "Token revocado."
  ],
  "tokens.revokeError": [
    "Could not revoke the token.",
    "No se pudo revocar el token."
  ],
  "password.title": [
    "Change password",
    "Cambiar contraseña"
  ],
  "password.current": [
    "Current password",
    "Contraseña actual"
  ],
  "password.next": [
    "New password",
    "Nueva contraseña"
  ],
  "password.confirm": [
    "Repeat new password",
    "Repite la nueva contraseña"
  ],
  "password.nextShort": [
    "New (min. 8)",
    "Nueva (mín. 8)"
  ],
  "password.confirmShort": [
    "Repeat new password",
    "Repite la nueva"
  ],
  "password.showCurrent": [
    "Show current password",
    "Mostrar contraseña actual"
  ],
  "password.hideCurrent": [
    "Hide current password",
    "Ocultar contraseña actual"
  ],
  "password.showNext": [
    "Show new password",
    "Mostrar nueva contraseña"
  ],
  "password.hideNext": [
    "Hide new password",
    "Ocultar nueva contraseña"
  ],
  "password.showConfirm": [
    "Show password confirmation",
    "Mostrar confirmación de contraseña"
  ],
  "password.hideConfirm": [
    "Hide password confirmation",
    "Ocultar confirmación de contraseña"
  ],
  "password.update": [
    "Update password",
    "Actualizar contraseña"
  ],
  "password.missing": [
    "Enter the current and new passwords.",
    "Escribe la contraseña actual y la nueva."
  ],
  "password.mismatch": [
    "The new passwords do not match.",
    "Las dos contraseñas nuevas no coinciden."
  ],
  "password.updated": [
    "Password updated. Your other sessions have been signed out.",
    "Contraseña actualizada. Las demás sesiones se han cerrado."
  ],
  "password.updateError": [
    "Could not change the password.",
    "No se pudo cambiar la contraseña."
  ],
  "twoFactor.title": [
    "Two-step verification",
    "Verificación en dos pasos"
  ],
  "twoFactor.description": [
    "When you sign in, Audiofonyx will ask for your password and a temporary six-digit code from your authenticator app.",
    "Al iniciar sesión, además de tu contraseña, Audiofonyx te pedirá un código temporal de 6 dígitos de tu aplicación de autenticación."
  ],
  "twoFactor.enabledFor": [
    "Enabled for {name}.",
    "Activada para {name}."
  ],
  "twoFactor.disablePassword": [
    "Password to disable",
    "Contraseña para desactivar"
  ],
  "twoFactor.key": [
    "Key to enter manually in your authenticator app:",
    "Clave para añadir manualmente en la aplicación:"
  ],
  "twoFactor.compatible": [
    "Setup link for compatible apps:",
    "Enlace de configuración para aplicaciones compatibles:"
  ],
  "twoFactor.enable": [
    "Enable two-step verification",
    "Activar verificación en dos pasos"
  ],
  "twoFactor.addKey": [
    "Add the key to your authenticator app and confirm using its generated code.",
    "Añade la clave a tu aplicación de autenticación y confirma con el código que genere."
  ],
  "twoFactor.setupError": [
    "Could not start two-step verification setup.",
    "No se pudo iniciar la configuración de la verificación en dos pasos."
  ],
  "twoFactor.codeRequired": [
    "Enter the six-digit code.",
    "Introduce el código de 6 dígitos."
  ],
  "twoFactor.enabled": [
    "Two-step verification enabled.",
    "Verificación en dos pasos activada."
  ],
  "twoFactor.codeError": [
    "Could not confirm the code.",
    "No se pudo confirmar el código."
  ],
  "twoFactor.passwordRequired": [
    "Enter your password to disable two-step verification.",
    "Escribe tu contraseña para desactivar la verificación en dos pasos."
  ],
  "twoFactor.disabled": [
    "Two-step verification disabled.",
    "Verificación en dos pasos desactivada."
  ],
  "twoFactor.disableError": [
    "Could not disable two-step verification.",
    "No se pudo desactivar 2FA."
  ],
  "session.title": [
    "Active sessions",
    "Sesiones activas"
  ],
  "session.countOne": [
    "{count} browser session.",
    "{count} sesión de navegador."
  ],
  "session.countOther": [
    "{count} browser sessions.",
    "{count} sesiones de navegador."
  ],
  "session.tokensSeparate": [
    "Tokens are managed separately.",
    "Los tokens se gestionan por separado."
  ],
  "session.closeOthers": [
    "Sign out of other sessions",
    "Cerrar otras sesiones"
  ],
  "session.closing": [
    "Signing out…",
    "Cerrando…"
  ],
  "session.this": [
    "This session",
    "Esta sesión"
  ],
  "session.other": [
    "Other session",
    "Otra sesión"
  ],
  "session.dates": [
    "Started {start} · expires {end}",
    "Desde {start} · caduca {end}"
  ],
  "session.closeOne": [
    "Sign out of session {id}",
    "Cerrar sesión {id}"
  ],
  "session.closed": [
    "Session signed out.",
    "Sesión cerrada."
  ],
  "session.closeAll": [
    "Sign out of sessions",
    "Cerrar sesiones"
  ],
  "session.noneToClose": [
    "There were no other sessions to sign out of.",
    "No había otras sesiones que cerrar."
  ],
  "session.closeOthersError": [
    "Could not sign out of the other sessions.",
    "No se pudieron cerrar las otras sesiones."
  ],
  "session.confirmDated": [
    "Session {id}, started on {date}, will end. This session will stay signed in.",
    "Se cerrará la sesión {id}, iniciada el {date}. Esta sesión permanecerá abierta."
  ],
  "session.confirm": [
    "Session {id} will end. This session will stay signed in.",
    "Se cerrará la sesión {id}. Esta sesión permanecerá abierta."
  ],
  "session.confirmOthers": [
    "Sign out of all the other sessions? This browser will stay signed in.",
    "¿Cerrar todas las demás sesiones? Este navegador seguirá conectado."
  ],
  "session.closedOne": [
    "Sessions signed out: {count}.",
    "Sesiones cerradas: {count}."
  ],
  "session.closedOther": [
    "Sessions signed out: {count}.",
    "Sesiones cerradas: {count}."
  ],
  "home.firstGuide": ["Add your first songs", "Añade tus primeras canciones"],
  "home.firstGuideIntro": ["Point Audiofonyx to your music, then scan it to make it available in the library.", "Indica a Audiofonyx dónde está tu música y escanéala para verla en Biblioteca."],
  "home.firstFolder": ["Choose a music folder", "Elige la carpeta de música"],
  "home.firstFolderHelp": ["Add a folder on the server. Audiofonyx reads it without uploading your files.", "Añade una carpeta del servidor. Audiofonyx lee los archivos sin subirlos."],
  "home.firstScan": ["Scan the library", "Escanea la biblioteca"],
  "home.firstScanHelp": ["Open Library and select Scan library to find your songs.", "En Biblioteca, pulsa «Escanear biblioteca» para detectar tus canciones."],
  "home.firstSong": ["Play your first song", "Pon tu primera canción"],
  "home.firstSongHelp": ["When the scan is done, open Songs in Library and choose a track to play.", "Cuando termine el escaneo, abre Canciones en Biblioteca y elige una pista para reproducirla."],
  "home.firstOpenFolders": ["Go to music folders", "Ir a Carpetas"],
  "home.firstOpenLibrary": ["Go to Library to scan", "Ir a Biblioteca para escanear"],
  "home.tourReplay": ["Quick tour", "Visita guiada"],
  "home.tourStep": ["Step {current} of {total}", "Paso {current} de {total}"],
  "home.tourSkip": ["Skip tour", "Omitir guía"],
  "home.tourNext": ["Next", "Siguiente"],
  "home.tourDone": ["Done", "Terminar"],
  "home.tourFoldersHelp": ["In Server administration, open Folders. Choose a music folder on the server; files are not uploaded.", "Desde Administración del servidor, abre Carpetas. Elige una carpeta del servidor donde esté tu música; los archivos no se suben."],
  "home.tourOpenSongs": ["Open Songs", "Abrir Canciones"],
  "home.tourDownloads": ["Downloads (optional)", "Descargas (opcional)"],
  "home.tourDownloadsHelp": ["Open Downloads to check the queue and see what has already finished.", "Abre Descargas para consultar la cola y el historial."],
  "home.tourOpenDownloads": ["Open Downloads", "Abrir Descargas"],
  "home.tourListen": ["Find and play music", "Busca y escucha música"],
  "home.tourListenHelp": ["Open Library to explore what is available, or use Search. In Songs, choose a track to play.", "En Biblioteca puedes explorar la música disponible o usar Buscar. En Canciones, elige una pista para reproducirla."],
  "home.tourCollection": ["Keep your favourites", "Guarda lo que te gusta"],
  "home.tourCollectionHelp": ["Open Collection to find your favourites and playlists. On mobile, Collection is in More.", "En Colección encontrarás tus favoritos y listas. En móvil, Colección está en Más."],
  "home.tourOpenCollection": ["Open Collection", "Abrir Colección"],
  "home.tourProfile": ["Make it yours", "Personaliza tu perfil"],
  "home.tourProfileHelp": ["Use the avatar menu to find My profile and your personal preferences.", "Pulsa el avatar para abrir Mi perfil y ver tus preferencias."],
  "home.tourOpenProfile": ["Open My profile", "Abrir Mi perfil"],
  "home.heading": [
    "Home",
    "Inicio"
  ],
  "home.kicker": [
    "Local music",
    "Fonoteca local"
  ],
  "home.featureKicker": [
    "Your collection",
    "Tu colección local"
  ],
  "home.featureTitle": [
    "Find your next listen",
    "Tu próxima escucha"
  ],
  "home.featureDesc": [
    "Explore the albums you already have in Audiofonyx.",
    "Explora los álbumes que ya tienes en Audiofonyx."
  ],
  "home.admin": [
    "Create administrator",
    "Crear administrador"
  ],
  "home.addMusic": [
    "Add my music",
    "Añadir mi música"
  ],
  "home.browse": [
    "Browse my library",
    "Explorar mi biblioteca"
  ],
  "home.keepListening": [
    "Continue listening",
    "Seguir escuchando"
  ],
  "home.resume": [
    "Resume",
    "Reanudar"
  ],
  "home.shortcuts": [
    "Library shortcuts",
    "Atajos de la biblioteca"
  ],
  "home.artists": [
    "Artists",
    "Artistas"
  ],
  "home.favorites": [
    "Favorites",
    "Favoritos"
  ],
  "home.downloads": [
    "Downloads",
    "Descargas"
  ],
  "home.podcasts": [
    "Podcasts",
    "Pódcasts"
  ],
  "home.browseAlbums": [
    "Explore albums",
    "Explorar álbumes"
  ],
  "home.seeAll": [
    "View all",
    "Ver todo"
  ],
  "home.loadingAlbums": [
    "Loading albums…",
    "Cargando álbumes…"
  ],
  "home.albumsError": [
    "Could not load albums.",
    "No se pudieron cargar los álbumes."
  ],
  "home.albumsEmpty": [
    "Add music to your library to see your albums here.",
    "Tus álbumes aparecerán aquí al añadir música a la biblioteca."
  ],
  "home.yourShows": [
    "Your podcasts",
    "Tus pódcast"
  ],
  "home.openShows": [
    "Go to podcasts",
    "Ir a pódcast"
  ],
  "home.loadingShows": [
    "Loading subscriptions…",
    "Cargando suscripciones…"
  ],
  "home.showError": [
    "Could not load podcasts.",
    "No se pudieron cargar los pódcast."
  ],
  "home.showEmpty": [
    "No subscriptions yet. Add one in Podcasts.",
    "Aún no hay suscripciones. Puedes añadir una desde Pódcast."
  ],
  "home.showEpisodes": [
    "View episodes",
    "Ver episodios"
  ],
  "home.pauseEpisode": [
    "Pause episode",
    "Pausar episodio"
  ],
  "home.playEpisode": [
    "Play available episode",
    "Reproducir episodio disponible"
  ],
  "home.resumeTime": [
    "At {time}",
    "Desde {time}"
  ],
  "home.showDetails": [
    "View episodes for {name}",
    "Ver episodios de {name}"
  ],
  "home.showActions": [
    "Actions for {name}",
    "Acciones de {name}"
  ],
  "home.episodeOne": [
    "{count} episode",
    "{count} episodio"
  ],
  "home.episodeMany": [
    "{count} episodes",
    "{count} episodios"
  ],
  "home.pauseNamed": [
    "Pause {name}",
    "Pausar {name}"
  ],
  "home.playNamed": [
    "Play {name}",
    "Reproducir {name}"
  ],
  "player.clearQueue": [
    "Clear queue",
    "Vaciar cola"
  ],
  "player.smallLyrics": [
    "Decrease lyrics size",
    "Reducir tamaño de letra"
  ],
  "player.largeLyrics": [
    "Increase lyrics size",
    "Aumentar tamaño de letra"
  ],
  "player.closeLyrics": [
    "Close lyrics",
    "Cerrar letras"
  ],
  "player.loadingLyrics": [
    "Looking for lyrics…",
    "Buscando letras…"
  ],
  "player.noLyrics": [
    "No lyrics available for this track.",
    "No hay letras disponibles para esta pista."
  ],
  "player.playing": [
    "Now playing",
    "Ahora suena"
  ],
  "player.paused": [
    "Paused",
    "En pausa"
  ],
  "player.shuffle": [
    "Shuffle",
    "Aleatorio"
  ],
  "player.previous": [
    "Previous track",
    "Pista anterior"
  ],
  "player.pause": [
    "Pause",
    "Pausar"
  ],
  "player.play": [
    "Play",
    "Reproducir"
  ],
  "player.next": [
    "Next track",
    "Pista siguiente"
  ],
  "player.repeatOne": [
    "Repeat one",
    "Repetir una"
  ],
  "player.repeatAll": [
    "Repeat all",
    "Repetir todas"
  ],
  "player.repeatOff": [
    "Repeat off",
    "Sin repetición"
  ],
  "player.seek": [
    "Playback position",
    "Posición de reproducción"
  ],
  "player.unmute": [
    "Unmute",
    "Activar sonido"
  ],
  "player.mute": [
    "Mute",
    "Silenciar"
  ],
  "player.volume": [
    "Volume",
    "Volumen"
  ],
  "player.lyrics": [
    "Lyrics",
    "Letras"
  ],
  "player.queue": [
    "Playback queue",
    "Cola de reproducción"
  ],
  "player.close": [
    "Close player",
    "Cerrar reproductor"
  ],
  "player.queueOne": [
    "Queue · {count} track",
    "Cola · {count} pista"
  ],
  "player.queueMany": [
    "Queue · {count} tracks",
    "Cola · {count} pistas"
  ],
  "player.up": [
    "Move {title} up in the queue",
    "Subir {title} en la cola"
  ],
  "player.down": [
    "Move {title} down in the queue",
    "Bajar {title} en la cola"
  ],
  "player.remove": [
    "Remove {title} from the queue",
    "Quitar {title} de la cola"
  ],
  "player.lyricsTitle": [
    "Lyrics · {title}",
    "Letras · {title}"
  ],
  "player.cover": [
    "Cover for {title}",
    "Portada de {title}"
  ],
  "discover.heading": [
    "Discover",
    "Descubrir"
  ],
  "discover.catalogError": [
    "Could not load the external catalog.",
    "No se pudo consultar el catálogo externo."
  ],
  "discover.timeout": [
    "The external catalog took too long to respond.",
    "El catálogo externo tardó demasiado en responder."
  ],
  "discover.pending": [
    "Request sent. Awaiting approval.",
    "Solicitud enviada. Pendiente de aprobación."
  ],
  "discover.actionError": [
    "Could not complete the action. Try again.",
    "No se pudo completar la acción. Inténtalo de nuevo."
  ],
  "discover.checking": [
    "Checking the catalog…",
    "Consultando el catálogo…"
  ],
  "discover.noResults": [
    "No catalog results.",
    "El catálogo no devolvió resultados."
  ],
  "discover.previewError": [
    "This preview could not load its sample catalog.",
    "Esta vista de prueba no pudo cargar el catálogo de muestra."
  ],
  "discover.retry": [
    "Retry",
    "Reintentar"
  ],
  "discover.fromLibrary": [
    "From your library",
    "De tu biblioteca"
  ],
  "discover.viewLibrary": [
    "View library",
    "Ver biblioteca"
  ],
  "discover.localError": [
    "Could not open the local library either.",
    "Tampoco se pudo abrir la biblioteca local."
  ],
  "discover.localEmpty": [
    "Your library has no albums yet.",
    "Todavía no tienes álbumes en tu biblioteca."
  ],
  "discover.openLibrary": [
    "Open library",
    "Abrir biblioteca"
  ],
  "discover.viewDownloads": [
    "View downloads",
    "Ver descargas"
  ],
  "discover.preview": [
    "Sample catalog",
    "Catálogo de muestra"
  ],
  "discover.charts": [
    "Catalog charts",
    "Listas del catálogo"
  ],
  "discover.sampleNotice": [
    "· Sample data for this preview",
    "· Datos sintéticos para esta prueba"
  ],
  "discover.matchError": [
    "Could not check which items are already in your library.",
    "No se pudo comprobar qué elementos ya están en tu biblioteca."
  ],
  "discover.sampleTracks": [
    "Sample tracks",
    "Canciones de muestra"
  ],
  "discover.topTracks": [
    "Top tracks",
    "Lo más escuchado"
  ],
  "discover.inLibrary": [
    "In library",
    "En biblioteca"
  ],
  "discover.queued": [
    "Queued",
    "En cola"
  ],
  "discover.requested": [
    "Requested",
    "Solicitada"
  ],
  "discover.queuing": [
    "Adding to queue…",
    "Encolando…"
  ],
  "discover.sending": [
    "Sending…",
    "Enviando…"
  ],
  "discover.download": [
    "Download",
    "Descargar"
  ],
  "discover.request": [
    "Request",
    "Solicitar"
  ],
  "discover.sampleAlbums": [
    "Sample albums",
    "Álbumes de muestra"
  ],
  "discover.topAlbums": [
    "Popular albums",
    "Álbumes populares"
  ],
  "discover.sampleArtists": [
    "Sample artists",
    "Artistas de muestra"
  ],
  "discover.topArtists": [
    "Trending artists",
    "Artistas del momento"
  ],
  "discover.queuedNamed": [
    "“{title}” is in the download queue.",
    "«{title}» está en la cola de adquisición."
  ],
  "library.heading": [
    "Library",
    "Biblioteca"
  ],
  "library.allArtists": [
    "All artists",
    "Todos los artistas"
  ],
  "library.allGenres": [
    "All genres",
    "Todos los géneros"
  ],
  "library.allYears": [
    "All years",
    "Todos los años"
  ],
  "library.artists": [
    "Artists",
    "Artistas"
  ],
  "library.albums": [
    "Albums",
    "Álbumes"
  ],
  "library.songs": [
    "Songs",
    "Canciones"
  ],
  "library.artist": [
    "Artist",
    "Artista"
  ],
  "library.title": [
    "Title",
    "Título"
  ],
  "library.year": [
    "Year",
    "Año"
  ],
  "library.tracks": [
    "Tracks",
    "Pistas"
  ],
  "library.album": [
    "Album",
    "Álbum"
  ],
  "library.recent": [
    "Recent",
    "Recientes"
  ],
  "library.duration": [
    "Duration",
    "Duración"
  ],
  "library.genre": [
    "Genre",
    "Género"
  ],
  "library.loadError": [
    "Could not load the library.",
    "No se pudo cargar la biblioteca."
  ],
  "library.filterError": [
    "Could not load filters.",
    "No se pudieron cargar los filtros."
  ],
  "library.removeError": [
    "Could not remove the tracks.",
    "No se pudieron quitar las pistas."
  ],
  "library.scanStartError": [
    "Could not start the scan.",
    "No se pudo iniciar el escaneo."
  ],
  "library.searchError": [
    "Search failed.",
    "La búsqueda falló."
  ],
  "library.counts": [
    "Library totals",
    "Cifras de la biblioteca"
  ],
  "library.scanFailed": [
    "Scan did not finish",
    "El escaneo no terminó"
  ],
  "library.updated": [
    "Library updated",
    "Biblioteca actualizada"
  ],
  "library.upToDate": [
    "Library up to date",
    "Biblioteca al día"
  ],
  "library.scanDetails": [
    "View the last scan details",
    "Ver detalle del último escaneo"
  ],
  "library.lastScan": [
    "Last scan",
    "Último escaneo"
  ],
  "library.scan": [
    "Scan library",
    "Escanear biblioteca"
  ],
  "library.unknown": [
    "Unknown error",
    "Error desconocido"
  ],
  "library.retry": [
    "Retry",
    "Reintentar"
  ],
  "library.organize": [
    "Search and organize the library",
    "Buscar y organizar la biblioteca"
  ],
  "library.view": [
    "Library view",
    "Vista de biblioteca"
  ],
  "library.localSearch": [
    "Search my library",
    "Búsqueda en mi biblioteca"
  ],
  "library.localHint": [
    "Search my library…",
    "Buscar en mi biblioteca…"
  ],
  "library.localSubmit": [
    "Search my library",
    "Buscar en mi biblioteca"
  ],
  "library.clearSearch": [
    "Clear local search",
    "Limpiar búsqueda local"
  ],
  "library.sort": [
    "Sort",
    "Orden"
  ],
  "library.filters": [
    "Filters",
    "Filtros"
  ],
  "library.cancelSelect": [
    "Cancel selection",
    "Cancelar selección"
  ],
  "library.select": [
    "Select",
    "Seleccionar"
  ],
  "library.inMyLibrary": [
    "In my library",
    "En mi biblioteca"
  ],
  "library.alsoCatalog": [
    "Also search the catalog",
    "Buscar también en el catálogo"
  ],
  "library.tryAgain": [
    "Try another title, artist or album name.",
    "Prueba con otro título, artista o nombre de álbum."
  ],
  "library.empty": [
    "Your library is empty.",
    "Tu biblioteca está vacía."
  ],
  "library.content": [
    "Library content",
    "Contenido de la biblioteca"
  ],
  "library.clearAll": [
    "Clear all",
    "Limpiar todo"
  ],
  "library.filtersGroup": [
    "Library filters",
    "Filtros de la biblioteca"
  ],
  "library.refresh": [
    "Updating library…",
    "Actualizando biblioteca…"
  ],
  "library.selectionActions": [
    "Selection actions",
    "Acciones de selección"
  ],
  "library.addQueue": [
    "Add to queue",
    "Añadir a la cola"
  ],
  "library.favorite": [
    "Add to favorites",
    "Añadir a favoritos"
  ],
  "library.removeLibrary": [
    "Remove from library",
    "Quitar de la biblioteca"
  ],
  "library.deleteDisk": [
    "Delete from disk",
    "Eliminar del disco"
  ],
  "library.cancel": [
    "Cancel",
    "Cancelar"
  ],
  "library.noArtists": [
    "Your library has no artists yet.",
    "Todavía no hay artistas en tu biblioteca."
  ],
  "library.noAlbums": [
    "No albums match this artist or these filters.",
    "No hay álbumes para este artista o estos filtros."
  ],
  "library.noSongs": [
    "No songs match this artist or these filters.",
    "No hay canciones para este artista o estos filtros."
  ],
  "library.songLimit": [
    "Showing the first 300 tracks. Refine the filters to see the rest.",
    "Mostrando las primeras 300 pistas; afina los filtros para ver el resto."
  ],
  "library.addedOne": [
    "{count} new",
    "{count} nueva"
  ],
  "library.addedMany": [
    "{count} new",
    "{count} nuevas"
  ],
  "library.updatedOne": [
    "{count} updated",
    "{count} actualizada"
  ],
  "library.updatedMany": [
    "{count} updated",
    "{count} actualizadas"
  ],
  "library.missingOne": [
    "{count} missing",
    "{count} ausente"
  ],
  "library.missingMany": [
    "{count} missing",
    "{count} ausentes"
  ],
  "library.foundOne": [
    "{count} track found",
    "{count} pista encontrada"
  ],
  "library.foundMany": [
    "{count} tracks found",
    "{count} pistas encontradas"
  ],
  "library.addedDetailOne": [
    "{count} new track",
    "{count} pista nueva"
  ],
  "library.addedDetailMany": [
    "{count} new tracks",
    "{count} pistas nuevas"
  ],
  "library.updatedDetailOne": [
    "{count} updated track",
    "{count} pista actualizada"
  ],
  "library.updatedDetailMany": [
    "{count} updated tracks",
    "{count} pistas actualizadas"
  ],
  "library.missingDetailOne": [
    "{count} missing track",
    "{count} pista ausente"
  ],
  "library.missingDetailMany": [
    "{count} missing tracks",
    "{count} pistas ausentes"
  ],
  "library.unchangedOne": [
    "{count} unchanged track",
    "{count} pista sin cambios"
  ],
  "library.unchangedMany": [
    "{count} unchanged tracks",
    "{count} pistas sin cambios"
  ],
  "library.albumCountOne": [
    "{count} album",
    "{count} álbum"
  ],
  "library.albumCountMany": [
    "{count} albums",
    "{count} álbumes"
  ],
  "library.trackCountOne": [
    "{count} track",
    "{count} pista"
  ],
  "library.trackCountMany": [
    "{count} tracks",
    "{count} pistas"
  ],
  "library.artistCountOne": [
    "{count} artist",
    "{count} artista"
  ],
  "library.artistCountMany": [
    "{count} artists",
    "{count} artistas"
  ],
  "library.scanning": [
    "Scanning",
    "Escaneando"
  ],
  "library.noResults": [
    "No results for “{query}”",
    "Sin resultados para «{query}»"
  ],
  "library.selected": [
    "{count} selected",
    "{count} seleccionadas"
  ],
  "library.openArtist": [
    "View artist {name}",
    "Ver artista {name}"
  ],
  "library.cover": [
    "Cover: {name}",
    "Carátula: {name}"
  ],
  "library.emptyHelp": [
    "Choose the music folders in Server Administration. Copy your files there, then select “Scan library”. This browser does not upload files.",
    "Las carpetas de música del servidor se eligen en Administración del servidor. Copia tus archivos allí y pulsa «Escanear biblioteca». No se suben archivos desde este navegador."
  ],
  "collection.heading": [
    "Collection",
    "Colección"
  ],
  "collection.tabs": [
    "Collection views",
    "Secciones de la colección"
  ],
  "collection.organize": [
    "Organize collection",
    "Organizar la colección"
  ],
  "collection.lists": [
    "Playlists",
    "Listas"
  ],
  "collection.favorites": [
    "Favorites",
    "Favoritos"
  ],
  "collection.history": [
    "History",
    "Historial"
  ],
  "collection.newList": [
    "New playlist",
    "Nueva lista"
  ],
  "collection.newHelp": [
    "Give it a name, then add tracks.",
    "Ponle un nombre; podrás añadir pistas justo después."
  ],
  "collection.name": [
    "Name",
    "Nombre"
  ],
  "collection.desc": [
    "Description",
    "Descripción"
  ],
  "collection.optional": [
    "(optional)",
    "(opcional)"
  ],
  "collection.nameExample": [
    "e.g. Sunday favorites",
    "p. ej. Favoritas de domingo"
  ],
  "collection.descExample": [
    "What it's for…",
    "Para qué momento es…"
  ],
  "collection.search": [
    "Find tracks",
    "Buscar pistas"
  ],
  "collection.searchHint": [
    "Title, artist or album…",
    "Título, artista o álbum…"
  ],
  "collection.searchTrack": [
    "Find a track…",
    "Buscar una pista…"
  ],
  "collection.searchEmpty": [
    "No tracks match that search.",
    "Sin pistas para esa búsqueda."
  ],
  "collection.searchHelp": [
    "Enter a title, artist or album to see results.",
    "Escribe un título, artista o álbum para ver resultados."
  ],
  "collection.add": [
    "Add",
    "Añadir"
  ],
  "collection.close": [
    "Close",
    "Cerrar"
  ],
  "collection.cancel": [
    "Cancel",
    "Cancelar"
  ],
  "collection.create": [
    "Create playlist",
    "Crear lista"
  ],
  "collection.loadError": [
    "Could not load Collection",
    "No se pudo cargar Colección"
  ],
  "collection.retry": [
    "Retry",
    "Reintentar"
  ],
  "collection.emptyLabel": [
    "No playlists",
    "Listas vacías"
  ],
  "collection.empty": [
    "You have no playlists yet",
    "Aún no tienes listas"
  ],
  "collection.emptyHelp": [
    "Create a playlist to keep tracks together.",
    "Crea una lista para guardar pistas juntas."
  ],
  "collection.inventory": [
    "Your playlists",
    "Tus listas"
  ],
  "collection.save": [
    "Save",
    "Guardar"
  ],
  "collection.play": [
    "Play",
    "Reproducir"
  ],
  "collection.addTracks": [
    "Add tracks",
    "Añadir pistas"
  ],
  "collection.actions": [
    "Playlist actions",
    "Acciones de la lista"
  ],
  "collection.more": [
    "More playlist actions",
    "Más acciones de la lista"
  ],
  "collection.edit": [
    "Edit playlist",
    "Editar lista"
  ],
  "collection.export": [
    "Export M3U",
    "Exportar M3U"
  ],
  "collection.delete": [
    "Delete playlist",
    "Borrar lista"
  ],
  "collection.noTracks": [
    "This playlist has no tracks yet.",
    "Todavía no hay pistas en esta lista."
  ],
  "collection.pick": [
    "Select a playlist to see its tracks.",
    "Selecciona una lista para ver sus pistas."
  ],
  "collection.noFavorites": [
    "No favorites yet. Mark a track below to get started.",
    "No tienes favoritos todavía. Marca una pista abajo para empezar."
  ],
  "collection.tracks": [
    "Tracks",
    "Pistas"
  ],
  "collection.albums": [
    "Albums",
    "Álbumes"
  ],
  "collection.artists": [
    "Artists",
    "Artistas"
  ],
  "collection.removeFavorite": [
    "Remove from favorites",
    "Quitar favorito"
  ],
  "collection.favoriteTracks": [
    "Favorite tracks",
    "Marcar pistas como favoritas"
  ],
  "collection.clearHistory": [
    "Clear history",
    "Vaciar historial"
  ],
  "collection.clearing": [
    "Clearing…",
    "Vaciando…"
  ],
  "collection.historyHelp": [
    "Recently played tracks on this server and when each started.",
    "Las últimas pistas que han sonado en este servidor, con la hora de inicio."
  ],
  "collection.historyEmpty": [
    "No plays recorded yet.",
    "Todavía no hay reproducciones registradas."
  ],
  "collection.load": [
    "Could not load your collection.",
    "No se pudo cargar tu colección."
  ],
  "collection.refresh": [
    "Could not refresh this section.",
    "No se pudo actualizar la sección."
  ],
  "collection.openError": [
    "Could not open the playlist.",
    "No se pudo abrir la playlist."
  ],
  "collection.nameMissing": [
    "Enter a playlist name.",
    "Escribe un nombre para la lista."
  ],
  "collection.createError": [
    "Could not create the playlist.",
    "No se pudo crear la playlist."
  ],
  "collection.nameEmpty": [
    "The playlist name cannot be empty.",
    "El nombre de la playlist no puede estar vacío."
  ],
  "collection.updated": [
    "Playlist updated.",
    "Playlist actualizada."
  ],
  "collection.saveError": [
    "Could not save the playlist.",
    "No se pudo guardar la playlist."
  ],
  "collection.deletePrompt": [
    "Delete playlist",
    "Borrar playlist"
  ],
  "collection.deleteError": [
    "Could not delete the playlist.",
    "No se pudo borrar la playlist."
  ],
  "collection.searchError": [
    "Search failed.",
    "La búsqueda falló."
  ],
  "collection.trackAdded": [
    "Track added to the playlist.",
    "Pista añadida a la playlist."
  ],
  "collection.trackAddError": [
    "Could not add the track.",
    "No se pudo añadir la pista."
  ],
  "collection.trackRemoved": [
    "Track removed from the playlist.",
    "Pista quitada de la playlist."
  ],
  "collection.trackRemoveError": [
    "Could not remove the track.",
    "No se pudo quitar la pista."
  ],
  "collection.orderSaved": [
    "Playlist order saved.",
    "Orden de la playlist guardado."
  ],
  "collection.orderError": [
    "Could not save the playlist order.",
    "No se pudo guardar el orden de la playlist."
  ],
  "collection.historyConfirm": [
    "Clear all listening history? This cannot be undone.",
    "¿Vaciar todo el historial de escucha? No se puede deshacer."
  ],
  "collection.historyError": [
    "Could not clear the history.",
    "No se pudo vaciar el historial."
  ],
  "collection.favoriteError": [
    "Could not update the favorite.",
    "No se pudo actualizar el favorito."
  ],
  "collection.albumFavoriteError": [
    "Could not remove the album from favorites.",
    "No se pudo quitar el álbum de favoritos."
  ],
  "collection.artistFavoriteError": [
    "Could not remove the artist from favorites.",
    "No se pudo quitar el artista de favoritos."
  ],
  "collection.countOne": [
    "{count} playlist",
    "{count} lista"
  ],
  "collection.countMany": [
    "{count} playlists",
    "{count} listas"
  ],
  "collection.deleteNamed": [
    "Delete “{name}”? Its tracks will stay in your library.",
    "¿Borrar la playlist «{name}»? Las pistas seguirán en tu biblioteca."
  ],
  "collection.addHelp": [
    "Find tracks in your library and add them to “{name}”.",
    "Busca en tu biblioteca y añade a «{name}»."
  ],
  "collection.playTrack": [
    "Play {title} — {artist}",
    "Reproducir {title} — {artist}"
  ],
  "collection.up": [
    "Move {title} up in the playlist",
    "Subir {title} en la playlist"
  ],
  "collection.down": [
    "Move {title} down in the playlist",
    "Bajar {title} en la playlist"
  ],
  "collection.remove": [
    "Remove {title} from the playlist",
    "Quitar {title} de la playlist"
  ],
  "collection.unfavoriteName": [
    "Remove {name} from favorites",
    "Quitar {name} de favoritos"
  ],
  "shared.dialog": [
    "Close dialog",
    "Cerrar diálogo"
  ],
  "shared.close": [
    "Close",
    "Cerrar"
  ],
  "shared.next": [
    "Play next",
    "Reproducir siguiente"
  ],
  "shared.album": [
    "View album",
    "Ver álbum"
  ],
  "shared.artist": [
    "View artist",
    "Ver artista"
  ],
  "shared.playlist": [
    "Add to playlist",
    "Añadir a playlist"
  ],
  "shared.editMetadata": [
    "Edit metadata",
    "Editar metadatos"
  ],
  "shared.editLyrics": [
    "Edit lyrics",
    "Editar letra"
  ],
  "shared.rescan": [
    "Reload file metadata",
    "Releer del archivo"
  ],
  "shared.remove": [
    "Remove",
    "Quitar"
  ],
  "shared.delete": [
    "Delete",
    "Eliminar"
  ],
  "shared.search": [
    "Search…",
    "Buscar…"
  ],
  "shared.clearFilter": [
    "Clear filter",
    "Limpiar filtro"
  ],
  "shared.selectTrack": [
    "Select {title}",
    "Seleccionar {title}"
  ],
  "shared.albumDetails": [
    "View album {title} by {artist}",
    "Ver álbum {title} de {artist}"
  ],
  "shared.actions": [
    "Actions for {title}",
    "Acciones de {title}"
  ],
  "shared.facetSearch": [
    "Search {name}",
    "Buscar en {name}"
  ],
  "shared.facetClear": [
    "Clear {name} filter",
    "Limpiar filtro de {name}"
  ],
  "shared.deleteAlbum": [
    "Delete “{title}” from disk? All its files will be deleted.",
    "¿Eliminar «{title}» del disco? Se borrarán todos sus archivos."
  ],
  "shared.removeAlbum": [
    "Remove “{title}” from the library? Its files will be kept.",
    "¿Quitar «{title}» de la biblioteca? Los archivos se conservan."
  ],
  "shared.deleteTrack": [
    "Delete “{title}” from disk? This cannot be undone.",
    "¿Eliminar «{title}» del disco? No se podrá recuperar."
  ],
  "shared.removeTrack": [
    "Remove “{title}” from the library? Its file will be kept.",
    "¿Quitar «{title}» de la biblioteca? El archivo se conserva."
  ],
  "shared.songOne": [
    "{count} song",
    "{count} canción"
  ],
  "shared.songMany": [
    "{count} songs",
    "{count} canciones"
  ],
  "shared.releaseOne": [
    "{count} release",
    "{count} lanzamiento"
  ],
  "shared.releaseMany": [
    "{count} releases",
    "{count} lanzamientos"
  ],
  "library.confirmDisk": [
    "Delete {count} tracks from disk? This cannot be undone.",
    "¿Eliminar {count} pistas del disco? No se podrá recuperar."
  ],
  "library.confirmRemove": [
    "Remove {count} tracks from the library? Their files will be kept.",
    "¿Quitar {count} pistas de la biblioteca? Los archivos se conservan."
  ],
  "library.activeOne": [
    "{count} active filter",
    "{count} filtro activo"
  ],
  "library.activeMany": [
    "{count} active filters",
    "{count} filtros activos"
  ],
  "tokens.revokePrompt": [
    "Revoke this token? Clients using it will no longer be able to sign in.",
    "¿Revocar este token? Los clientes que lo usen dejarán de autenticarse."
  ],
  "account.deletePrompt": [
    "Delete “{user}”? This ends their sessions and revokes their tokens. Library audio will not be deleted.",
    "Se eliminará la cuenta de «{user}». Se cerrarán sus sesiones y se revocarán sus tokens. El audio de la biblioteca no se elimina."
  ],
  "session.closePromptDate": [
    "Session {id}, started at {date}, will be signed out. Your current session will remain open.",
    "Se cerrará la sesión {id}, iniciada el {date}. Esta sesión permanecerá abierta."
  ],
  "session.closePrompt": [
    "Session {id} will be signed out. Your current session will remain open.",
    "Se cerrará la sesión {id}. Esta sesión permanecerá abierta."
  ],
  "confirmHost.cancel": [
    "Cancel",
    "Cancelar"
  ],
  "confirmHost.confirm": [
    "Confirm",
    "Confirmar"
  ],
  "lyricsEditorDialog.edit": [
    "Edit lyrics",
    "Editar letra"
  ],
  "lyricsEditorDialog.close": [
    "Close",
    "Cerrar"
  ],
  "lyricsEditorDialog.load": [
    "Could not load lyrics.",
    "No se pudo cargar la letra."
  ],
  "lyricsEditorDialog.noneFound": [
    "No other lyrics found for this track.",
    "No se encontraron otras letras para esta pista."
  ],
  "lyricsEditorDialog.searchError": [
    "Could not look up lyrics.",
    "No se pudieron buscar letras."
  ],
  "lyricsEditorDialog.saved": [
    "Lyrics saved.",
    "Letra guardada."
  ],
  "lyricsEditorDialog.saveChoiceError": [
    "Could not save the selected lyrics.",
    "No se pudo guardar la letra elegida."
  ],
  "lyricsEditorDialog.missing": [
    "Enter lyrics before saving.",
    "Escribe la letra antes de guardar."
  ],
  "lyricsEditorDialog.saveError": [
    "Could not save lyrics.",
    "No se pudo guardar la letra."
  ],
  "lyricsEditorDialog.restored": [
    "Automatic lyrics restored.",
    "Letra automática restaurada."
  ],
  "lyricsEditorDialog.restoreError": [
    "Could not restore automatic lyrics.",
    "No se pudo volver a la letra automática."
  ],
  "lyricsEditorDialog.find": [
    "Find other lyrics",
    "Buscar otra letra"
  ],
  "lyricsEditorDialog.write": [
    "Write your own lyrics",
    "Escribir letra propia"
  ],
  "lyricsEditorDialog.custom": [
    "Custom",
    "Personalizada"
  ],
  "lyricsEditorDialog.automatic": [
    "Restore automatic lyrics",
    "Volver a la automática"
  ],
  "lyricsEditorDialog.placeholder": [
    "Paste or type lyrics…",
    "Pega o escribe la letra…"
  ],
  "lyricsEditorDialog.save": [
    "Save lyrics",
    "Guardar letra"
  ],
  "lyricsEditorDialog.cancel": [
    "Cancel",
    "Cancelar"
  ],
  "lyricsEditorDialog.choose": [
    "Use these lyrics",
    "Usar esta"
  ],
  "playlistPickerDialog.loadError": [
    "Could not load playlists.",
    "No se pudieron cargar las listas."
  ],
  "playlistPickerDialog.addError": [
    "Could not add to the playlist.",
    "No se pudo añadir a la lista."
  ],
  "playlistPickerDialog.nameMissing": [
    "Enter a playlist name.",
    "Escribe un nombre para la lista."
  ],
  "playlistPickerDialog.createError": [
    "Could not create the playlist.",
    "No se pudo crear la lista."
  ],
  "playlistPickerDialog.add": [
    "Add to playlist",
    "Añadir a playlist"
  ],
  "playlistPickerDialog.close": [
    "Close",
    "Cerrar"
  ],
  "playlistPickerDialog.empty": [
    "No playlists yet. Create one to add this track.",
    "Todavía no hay playlists. Crea una y se añadirá esta pista."
  ],
  "playlistPickerDialog.new": [
    "New playlist…",
    "Nueva playlist…"
  ],
  "trackEditDialog.missing": [
    "The title cannot be empty.",
    "El título no puede estar vacío."
  ],
  "trackEditDialog.saveError": [
    "Could not save changes.",
    "No se pudieron guardar los cambios."
  ],
  "trackEditDialog.edit": [
    "Edit metadata",
    "Editar metadatos"
  ],
  "trackEditDialog.close": [
    "Close",
    "Cerrar"
  ],
  "trackEditDialog.help": [
    "Changes are saved to the library and kept when rescanning.",
    "Los cambios se guardan en la biblioteca y se respetan al volver a escanear."
  ],
  "trackEditDialog.cancel": [
    "Cancel",
    "Cancelar"
  ],
  "trackEditDialog.save": [
    "Save",
    "Guardar"
  ],
  "trackEditDialog.title": [
    "Title",
    "Título"
  ],
  "trackEditDialog.artist": [
    "Artist",
    "Artista"
  ],
  "trackEditDialog.album": [
    "Album",
    "Álbum"
  ],
  "trackEditDialog.albumArtist": [
    "Album artist",
    "Artista del álbum"
  ],
  "trackEditDialog.year": [
    "Year",
    "Año"
  ],
  "trackEditDialog.genre": [
    "Genre",
    "Género"
  ],
  "trackEditDialog.track": [
    "Track",
    "Pista"
  ],
  "trackEditDialog.disc": [
    "Disc",
    "Disco"
  ],
  "home.shortcutSearch": [
    "Search",
    "Buscar"
  ],
  "detail.missingArtist": [
    "This artist is not in the catalog.",
    "El artista no existe en el catálogo."
  ],
  "detail.artistError": [
    "Could not load the artist. Try again.",
    "No se pudo consultar la ficha del artista. Inténtalo de nuevo."
  ],
  "detail.artistLoading": [
    "Loading the artist…",
    "Cargando la ficha del artista…"
  ],
  "detail.artistNoPage": [
    "Could not open this page.",
    "No se pudo abrir la ficha."
  ],
  "detail.exploreArtist": [
    "Explore · Artist",
    "Explorar · Artista"
  ],
  "detail.deezerDisco": [
    "Discography: Deezer",
    "Discografía: Deezer"
  ],
  "detail.musicbrainzDisco": [
    "Discography: MusicBrainz",
    "Discografía: MusicBrainz"
  ],
  "detail.matched": [
    " (matched by name)",
    " (coincidencia por nombre)"
  ],
  "detail.musicbrainzLoading": [
    "Looking up the discography in MusicBrainz…",
    "Consultando la discografía en MusicBrainz…"
  ],
  "detail.musicbrainzError": [
    "Could not complete the MusicBrainz lookup. Showing Deezer data instead.",
    "No se pudo completar la discografía en MusicBrainz. Se mantienen los datos de Deezer."
  ],
  "detail.discoError": [
    "The artist is available, but their discography did not load.",
    "La ficha está disponible, pero no se pudo cargar su discografía."
  ],
  "detail.deezerLoading": [
    "Loading albums and tracks from Deezer…",
    "Cargando álbumes y canciones de Deezer…"
  ],
  "detail.deezerError": [
    "Could not load albums and tracks from Deezer.",
    "No se pudieron cargar los álbumes y canciones de Deezer."
  ],
  "detail.popular": [
    "Popular tracks",
    "Populares"
  ],
  "detail.noReleases": [
    "This artist has no releases listed in the catalog.",
    "Este artista no tiene lanzamientos listados en el catálogo."
  ],
  "detail.noDiscography": [
    "There is no discography available on Deezer.",
    "No hay discografía disponible en Deezer."
  ],
  "detail.soundtracks": [
    "Soundtracks",
    "Bandas sonoras"
  ],
  "detail.otherReleases": [
    "Other releases",
    "Otros lanzamientos"
  ],
  "detail.less": [
    "Show less",
    "Mostrar menos"
  ],
  "detail.albumNoPage": [
    "Could not open this release.",
    "No se pudo abrir el lanzamiento."
  ],
  "detail.onMusicBrainz": [
    "View on MusicBrainz",
    "Ver en MusicBrainz"
  ],
  "detail.onDeezer": [
    "View on Deezer",
    "Ver en Deezer"
  ],
  "detail.edition": [
    "Edition",
    "Edición"
  ],
  "detail.label": [
    "Label",
    "Sello"
  ],
  "detail.genres": [
    "Genres",
    "Géneros"
  ],
  "detail.missingRelease": [
    "This release is not in the catalog.",
    "El lanzamiento no existe en el catálogo."
  ],
  "detail.editionError": [
    "Could not load this edition.",
    "No se pudo cargar la edición."
  ],
  "detail.soundtrack": [
    "Soundtrack",
    "Banda sonora"
  ],
  "detail.tracksQueued": [
    "All tracks were already in the queue.",
    "Todas las pistas ya estaban en la cola."
  ],
  "detail.tracksRequested": [
    "You already requested these tracks.",
    "Ya habías solicitado estas pistas."
  ],
  "detail.previewError": [
    "Could not play the preview.",
    "No se pudo reproducir la muestra."
  ],
  "detail.downloadRelease": [
    "Download release",
    "Descargar lanzamiento"
  ],
  "detail.requestRelease": [
    "Request release",
    "Solicitar lanzamiento"
  ],
  "detail.release": [
    "Release",
    "Lanzamiento"
  ],
  "detail.noDate": [
    "No date",
    "Sin fecha"
  ],
  "detail.downloadAlbum": [
    "Download album",
    "Descargar álbum"
  ],
  "detail.requestAlbum": [
    "Request album",
    "Solicitar álbum"
  ],
  "detail.explicit": [
    "Explicit",
    "Explícita"
  ],
  "detail.stopPreview": [
    "Stop preview",
    "Parar muestra"
  ],
  "detail.playPreview": [
    "Play 30-second preview",
    "Escuchar muestra de 30 s"
  ],
  "detail.breadcrumb": [
    "Breadcrumb",
    "Ruta"
  ],
  "detail.backSearch": [
    "Back to search",
    "Volver al buscador"
  ],
  "detail.backLibrary": [
    "Back to library",
    "Volver a la biblioteca"
  ],
  "detail.archiveArtist": [
    "Archive · Artist",
    "Archivo · Artista"
  ],
  "detail.localDisco": [
    "Local discography",
    "Discografía local"
  ],
  "detail.allTracks": [
    "Tracks by this artist",
    "Todo lo que suena"
  ],
  "detail.noStandalone": [
    "No standalone tracks by this artist.",
    "No hay pistas sueltas que mostrar de este artista."
  ],
  "detail.artistRemoved": [
    "This artist is no longer in your library.",
    "Este artista ya no está en tu biblioteca."
  ],
  "detail.artistLoadError": [
    "Could not load this artist.",
    "No se pudo cargar el artista."
  ],
  "detail.favoriteLoadError": ["Could not load favorites.", "No se pudieron cargar los favoritos."],
  "detail.favoriteError": [
    "Could not update the favorite.",
    "No se pudo actualizar el favorito."
  ],
  "detail.favorited": [
    "In favorites",
    "En favoritos"
  ],
  "detail.playAll": [
    "Play all",
    "Reproducir todo"
  ],
  "detail.playlist": [
    "Playlist",
    "Lista de reproducción"
  ],
  "detail.albumMissing": [
    "This album does not exist.",
    "Este álbum no existe."
  ],
  "detail.albumRemoved": [
    "This album is no longer in the library.",
    "Este álbum ya no está en la biblioteca."
  ],
  "detail.albumLoadError": [
    "Could not load this album.",
    "No se pudo cargar el álbum."
  ],
  "detail.artistMore": [
    "More artist actions",
    "Más acciones del artista"
  ],
  "detail.albumMore": [
    "More album actions",
    "Más acciones del álbum"
  ],
  "detail.badPage": [
    "Something went wrong.",
    "Algo no ha ido bien."
  ],
  "detail.pageHelp": [
    "This page is unavailable. Go back to Home and try again.",
    "La página no está disponible. Vuelve al inicio y prueba de nuevo."
  ],
  "detail.backHome": [
    "Back to Home",
    "Volver al inicio"
  ],
  "detail.releasesOne": [
    "{count} edition",
    "{count} edición"
  ],
  "detail.releasesMany": [
    "{count} editions",
    "{count} ediciones"
  ],
  "detail.albumQueued": [
    "Album queued: {count}.",
    "Álbum en cola: {count}."
  ],
  "detail.releaseQueued": [
    "Release queued: {count}.",
    "Lanzamiento en cola: {count}."
  ],
  "detail.queuedTrackOne": [
    "{count} track added",
    "{count} pista añadida"
  ],
  "detail.queuedTrackMany": [
    "{count} tracks added",
    "{count} pistas añadidas"
  ],
  "detail.queuedTrackError": [
    "Could not add “{title}”. The request was stopped.",
    "No se pudo añadir «{title}». Se detuvo la petición."
  ],
  "detail.deleteFiles": [
    "Delete “{title}” from disk? {count} files will be deleted and cannot be recovered.",
    "¿Eliminar «{title}» del disco? Se borrarán {count} archivos y no se podrán recuperar."
  ],
  "detail.removeFiles": [
    "Remove “{title}” from the library? Its files will be kept and excluded from future scans.",
    "¿Quitar «{title}» de la biblioteca? Los archivos se conservan y no volverán a aparecer al escanear."
  ]
} as const;
export type MessageKey = keyof typeof messages;
