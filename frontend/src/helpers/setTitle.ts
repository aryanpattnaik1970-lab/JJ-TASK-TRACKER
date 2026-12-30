export function setTitle(title : undefined | string) {
	document.title = (typeof title === 'undefined' || title === '')
		? 'JJ TaskFlow'
		: `${title} | JJ TaskFlow`
}
