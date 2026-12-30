export function getProjectLogo(title?: string | null): string | null {
	if (!title) return null
	const key = title.toLowerCase().replace(/\s+/g, '')
	if (key.includes('educatesync') || key === 'educateerp' || key === 'edycatesync') {
		return '/images/educatesync-logo.jpg'
	}
	if (key.includes('jjsoftware')) {
		return '/images/jj-software-logo.jpg'
	}
	return null
}
