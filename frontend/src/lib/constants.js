export const APP_NAME = 'Everpair';
export const APP_NAME_FA = 'اِوِرپِر';

export const categories = [
  { key: 'gift', label: 'هدیه', emoji: '🎁' },
  { key: 'flower', label: 'گل', emoji: '💐' },
  { key: 'food', label: 'غذا و دسر', emoji: '🍰' },
  { key: 'cafe', label: 'کافه و رستوران', emoji: '☕' },
  { key: 'fun', label: 'تفریح', emoji: '🎡' },
  { key: 'travel', label: 'سفر', emoji: '✈️' },
  { key: 'book', label: 'کتاب', emoji: '📚' },
  { key: 'movie', label: 'فیلم و سریال', emoji: '🎬' },
  { key: 'music', label: 'موسیقی', emoji: '🎵' },
  { key: 'game', label: 'بازی', emoji: '🎲' },
  { key: 'hobby', label: 'سرگرمی', emoji: '🎨' },
  { key: 'wish', label: 'آرزو', emoji: '🌠' },
  { key: 'other', label: 'سایر', emoji: '✨' },
];
export const categoryBy = Object.fromEntries(categories.map((c) => [c.key, c]));

export const budgets = [
  { v: 0, label: 'رایگان', short: 'رایگان' },
  { v: 1, label: 'کم‌هزینه', short: '$' },
  { v: 2, label: 'متوسط', short: '$$' },
  { v: 3, label: 'ویژه', short: '$$$' },
];

export const energies = [
  { v: 1, label: 'خسته‌ام', emoji: '😌' },
  { v: 2, label: 'معمولی', emoji: '🙂' },
  { v: 3, label: 'پرانرژی', emoji: '⚡' },
];

export const kinds = {
  creative: { label: 'خلاقانه', emoji: '🎨' },
  outdoor: { label: 'فضای باز', emoji: '🌿' },
  active: { label: 'پرانرژی', emoji: '⚡' },
  food: { label: 'خوراکی و کافه', emoji: '☕' },
  home: { label: 'خانگی', emoji: '🏠' },
  culture: { label: 'فرهنگی', emoji: '🎭' },
  relax: { label: 'آرام', emoji: '🕯️' },
  learn: { label: 'یادگیری', emoji: '📖' },
  gesture: { label: 'سورپرایز کوچک', emoji: '💌' },
  other: { label: 'سایر', emoji: '✨' },
};

export const themes = [
  { key: 'rose', label: 'رز', color: '#d9b8ae', ink: '#8b5e54' },
  { key: 'sage', label: 'مریم‌گلی', color: '#a9c4ae', ink: '#4f7259' },
  { key: 'lavender', label: 'اسطوخودوس', color: '#b8acd8', ink: '#6a5a96' },
  { key: 'sand', label: 'شنی', color: '#d8bd8c', ink: '#8f6a33' },
  { key: 'night', label: 'شب', color: '#2a2223', ink: '#d9a99c' },
];

export const avatars = ['🌸', '🌙', '☀️', '🦋', '🐻', '🦊', '🐱', '🐼', '🌻', '🍀', '🍓', '🎧', '📚', '☕', '🌊', '⭐'];

export const occasionKinds = [
  { key: 'anniversary', label: 'سالگرد', emoji: '💞' },
  { key: 'birthday', label: 'تولد', emoji: '🎂' },
  { key: 'holiday', label: 'مناسبت', emoji: '🎉' },
  { key: 'custom', label: 'رویداد', emoji: '📌' },
];
export const occasionKindBy = Object.fromEntries(occasionKinds.map((k) => [k.key, k]));

export const priorities = [
  { v: 1, label: 'کم' },
  { v: 2, label: 'متوسط' },
  { v: 3, label: 'زیاد' },
];

export const againOptions = [
  { v: 1, label: 'حتماً دوباره', emoji: '🔁' },
  { v: 0, label: 'شاید', emoji: '🤔' },
  { v: -1, label: 'نه دیگه', emoji: '🙅' },
];
