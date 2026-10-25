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

// What Everpair Pro adds; shown on the upgrade sheet. `feature` matches the server's pro_required code.
export const proFeatures = [
  { feature: 'goals', icon: 'plant', title: 'باهم رشد کنیم', text: 'هدف‌ها و عادت‌های مشترک، پیشرفت هر دو نفر، عکس و یادداشت و نقطه‌های عطف' },
  { feature: 'limits', icon: 'infinity', title: 'بدون محدودیت', text: 'علایق، خاطرات و برنامه‌های باز نامحدود (رایگان: ۳۰ علاقه، ۲۰ خاطره، ۵ برنامه باز)' },
  { feature: 'assistant', icon: 'sparkle', title: 'دستیار کامل روزانه', text: 'سه جمله برای پارتنرت، ایده هدیه، دیت متناسب با حال هر دو، کار کوچک و مرور خاطره‌ها' },
  { feature: 'surprise', icon: 'gift', title: 'دستیار سورپرایز کامل', text: 'همه ایده‌های هدیه، تجربه‌های مشترک و کارهای کوچک، با فیلتر بودجه' },
  { feature: 'history', icon: 'clock-counter-clockwise', title: 'تاریخچه دیت‌ها و سورپرایزها', text: 'آمار، خط زمانی دیت‌ها و سورپرایزهایی که برای هم داشتید' },
  { feature: 'moods', icon: 'chart-line', title: 'روند حال ۳۰ روزه', text: 'نمودار حال هر دو نفر در یک ماه اخیر' },
  { feature: 'questions', icon: 'chats-circle', title: 'همه گفت‌وگوهای عمیق', text: 'ارزش‌ها، آینده، پول، نیازهای عاطفی و بیشتر' },
  { feature: 'cards', icon: 'cards-three', title: 'همه کارت‌های دونفره', text: 'کارت‌های چالش و «این یا آن» برای دیت‌های خانگی' },
  { feature: 'photos', icon: 'images', title: 'عکس بیشتر برای هر خاطره', text: 'تا ۳۰ عکس به‌جای ۳ عکس' },
  { feature: 'themes', icon: 'palette', title: 'همه تم‌ها', text: 'مریم‌گلی، اسطوخودوس، شنی و تم شب' },
];

export const genders = [
  { key: 'female', label: 'زن', icon: 'gender-female' },
  { key: 'male', label: 'مرد', icon: 'gender-male' },
  { key: 'other', label: 'ترجیح می‌دهم نگویم', icon: 'gender-neuter' },
];

// Comfort items she can pick, grouped; the assistant suggests these to her partner on period/PMS
// days. She can also add her own items as free text (stored as written).
export const comfortGroups = [
  {
    title: 'خوراکی شیرین',
    items: [
      { key: 'chocolate', label: 'شکلات', icon: 'cookie' },
      { key: 'dark_chocolate', label: 'شکلات تلخ', icon: 'cookie' },
      { key: 'ice_cream', label: 'بستنی', icon: 'ice-cream' },
      { key: 'cake', label: 'کیک', icon: 'cake' },
      { key: 'cookies', label: 'بیسکویت و کوکی', icon: 'cookie' },
      { key: 'dates', label: 'خرما', icon: 'grains' },
      { key: 'honey', label: 'عسل', icon: 'jar' },
      { key: 'candy', label: 'پاستیل', icon: 'cookie' },
    ],
  },
  {
    title: 'نوشیدنی',
    items: [
      { key: 'orange_juice', label: 'آب پرتقال', icon: 'orange-slice' },
      { key: 'choc_milk', label: 'شیرکاکائو', icon: 'coffee' },
      { key: 'hot_chocolate', label: 'هات‌چاکلت', icon: 'coffee' },
      { key: 'herbal_tea', label: 'دمنوش گرم', icon: 'tea-bag' },
      { key: 'ginger_tea', label: 'چای زنجبیل', icon: 'tea-bag' },
      { key: 'warm_milk', label: 'شیر گرم', icon: 'coffee' },
      { key: 'coffee', label: 'قهوه', icon: 'coffee' },
      { key: 'smoothie', label: 'اسموتی', icon: 'orange' },
    ],
  },
  {
    title: 'غذا و خوراکی',
    items: [
      { key: 'nuts', label: 'آجیل', icon: 'grains' },
      { key: 'fruit', label: 'میوه', icon: 'cherries' },
      { key: 'banana', label: 'موز', icon: 'cherries' },
      { key: 'salty', label: 'خوراکی شور', icon: 'bowl-food' },
      { key: 'chips', label: 'چیپس', icon: 'bowl-food' },
      { key: 'soup', label: 'سوپ گرم', icon: 'bowl-steam' },
      { key: 'pizza', label: 'پیتزا', icon: 'pizza' },
      { key: 'bread', label: 'نان تازه', icon: 'bread' },
    ],
  },
  {
    title: 'استراحت و مراقبت',
    items: [
      { key: 'hot_water_bottle', label: 'کیسه آب گرم', icon: 'thermometer-hot' },
      { key: 'blanket', label: 'پتو و استراحت', icon: 'bed' },
      { key: 'massage', label: 'ماساژ کمر', icon: 'hand-heart' },
      { key: 'warm_bath', label: 'دوش آب گرم', icon: 'shower' },
      { key: 'nap', label: 'خواب کافی', icon: 'moon-stars' },
      { key: 'painkiller', label: 'مسکن در دسترس', icon: 'pill' },
    ],
  },
  {
    title: 'توجه و همراهی',
    items: [
      { key: 'hug', label: 'بغل', icon: 'heart' },
      { key: 'flowers', label: 'گل', icon: 'flower-tulip' },
      { key: 'movie', label: 'فیلم دونفره', icon: 'film-slate' },
      { key: 'talk', label: 'حرف زدن و درددل', icon: 'chats-circle' },
      { key: 'quiet_time', label: 'تنهایی و سکوت', icon: 'moon' },
      { key: 'walk', label: 'قدم زدن آرام', icon: 'person-simple-walk' },
      { key: 'music', label: 'موسیقی آرام', icon: 'music-notes' },
      { key: 'book', label: 'کتاب', icon: 'book-open' },
      { key: 'chores_help', label: 'کمک در کارهای خانه', icon: 'broom' },
    ],
  },
];
export const comforts = comfortGroups.flatMap((g) => g.items);
export const comfortBy = Object.fromEntries(comforts.map((c) => [c.key, c]));
// Her own items are not in the catalog; show them as written with a heart.
export const comfortLabel = (k) => comfortBy[k]?.label ?? k;
export const comfortIcon = (k) => comfortBy[k]?.icon ?? 'heart';

export const cycleSymptoms = [
  { key: 'cramps', label: 'درد و گرفتگی', icon: 'lightning' },
  { key: 'headache', label: 'سردرد', icon: 'brain' },
  { key: 'fatigue', label: 'خستگی', icon: 'bed' },
  { key: 'bloating', label: 'نفخ', icon: 'drop-half' },
  { key: 'mood_swings', label: 'نوسان حال', icon: 'smiley-melting' },
  { key: 'cravings', label: 'هوس شیرینی', icon: 'cookie' },
  { key: 'back_pain', label: 'کمردرد', icon: 'person' },
  { key: 'insomnia', label: 'بی‌خوابی', icon: 'moon' },
  { key: 'acne', label: 'جوش', icon: 'drop' },
];
export const symptomBy = Object.fromEntries(cycleSymptoms.map((s) => [s.key, s]));

export const flows = [
  { v: 1, label: 'کم' },
  { v: 2, label: 'متوسط' },
  { v: 3, label: 'زیاد' },
];

export const cyclePhases = {
  period: { label: 'پریود', tone: 'rose', icon: 'drop' },
  pms: { label: 'روزهای PMS', tone: 'lilac', icon: 'smiley-melting' },
  late: { label: 'دیرکرد', tone: 'butter', icon: 'calendar-dots' },
  normal: { label: 'روزهای عادی', tone: 'mint', icon: 'flower-lotus' },
  unknown: { label: 'نامشخص', tone: 'brand', icon: 'calendar-dots' },
};

// Shared growth goals: ready-made templates and the icons a custom goal can use.
export const goalTemplates = [
  { title: 'هر هفته یک غذای جدید', icon: 'cooking-pot', cadence: 'weekly', target: 1 },
  { title: 'پیاده‌روی ۳ بار در هفته', icon: 'person-simple-walk', cadence: 'weekly', target: 3 },
  { title: 'روزی ۱۰ صفحه کتاب', icon: 'book-open', cadence: 'daily', target: 1 },
  { title: 'تمرین زبان ۴ بار در هفته', icon: 'translate', cadence: 'weekly', target: 4 },
  { title: 'ورزش دونفره ۲ بار در هفته', icon: 'barbell', cadence: 'weekly', target: 2 },
  { title: 'مدیتیشن روزانه ۱۰ دقیقه', icon: 'flower-lotus', cadence: 'daily', target: 1 },
  { title: 'نقاشی آخر هفته', icon: 'paint-brush-broad', cadence: 'weekly', target: 1 },
  { title: 'عکاسی هفتگی از یک سوژه تازه', icon: 'camera', cadence: 'weekly', target: 1 },
  { title: 'دوچرخه‌سواری هفتگی', icon: 'bicycle', cadence: 'weekly', target: 1 },
  { title: 'یک شب در هفته بدون گوشی', icon: 'heart', cadence: 'weekly', target: 1 },
  { title: 'نگهداری از گیاه‌ها', icon: 'plant', cadence: 'weekly', target: 2 },
  { title: 'تمرین ساز یا آواز', icon: 'music-notes', cadence: 'weekly', target: 3 },
];
export const goalIcons = ['plant', 'cooking-pot', 'person-simple-walk', 'book-open', 'translate', 'barbell', 'flower-lotus', 'paint-brush-broad', 'camera', 'bicycle', 'music-notes', 'heart', 'bowl-steam', 'palette', 'sparkle', 'flag'];
