export const avatarAccept = 'image/jpeg,image/png';
export const maxAvatarBytes = 2 * 1024 * 1024;

export function isAvatarFile(file: { type: string; size: number }): boolean {
	return (file.type === 'image/jpeg' || file.type === 'image/png') && file.size <= maxAvatarBytes;
}
