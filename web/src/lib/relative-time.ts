import type { Language } from './i18n.svelte.js';

const MINUTE = 60_000;
const DAY = 24 * 60 * MINUTE;

function midnight(time: number): number {
	const day = new Date(time);
	return new Date(day.getFullYear(), day.getMonth(), day.getDate()).getTime();
}

/** The day of a date in a few words: today, yesterday, 3 days ago, or the date after a week. */
export function dayLabel(value: string, language: Language, now = Date.now()): string {
	const time = new Date(value).getTime();
	if (!Number.isFinite(time)) return '';
	const days = Math.round((midnight(now) - midnight(time)) / DAY);
	if (days >= 0 && days < 7)
		return new Intl.RelativeTimeFormat(language, { numeric: 'auto' }).format(-days, 'day');
	const thisYear = new Date(time).getFullYear() === new Date(now).getFullYear();
	return new Intl.DateTimeFormat(language, {
		day: 'numeric',
		month: 'short',
		year: thisYear ? undefined : 'numeric'
	}).format(time);
}

/** A moment near today, past or to come, with its time: today, 3:00 or tomorrow, 3:00. */
export function momentLabel(value: string | number, language: Language, now = Date.now()): string {
	const time = new Date(value).getTime();
	if (!Number.isFinite(time)) return '';
	const tomorrow = Math.round((midnight(time) - midnight(now)) / DAY) === 1;
	const day = tomorrow
		? new Intl.RelativeTimeFormat(language, { numeric: 'auto' }).format(1, 'day')
		: dayLabel(new Date(time).toISOString(), language, now);
	const clock = new Intl.DateTimeFormat(language, { hour: 'numeric', minute: '2-digit' });
	return `${day}, ${clock.format(time)}`;
}

/** How much is left of the time between two moments, as a percentage. */
export function percentLeft(start: string, end: string, now = Date.now()): number {
	const from = new Date(start).getTime();
	const until = new Date(end).getTime();
	if (!(until > from)) return 0;
	return Math.min(100, Math.max(0, ((until - now) / (until - from)) * 100));
}

/** How long ago something happened: minutes and hours within the day, then as dayLabel. */
export function sinceLabel(value: string, language: Language, now = Date.now()): string {
	const elapsed = now - new Date(value).getTime();
	if (!(elapsed >= 0 && elapsed < DAY)) return dayLabel(value, language, now);
	const format = new Intl.RelativeTimeFormat(language, { numeric: 'auto', style: 'short' });
	const minutes = Math.floor(elapsed / MINUTE);
	return minutes < 60
		? format.format(-minutes, minutes === 0 ? 'second' : 'minute')
		: format.format(-Math.floor(minutes / 60), 'hour');
}

/** A length in hours and minutes, at least one minute. */
export function lengthLabel(ms: number, language: Language): string {
	const total = Math.max(1, Math.round(ms / MINUTE));
	const unit = (value: number, name: 'hour' | 'minute') =>
		new Intl.NumberFormat(language, { style: 'unit', unit: name, unitDisplay: 'short' }).format(
			value
		);
	const hours = Math.floor(total / 60);
	const minutes = total % 60;
	if (hours === 0) return unit(minutes, 'minute');
	return minutes === 0 ? unit(hours, 'hour') : `${unit(hours, 'hour')} ${unit(minutes, 'minute')}`;
}

/** How long something has been going on: whole days once it is two of them. */
export function elapsedLabel(ms: number, language: Language): string {
	if (ms < 2 * DAY) return lengthLabel(ms, language);
	return new Intl.NumberFormat(language, {
		style: 'unit',
		unit: 'day',
		unitDisplay: 'long'
	}).format(Math.floor(ms / DAY));
}
