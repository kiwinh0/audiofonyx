export const messagesPasskeys = {
	'passkeys.title': ['Passkeys', 'Claves de acceso'],
	'passkeys.description': [
		'Sign in with a passkey saved on your device or in your password manager. Your password still works. If you use two-step verification, you’ll still need its code. A passkey only works at the address where you added it.',
		'Entra con una clave guardada en tu dispositivo o gestor de contraseñas. Tu contraseña sigue sirviendo y, si usas la verificación en dos pasos, aún se te pedirá su código. Cada clave solo sirve en la dirección donde la añadiste.'
	],
	'passkeys.added': ['Passkey added.', 'Clave de acceso añadida.'],
	'passkeys.removed': ['Passkey removed.', 'Clave de acceso eliminada.'],
	'passkeys.addedOn': ['Added {date}', 'Añadida el {date}'],
	'passkeys.lastUsed': ['Last used: {date}', 'Último uso: {date}'],
	'passkeys.remove': ['Remove', 'Eliminar'],
	'passkeys.removeNamed': ['Remove {label}', 'Eliminar {label}'],
	'passkeys.empty': [
		'You don’t have any passkeys yet.',
		'Todavía no tienes ninguna clave de acceso.'
	],
	'passkeys.loading': ['Loading passkeys…', 'Cargando claves…'],
	'passkeys.name': ['Passkey name', 'Nombre de la clave'],
	'passkeys.nameExample': ['For example, personal laptop', 'Por ejemplo, portátil personal'],
	'passkeys.confirmRemove': [
		'Stop using “{label}” to sign in to Audiofonyx?',
		'¿Dejar de usar «{label}» para entrar en Audiofonyx?'
	],
	'passkeys.currentPassword': ['Current password', 'Contraseña actual'],
	'passkeys.save': ['Save passkey', 'Guardar clave'],
	'passkeys.removeConfirmButton': ['Confirm removal', 'Confirmar eliminación'],
	'passkeys.cancel': ['Cancel', 'Cancelar'],
	'passkeys.add': ['Add passkey', 'Añadir clave de acceso'],
	'passkeys.error.generic': [
		'Couldn’t complete the operation.',
		'No se pudo completar la operación.'
	],
	'passkeys.error.browser': [
		'The browser didn’t complete this step. Check that you have a passkey available, then try again.',
		'El navegador no completó este paso. Comprueba que tienes una clave disponible y vuelve a intentarlo.'
	],
	'passkeys.error.notSaved': ['No passkey was saved.', 'No se guardó ninguna clave.'],
	'passkeys.error.notSelected': ['No passkey was selected.', 'No se seleccionó ninguna clave.'],
	'passkeys.error.request': [
		'The request was invalid. Try again.',
		'La solicitud no es válida. Vuelve a intentarlo.'
	],
	'passkeys.error.wait': ['Try again in a moment.', 'Inténtalo de nuevo más tarde.'],
	'passkeys.error.expired': [
		'Start the passkey operation again.',
		'Inicia de nuevo la operación con la clave de acceso.'
	],
	'passkeys.error.origin': [
		'To use passkeys, open Audiofonyx at an https:// address with a domain name, in an up-to-date browser.',
		'Para usar claves de acceso, abre Audiofonyx en una dirección https:// con nombre de dominio y en un navegador actualizado.'
	],
	'passkeys.error.signIn': [
		'Sign in through the browser to manage your passkeys.',
		'Inicia sesión en el navegador para gestionar tus claves de acceso.'
	],
	'passkeys.error.throttle': [
		'Too many attempts. Try again later.',
		'Demasiados intentos. Inténtalo de nuevo más tarde.'
	],
	'passkeys.error.invalidCredentials': [
		'The password or verification code was incorrect.',
		'La contraseña o el código de verificación no coinciden.'
	],
	'passkeys.error.name': [
		'Enter a name of up to 80 characters for this passkey.',
		'Escribe un nombre de hasta 80 caracteres para la clave.'
	],
	'passkeys.error.save': ['Couldn’t save the passkey.', 'No se pudo guardar la clave de acceso.'],
	'passkeys.error.limit': [
		'You’ve reached the passkey limit.',
		'Has alcanzado el límite de claves de acceso.'
	],
	'passkeys.error.notFound': ['Passkey not found.', 'No se encontró la clave de acceso.'],
	'passkeys.error.verify': [
		'Couldn’t verify the passkey.',
		'No se pudo verificar la clave de acceso.'
	]
} as const;
