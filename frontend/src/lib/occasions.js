import { nextOccurrence } from './format.js';

// Merge stored occasions with the implicit ones (birthdays, anniversary) and sort by
// how soon they come up next.
export function upcoming(occasions = [], session) {
  const list = occasions.map((o) => ({ ...o, editable: true }));
  const { me, partner, couple } = session;
  if (couple?.anniversary) {
    list.push({ id: 'anniv', title: 'سالگرد آشنایی', kind: 'anniversary', date: couple.anniversary, yearly: true, implicit: true });
  }
  if (me?.birthday) list.push({ id: 'bd-me', title: 'تولد خودت', kind: 'birthday', date: me.birthday, yearly: true, implicit: true });
  if (partner?.birthday) {
    list.push({ id: 'bd-partner', title: `تولد ${partner.name}`, kind: 'birthday', date: partner.birthday, yearly: true, implicit: true, forPartner: true });
  }
  return list
    .map((o) => ({ ...o, next: nextOccurrence(o.date, o.yearly) }))
    .filter((o) => o.next.days >= 0)
    .sort((a, b) => a.next.days - b.next.days);
}
