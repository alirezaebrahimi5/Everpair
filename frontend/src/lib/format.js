import { isoToJalali, jalaliToIso, jalaliMonths, jalaliMonthLength, todayIso, partsFromIso } from './jalali.js';

const faDigits = new Intl.NumberFormat('fa-IR', { useGrouping: false });
const faGrouped = new Intl.NumberFormat('fa-IR');

export const fa = (n) => faDigits.format(n);
export const faNum = (n) => faGrouped.format(n);

export function toman(n, { compact = false } = {}) {
  if (!n) return '';
  if (compact && n >= 1_000_000) {
    const m = Math.round((n / 1_000_000) * 10) / 10;
    return `${faGrouped.format(m)} میلیون`;
  }
  if (compact && n >= 1000) return `${faGrouped.format(Math.round(n / 1000))} هزار`;
  return `${faGrouped.format(n)} تومان`;
}

// Persian/Arabic digits -> Latin, for numeric inputs.
export function latinDigits(s) {
  return String(s ?? '')
    .replace(/[۰-۹]/g, (d) => '۰۱۲۳۴۵۶۷۸۹'.indexOf(d))
    .replace(/[٠-٩]/g, (d) => '٠١٢٣٤٥٦٧٨٩'.indexOf(d));
}

export function jDate(iso, { year = true, weekday = false } = {}) {
  if (!iso) return '';
  const [jy, jm, jd] = isoToJalali(iso);
  let s = `${fa(jd)} ${jalaliMonths[jm - 1]}`;
  if (year) s += ` ${fa(jy)}`;
  if (weekday) {
    const [y, m, d] = partsFromIso(iso);
    s = new Intl.DateTimeFormat('fa-IR', { weekday: 'long' }).format(new Date(y, m - 1, d)) + '، ' + s;
  }
  return s;
}

export function jMonthYear(iso) {
  const [jy, jm] = isoToJalali(iso);
  return `${jalaliMonths[jm - 1]} ${fa(jy)}`;
}

const isoToUTC = (iso) => {
  const [y, m, d] = partsFromIso(iso);
  return Date.UTC(y, m - 1, d);
};
export const daysBetween = (a, b) => Math.round((isoToUTC(b) - isoToUTC(a)) / 86400000);

export function relDays(days) {
  if (days === 0) return 'امروز';
  if (days === 1) return 'فردا';
  if (days === 2) return 'پس‌فردا';
  if (days === -1) return 'دیروز';
  if (days > 0) return `${fa(days)} روز دیگر`;
  return `${fa(-days)} روز پیش`;
}

// Next occurrence of a (possibly yearly) date. Yearly dates repeat on the same
// Jalali month/day, the way Iranian birthdays and anniversaries are celebrated.
export function nextOccurrence(iso, yearly = true) {
  const today = todayIso();
  if (!yearly) return { iso, days: daysBetween(today, iso), years: 0 };
  const [oy, om, od] = isoToJalali(iso);
  let [ty] = isoToJalali(today);
  for (let y = ty; y <= ty + 1; y++) {
    const d = Math.min(od, jalaliMonthLength(y, om));
    const cand = jalaliToIso(y, om, d);
    const days = daysBetween(today, cand);
    if (days >= 0) return { iso: cand, days, years: y - oy };
  }
  return { iso, days: 0, years: 0 };
}

export function timeAgo(ts) {
  const diff = (Date.now() - new Date(ts).getTime()) / 1000;
  if (diff < 60) return 'همین حالا';
  if (diff < 3600) return `${fa(Math.floor(diff / 60))} دقیقه پیش`;
  if (diff < 86400) return `${fa(Math.floor(diff / 3600))} ساعت پیش`;
  if (diff < 86400 * 30) return `${fa(Math.floor(diff / 86400))} روز پیش`;
  return jDate(new Date(ts).toISOString().slice(0, 10));
}

export function greeting() {
  const h = new Date().getHours();
  if (h < 5) return 'شب بخیر';
  if (h < 12) return 'صبح بخیر';
  if (h < 17) return 'روز بخیر';
  if (h < 21) return 'عصر بخیر';
  return 'شب بخیر';
}

export function duration(min) {
  if (min < 60) return `${fa(min)} دقیقه`;
  const h = Math.round((min / 60) * 2) / 2;
  return `${faNum(h)} ساعت`;
}
