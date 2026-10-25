export const APP_NAME = 'Everpair';
export const APP_NAME_FA = 'اِوِرپِر';

export const categories = [
  { key: 'gift', label: 'هدیه', icon: 'gift', tone: 'rose' },
  { key: 'flower', label: 'گل', icon: 'flower-tulip', tone: 'rose' },
  { key: 'food', label: 'غذا و دسر', icon: 'cake', tone: 'peach' },
  { key: 'cafe', label: 'کافه و رستوران', icon: 'coffee', tone: 'peach' },
  { key: 'fun', label: 'تفریح', icon: 'balloon', tone: 'butter' },
  { key: 'travel', label: 'سفر', icon: 'airplane-tilt', tone: 'sky' },
  { key: 'book', label: 'کتاب', icon: 'books', tone: 'mint' },
  { key: 'movie', label: 'فیلم و سریال', icon: 'film-slate', tone: 'lilac' },
  { key: 'music', label: 'موسیقی', icon: 'music-notes', tone: 'lilac' },
  { key: 'game', label: 'بازی', icon: 'puzzle-piece', tone: 'sky' },
  { key: 'hobby', label: 'سرگرمی', icon: 'palette', tone: 'butter' },
  { key: 'wish', label: 'آرزو', icon: 'shooting-star', tone: 'lilac' },
  { key: 'other', label: 'سایر', icon: 'sparkle', tone: 'brand' },
];
export const categoryBy = Object.fromEntries(categories.map((c) => [c.key, c]));

export const budgets = [
  { v: 0, label: 'رایگان', short: 'رایگان' },
  { v: 1, label: 'کم‌هزینه', short: '$' },
  { v: 2, label: 'متوسط', short: '$$' },
  { v: 3, label: 'ویژه', short: '$$$' },
];

export const energies = [
  { v: 1, label: 'خسته‌ام', icon: 'moon-stars' },
  { v: 2, label: 'معمولی', icon: 'smiley' },
  { v: 3, label: 'پرانرژی', icon: 'lightning' },
];

export const kinds = {
  creative: { label: 'خلاقانه', icon: 'palette', tone: 'butter' },
  outdoor: { label: 'فضای باز', icon: 'tree', tone: 'mint' },
  active: { label: 'پرانرژی', icon: 'lightning', tone: 'peach' },
  food: { label: 'خوراکی و کافه', icon: 'coffee', tone: 'peach' },
  home: { label: 'خانگی', icon: 'house-line', tone: 'rose' },
  culture: { label: 'فرهنگی', icon: 'mask-happy', tone: 'lilac' },
  relax: { label: 'آرام', icon: 'flower-lotus', tone: 'sky' },
  learn: { label: 'یادگیری', icon: 'book-open', tone: 'mint' },
  gesture: { label: 'سورپرایز کوچک', icon: 'envelope-simple', tone: 'rose' },
  other: { label: 'سایر', icon: 'sparkle', tone: 'brand' },
};

export const themes = [
  { key: 'rose', label: 'رز', color: '#d9b8ae', ink: '#8b5e54' },
  { key: 'sage', label: 'مریم‌گلی', color: '#a9c4ae', ink: '#4f7259' },
  { key: 'lavender', label: 'اسطوخودوس', color: '#b8acd8', ink: '#6a5a96' },
  { key: 'sand', label: 'شنی', color: '#d8bd8c', ink: '#8f6a33' },
  { key: 'night', label: 'شب', color: '#2a2223', ink: '#d9a99c' },
];

export const avatars = ['cat', 'dog', 'rabbit', 'bird', 'butterfly', 'fish-simple', 'flower', 'flower-lotus', 'sun', 'moon-stars', 'cloud', 'star', 'coffee', 'music-note', 'cactus', 'ghost'];

export const occasionKinds = [
  { key: 'anniversary', label: 'سالگرد', icon: 'heart', tone: 'rose' },
  { key: 'birthday', label: 'تولد', icon: 'cake', tone: 'peach' },
  { key: 'holiday', label: 'مناسبت', icon: 'confetti', tone: 'butter' },
  { key: 'custom', label: 'رویداد', icon: 'push-pin', tone: 'sky' },
];
export const occasionKindBy = Object.fromEntries(occasionKinds.map((k) => [k.key, k]));

export const priorities = [
  { v: 1, label: 'کم' },
  { v: 2, label: 'متوسط' },
  { v: 3, label: 'زیاد' },
];

export const againOptions = [
  { v: 1, label: 'حتماً دوباره', icon: 'arrows-clockwise' },
  { v: 0, label: 'شاید', icon: 'smiley-meh' },
  { v: -1, label: 'نه دیگه', icon: 'x-circle' },
];

export const moods = [
  { v: 1, label: 'بد', icon: 'smiley-sad', tone: 'sky' },
  { v: 2, label: 'نه چندان', icon: 'smiley-nervous', tone: 'lilac' },
  { v: 3, label: 'معمولی', icon: 'smiley-meh', tone: 'butter' },
  { v: 4, label: 'خوب', icon: 'smiley', tone: 'mint' },
  { v: 5, label: 'عالی', icon: 'smiley-wink', tone: 'rose' },
];
export const moodBy = Object.fromEntries(moods.map((m) => [m.v, m]));

export const stressLevels = [
  { v: 1, label: 'کم' },
  { v: 2, label: 'متوسط' },
  { v: 3, label: 'زیاد' },
];

export const moodTags = [
  { key: 'work', label: 'کار', icon: 'briefcase' },
  { key: 'study', label: 'درس', icon: 'graduation-cap' },
  { key: 'sleep', label: 'خواب', icon: 'bed' },
  { key: 'health', label: 'سلامتی', icon: 'first-aid' },
  { key: 'family', label: 'خانواده', icon: 'users-three' },
  { key: 'friends', label: 'دوستان', icon: 'users' },
  { key: 'money', label: 'پول', icon: 'money' },
  { key: 'exercise', label: 'ورزش', icon: 'barbell' },
  { key: 'weather', label: 'هوا', icon: 'cloud-sun' },
  { key: 'us', label: 'رابطه‌مان', icon: 'heart' },
  { key: 'period', label: 'دوره ماهانه', icon: 'drop' },
];
export const moodTagBy = Object.fromEntries(moodTags.map((t) => [t.key, t]));
