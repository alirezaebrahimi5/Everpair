package api

// Curated content shipped with the app. Kept in code so it is versioned, fast and needs no seeding.

// Idea is a date or surprise idea.
// Kind groups ideas for variety; Tags link ideas to interest categories.
// Budget: 0 free, 1 low, 2 medium, 3 high. Energy: 1 calm, 2 moderate, 3 active.
type Idea struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Desc    string   `json:"desc"`
	Icon    string   `json:"icon"`
	Kind    string   `json:"kind"`
	Budget  int      `json:"budget"`
	Setting string   `json:"setting"`
	Minutes int      `json:"minutes"`
	Energy  int      `json:"energy"`
	Tags    []string `json:"tags"`
	Gesture bool     `json:"gesture"`
}

var ideas = []Idea{
	{ID: "paint-night", Title: "شب نقاشی دونفره", Desc: "بوم یا کاغذ بردارید و پرتره همدیگر را بکشید؛ نتیجه هرچه باشد، خنده‌اش تضمینی است.", Icon: "paint-brush-broad", Kind: "creative", Budget: 1, Setting: "home", Minutes: 120, Energy: 1, Tags: []string{"hobby", "fun"}},
	{ID: "pottery-workshop", Title: "کارگاه سفالگری", Desc: "یک جلسه کار با گل و چرخ سفالگری؛ ساختن یک لیوان مشترک یادگاری.", Icon: "bowl-steam", Kind: "creative", Budget: 2, Setting: "out", Minutes: 150, Energy: 2, Tags: []string{"hobby", "fun"}},
	{ID: "clay-home", Title: "مجسمه‌سازی با خمیر", Desc: "با خمیر یا گل پلیمری، از هم یک مجسمه کوچک بسازید و کنار هم بگذارید.", Icon: "shapes", Kind: "creative", Budget: 1, Setting: "home", Minutes: 90, Energy: 1, Tags: []string{"hobby"}},
	{ID: "photo-walk", Title: "پیاده‌روی عکاسی", Desc: "یک محله قدیمی را انتخاب کنید و هر کدام ۱۰ عکس از زاویه دید خودتان بگیرید.", Icon: "camera", Kind: "outdoor", Budget: 0, Setting: "out", Minutes: 120, Energy: 2, Tags: []string{"hobby", "travel"}},
	{ID: "picnic", Title: "پیک‌نیک غروب", Desc: "زیرانداز، فلاسک چای و خوراکی‌های موردعلاقه؛ یک پارک خلوت و تماشای غروب.", Icon: "basket", Kind: "outdoor", Budget: 1, Setting: "out", Minutes: 150, Energy: 1, Tags: []string{"food", "fun"}},
	{ID: "nature-hike", Title: "کوه‌پیمایی سبک", Desc: "یک مسیر کوتاه طبیعت‌گردی صبح جمعه، با صبحانه در انتهای مسیر.", Icon: "mountains", Kind: "active", Budget: 0, Setting: "out", Minutes: 240, Energy: 3, Tags: []string{"travel", "fun"}},
	{ID: "bike-ride", Title: "دوچرخه‌سواری", Desc: "دوچرخه کرایه کنید و یک مسیر تازه را با هم کشف کنید.", Icon: "bicycle", Kind: "active", Budget: 1, Setting: "out", Minutes: 120, Energy: 3, Tags: []string{"fun"}},
	{ID: "new-cafe", Title: "کشف یک کافه تازه", Desc: "کافه‌ای که هیچ‌کدام نرفته‌اید؛ هر کس برای دیگری سفارش بدهد.", Icon: "coffee", Kind: "food", Budget: 1, Setting: "out", Minutes: 90, Energy: 1, Tags: []string{"cafe", "food"}},
	{ID: "cook-new-dish", Title: "آشپزی یک غذای جدید", Desc: "دستور پخت غذایی از یک کشور دیگر را انتخاب کنید و با هم بپزید.", Icon: "cooking-pot", Kind: "food", Budget: 1, Setting: "home", Minutes: 120, Energy: 2, Tags: []string{"food", "hobby"}},
	{ID: "dessert-lab", Title: "آزمایشگاه دسر", Desc: "هر کدام یک دسر ساده درست کنید و دیگری داوری کند.", Icon: "cake", Kind: "food", Budget: 1, Setting: "home", Minutes: 90, Energy: 1, Tags: []string{"food"}},
	{ID: "fancy-dinner", Title: "شام رسمی بیرون", Desc: "رستورانی که مدت‌ها می‌خواستید امتحانش کنید؛ با لباس‌های شیک.", Icon: "wine", Kind: "food", Budget: 3, Setting: "out", Minutes: 150, Energy: 1, Tags: []string{"cafe", "food"}},
	{ID: "street-food-tour", Title: "تور غذای خیابانی", Desc: "سه تا خوراکی خیابانی معروف شهر را در یک شب امتحان کنید.", Icon: "hamburger", Kind: "food", Budget: 1, Setting: "out", Minutes: 120, Energy: 2, Tags: []string{"food", "travel"}},
	{ID: "movie-marathon", Title: "ماراتن فیلم خانگی", Desc: "سه فیلم با یک موضوع مشترک، پتو و پاپ‌کورن.", Icon: "film-slate", Kind: "home", Budget: 0, Setting: "home", Minutes: 300, Energy: 1, Tags: []string{"movie"}},
	{ID: "cinema", Title: "سینما و گپ بعدش", Desc: "یک فیلم روی پرده و بعد نیم ساعت گپ درباره‌اش در کافه نزدیک.", Icon: "popcorn", Kind: "culture", Budget: 2, Setting: "out", Minutes: 180, Energy: 1, Tags: []string{"movie", "cafe"}},
	{ID: "theater", Title: "تئاتر یا کنسرت", Desc: "بلیت یک اجرای زنده بگیرید؛ تجربه‌ای که در خانه تکرار نمی‌شود.", Icon: "mask-happy", Kind: "culture", Budget: 3, Setting: "out", Minutes: 180, Energy: 2, Tags: []string{"music", "fun"}},
	{ID: "museum", Title: "موزه یا گالری", Desc: "یک موزه یا نمایشگاه هنری؛ هر کدام اثر موردعلاقه‌تان را به دیگری معرفی کنید.", Icon: "frame-corners", Kind: "culture", Budget: 1, Setting: "out", Minutes: 150, Energy: 2, Tags: []string{"hobby", "travel"}},
	{ID: "bookstore-date", Title: "دیت کتاب‌فروشی", Desc: "در کتاب‌فروشی بچرخید و برای هم یک کتاب انتخاب کنید، بدون اینکه دیگری ببیند.", Icon: "books", Kind: "culture", Budget: 1, Setting: "out", Minutes: 90, Energy: 1, Tags: []string{"book", "gift"}},
	{ID: "read-together", Title: "کتاب‌خوانی دونفره", Desc: "یک فصل از کتابی را به نوبت برای هم بلند بخوانید.", Icon: "book-open-text", Kind: "relax", Budget: 0, Setting: "home", Minutes: 60, Energy: 1, Tags: []string{"book"}},
	{ID: "playlist-swap", Title: "تبادل پلی‌لیست", Desc: "هر کدام ۱۰ آهنگ که داستانی پشتش دارند انتخاب کنید و برای هم تعریف کنید.", Icon: "headphones", Kind: "relax", Budget: 0, Setting: "home", Minutes: 60, Energy: 1, Tags: []string{"music"}},
	{ID: "karaoke", Title: "شب کارائوکه", Desc: "آهنگ‌های موردعلاقه، میکروفن خیالی و بدون قضاوت!", Icon: "microphone-stage", Kind: "home", Budget: 0, Setting: "home", Minutes: 90, Energy: 2, Tags: []string{"music", "fun"}},
	{ID: "board-games", Title: "شب بازی رومیزی", Desc: "یک بازی رومیزی دونفره؛ بازنده چای بعدی را دم می‌کند.", Icon: "dice-five", Kind: "home", Budget: 0, Setting: "home", Minutes: 90, Energy: 1, Tags: []string{"game", "fun"}},
	{ID: "escape-room", Title: "اتاق فرار", Desc: "یک چالش تیمی واقعی؛ ببینید زیر فشار چطور با هم همکاری می‌کنید.", Icon: "lock-key", Kind: "active", Budget: 2, Setting: "out", Minutes: 120, Energy: 3, Tags: []string{"game", "fun"}},
	{ID: "video-game-coop", Title: "بازی ویدئویی دونفره", Desc: "یک بازی همکاری‌محور دونفره را از اول شروع کنید.", Icon: "game-controller", Kind: "home", Budget: 0, Setting: "home", Minutes: 120, Energy: 1, Tags: []string{"game"}},
	{ID: "bowling", Title: "بولینگ یا بیلیارد", Desc: "کمی رقابت دوستانه؛ برنده انتخاب شام را دارد.", Icon: "bowling-ball", Kind: "active", Budget: 2, Setting: "out", Minutes: 120, Energy: 2, Tags: []string{"game", "fun"}},
	{ID: "stargazing", Title: "تماشای ستاره‌ها", Desc: "بیرون از شهر، دور از نور؛ یک اپ ستاره‌شناسی و یک فلاسک چای.", Icon: "shooting-star", Kind: "outdoor", Budget: 1, Setting: "out", Minutes: 180, Energy: 1, Tags: []string{"travel", "wish"}},
	{ID: "day-trip", Title: "سفر یک‌روزه", Desc: "یک شهر یا روستای نزدیک که هیچ‌کدام ندیده‌اید.", Icon: "car-profile", Kind: "outdoor", Budget: 2, Setting: "out", Minutes: 600, Energy: 3, Tags: []string{"travel"}},
	{ID: "spa-home", Title: "اسپای خانگی", Desc: "ماسک صورت، شمع، موسیقی آرام و ماساژ شانه.", Icon: "bathtub", Kind: "relax", Budget: 1, Setting: "home", Minutes: 90, Energy: 1, Tags: []string{"fun"}},
	{ID: "meditation", Title: "مدیتیشن و یوگای دونفره", Desc: "یک جلسه ۲۰ دقیقه‌ای آرام‌سازی با یک ویدئوی آموزشی.", Icon: "person-simple-tai-chi", Kind: "relax", Budget: 0, Setting: "home", Minutes: 30, Energy: 1, Tags: []string{"hobby"}},
	{ID: "dance-class", Title: "کلاس رقص", Desc: "یک جلسه آموزشی؛ مهم نیست خوب برقصید، مهم این است که با هم بخندید.", Icon: "sneaker-move", Kind: "learn", Budget: 2, Setting: "out", Minutes: 90, Energy: 3, Tags: []string{"music", "hobby"}},
	{ID: "language-night", Title: "شب یادگیری زبان", Desc: "۲۰ جمله کاربردی از یک زبان تازه یاد بگیرید و با هم تمرین کنید.", Icon: "translate", Kind: "learn", Budget: 0, Setting: "home", Minutes: 60, Energy: 2, Tags: []string{"hobby", "travel"}},
	{ID: "plant-together", Title: "کاشت گیاه", Desc: "یک گلدان و یک گیاه انتخاب کنید و با هم بکارید؛ رشدش را دنبال کنید.", Icon: "plant", Kind: "creative", Budget: 1, Setting: "home", Minutes: 60, Energy: 1, Tags: []string{"flower", "hobby"}},
	{ID: "flower-market", Title: "بازار گل", Desc: "صبح زود به بازار گل بروید و هر کدام یک دسته‌گل برای دیگری بچینید.", Icon: "flower-tulip", Kind: "outdoor", Budget: 1, Setting: "out", Minutes: 90, Energy: 2, Tags: []string{"flower"}},
	{ID: "memory-jar", Title: "ساختن کوزه خاطره", Desc: "روی کاغذهای کوچک خاطره‌های مشترک بنویسید و در یک شیشه بگذارید.", Icon: "notepad", Kind: "creative", Budget: 0, Setting: "home", Minutes: 60, Energy: 1, Tags: []string{"wish"}},
	{ID: "future-board", Title: "تابلوی آرزوهای مشترک", Desc: "با عکس و بریده مجله، تابلوی برنامه‌های سال آینده‌تان را بسازید.", Icon: "map-trifold", Kind: "creative", Budget: 0, Setting: "home", Minutes: 90, Energy: 1, Tags: []string{"wish", "travel"}},
	{ID: "sunrise", Title: "تماشای طلوع", Desc: "زود بیدار شوید، صبحانه را بردارید و طلوع را از یک بلندی ببینید.", Icon: "sun-horizon", Kind: "outdoor", Budget: 0, Setting: "out", Minutes: 120, Energy: 2, Tags: []string{"travel"}},
	{ID: "volunteer", Title: "یک کار خیر مشترک", Desc: "یک روز داوطلبانه در یک خیریه یا پناهگاه حیوانات.", Icon: "hand-heart", Kind: "active", Budget: 0, Setting: "out", Minutes: 180, Energy: 2, Tags: []string{"wish"}},
	{ID: "deep-talk-night", Title: "شب گفت‌وگوی عمیق", Desc: "گوشی‌ها کنار، چند سؤال از بخش گفت‌وگوها و یک نوشیدنی گرم.", Icon: "chats-circle", Kind: "relax", Budget: 0, Setting: "home", Minutes: 60, Energy: 1, Tags: []string{"wish"}},

	// Small gestures: low-effort surprises for ordinary days.
	{ID: "love-note", Title: "یادداشت پنهان", Desc: "یک یادداشت کوتاه عاشقانه در کیف یا جیبش بگذار.", Icon: "envelope-simple", Kind: "gesture", Budget: 0, Setting: "home", Minutes: 5, Energy: 1, Gesture: true},
	{ID: "fav-snack", Title: "خوراکی موردعلاقه", Desc: "سر راه خوراکی‌ای را که دوست دارد بخر؛ بی‌مناسبت.", Icon: "cookie", Kind: "gesture", Budget: 1, Setting: "out", Minutes: 15, Energy: 1, Tags: []string{"food"}, Gesture: true},
	{ID: "single-flower", Title: "یک شاخه گل", Desc: "یک شاخه از گل موردعلاقه‌اش، بدون دلیل خاص.", Icon: "flower", Kind: "gesture", Budget: 1, Setting: "out", Minutes: 15, Energy: 1, Tags: []string{"flower"}, Gesture: true},
	{ID: "breakfast-bed", Title: "صبحانه غافلگیرکننده", Desc: "صبحانه‌ای که دوست دارد را آماده کن، قبل از اینکه بیدار شود.", Icon: "egg", Kind: "gesture", Budget: 0, Setting: "home", Minutes: 30, Energy: 2, Tags: []string{"food"}, Gesture: true},
	{ID: "song-dedication", Title: "تقدیم یک آهنگ", Desc: "آهنگی که تو را یاد او می‌اندازد با یک جمله برایش بفرست.", Icon: "music-notes", Kind: "gesture", Budget: 0, Setting: "home", Minutes: 5, Energy: 1, Tags: []string{"music"}, Gesture: true},
	{ID: "chore-swap", Title: "انجام یک کار به‌جای او", Desc: "یکی از کارهایی که حوصله‌اش را ندارد، بی‌صدا انجام بده.", Icon: "broom", Kind: "gesture", Budget: 0, Setting: "home", Minutes: 30, Energy: 2, Gesture: true},
	{ID: "photo-print", Title: "چاپ یک عکس مشترک", Desc: "یک عکس خاطره‌انگیز را چاپ و قاب کن.", Icon: "frame-corners", Kind: "gesture", Budget: 1, Setting: "out", Minutes: 30, Energy: 1, Tags: []string{"gift"}, Gesture: true},
}

var ideaByID = func() map[string]Idea {
	m := make(map[string]Idea, len(ideas))
	for _, i := range ideas {
		m[i.ID] = i
	}
	return m
}()

var kindLabels = map[string]string{
	"creative": "خلاقانه", "outdoor": "فضای باز", "active": "پرانرژی", "food": "خوراکی و کافه",
	"home": "خانگی", "culture": "فرهنگی و هنری", "relax": "آرام", "learn": "یادگیری", "gesture": "سورپرایز کوچک",
}

// Deep conversation questions.

type Question struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Text     string `json:"text"`
}

type QuestionCategory struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
	Depth int    `json:"depth"`
}

var questionCategories = []QuestionCategory{
	{"fun", "سرگرم‌کننده و غیرمنتظره", "smiley", 1},
	{"childhood", "خاطرات کودکی", "baby", 1},
	{"dreams", "آرزوها و اهداف", "shooting-star", 2},
	{"values", "ارزش‌ها و باورها", "compass", 2},
	{"life", "تجربه‌های مهم زندگی", "plant", 2},
	{"us", "ما و رابطه‌مان", "heart", 2},
	{"future", "سبک زندگی آینده", "house-line", 2},
	{"money", "پول و تصمیم‌های مشترک", "coins", 3},
	{"needs", "نیازها و ترجیحات عاطفی", "hand-heart", 3},
}

var questions = buildQuestions(map[string][]string{
	"fun": {
		"اگر یک روز کامل نامرئی بودی، اولین کاری که می‌کردی چه بود؟",
		"کدام شخصیت کارتونی بیشتر از همه شبیه من است؟ چرا؟",
		"اگر می‌توانستی فقط یک غذا را تا آخر عمر بخوری، چه بود؟",
		"عجیب‌ترین عادتی که داری و کمتر کسی خبر دارد چیست؟",
		"اگر زندگی ما یک فیلم بود، اسمش چه می‌شد و ژانرش چه بود؟",
		"اگر یک ابرقدرت بی‌مصرف داشتی، چه بود؟",
		"خنده‌دارترین سوءتفاهمی که بین ما پیش آمده کدام بود؟",
		"اگر یک حیوان خانگی عجیب داشتیم، چه بود و اسمش را چه می‌گذاشتیم؟",
	},
	"childhood": {
		"شیرین‌ترین خاطره‌ات از تابستان‌های کودکی چیست؟",
		"وقتی بچه بودی دوست داشتی در آینده چه‌کاره شوی؟",
		"کدام اسباب‌بازی را هنوز دلت برایش تنگ می‌شود؟",
		"یک بزرگ‌تر که در کودکی روی تو اثر زیادی گذاشت چه کسی بود؟",
		"بزرگ‌ترین شیطنت دوران مدرسه‌ات چه بود؟",
		"در کودکی از چه چیزی بیشتر از همه می‌ترسیدی؟",
	},
	"dreams": {
		"اگر پول و زمان مسئله نبود، یک سال آینده را چطور می‌گذراندی؟",
		"یک مهارت که همیشه دوست داشتی یاد بگیری چیست؟",
		"کدام سفر را حتماً می‌خواهی قبل از پیری با هم برویم؟",
		"پنج سال دیگر خودت را کجا می‌بینی؟",
		"کدام آرزوی کوچکت است که شاید هیچ‌وقت بلند نگفته‌ای؟",
		"اگر یک کسب‌وکار کوچک راه می‌انداختی، چه بود؟",
	},
	"values": {
		"سه ارزشی که در زندگی برایت از همه مهم‌تر است کدام‌اند؟",
		"چه چیزی باعث می‌شود به یک نفر اعتماد کنی؟",
		"به نظرت یک زندگی خوب چه ویژگی‌هایی دارد؟",
		"کدام باورت در چند سال اخیر تغییر کرده است؟",
		"از چه کاری بیشتر از همه به خودت افتخار می‌کنی؟",
	},
	"life": {
		"کدام تصمیم زندگی‌ات بیشترین تأثیر را روی امروزت داشته است؟",
		"سخت‌ترین دوره زندگی‌ات چه چیزی به تو یاد داد؟",
		"لحظه‌ای که حس کردی واقعاً بزرگ شده‌ای کی بود؟",
		"کدام آدم مسیر زندگی‌ات را عوض کرد؟",
		"اگر می‌توانستی یک پیام به خود ده سال پیشت بدهی، چه می‌گفتی؟",
	},
	"us": {
		"اولین چیزی که در من توجهت را جلب کرد چه بود؟",
		"کدام لحظه از رابطه‌مان را دوست داری دوباره زندگی کنی؟",
		"کدام کار کوچک من بیشتر از همه حال تو را خوب می‌کند؟",
		"به نظرت ما در چه چیزی تیم خیلی خوبی هستیم؟",
		"چه سنتی دوست داری فقط مال ما دو نفر باشد؟",
		"یک چیزی که از من یاد گرفتی چیست؟",
	},
	"future": {
		"خانه رؤیایی‌ات کجاست و چه شکلی دارد؟",
		"یک روز تعطیل ایده‌آل در ده سال آینده چطور است؟",
		"دوست داری در چه شهر یا کشوری زندگی کنیم؟",
		"چه عادتی دوست داری با هم در زندگی‌مان بسازیم؟",
		"تقسیم کارهای خانه در آینده به نظرت چطور منصفانه است؟",
	},
	"money": {
		"پول برای تو بیشتر یعنی امنیت، آزادی یا لذت؟",
		"خانواده‌ات در کودکی چطور درباره پول حرف می‌زدند؟",
		"برای چه چیزی خرج‌کردن هیچ‌وقت ناراحتت نمی‌کند؟",
		"برای یک تصمیم مالی بزرگ، دوست داری چطور با هم تصمیم بگیریم؟",
		"یک هدف مالی مشترک که دوست داری برایش پس‌انداز کنیم چیست؟",
	},
	"needs": {
		"وقتی ناراحتی، دوست داری من چه کار کنم؟",
		"با چه کاری بیشتر احساس دوست‌داشته‌شدن می‌کنی؟",
		"وقتی خسته‌ای، به فضای شخصی نیاز داری یا همراهی؟",
		"چه چیزی در رابطه به تو حس امنیت می‌دهد؟",
		"اگر از چیزی دلخور باشی، دوست داری چطور درباره‌اش حرف بزنیم؟",
		"کدام مرز شخصی برایت مهم است که دوست داری بیشتر رعایتش کنم؟",
	},
})

func buildQuestions(src map[string][]string) []Question {
	var out []Question
	for _, c := range questionCategories {
		for i, t := range src[c.Key] {
			out = append(out, Question{ID: c.Key + "-" + itoa(i+1), Category: c.Key, Text: t})
		}
	}
	return out
}

func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return itoa(i/10) + string(rune('0'+i%10))
}

// "How well do you know me?" questions: the answerer picks their own answer,
// the partner tries to guess it.

type KnowMeQuestion struct {
	ID      string   `json:"id"`
	Text    string   `json:"text"`
	Options []string `json:"options"`
}

var knowMeQuestions = []KnowMeQuestion{
	{"km-1", "تعطیلات ایده‌آلم کدام است؟", []string{"ساحل و دریا", "کوه و جنگل", "شهرگردی", "خانه و استراحت"}},
	{"km-2", "در یک روز بد، چه چیزی حالم را بهتر می‌کند؟", []string{"تنهایی و سکوت", "حرف‌زدن", "یک خوراکی خوشمزه", "بغل"}},
	{"km-3", "کدام نوشیدنی را بیشتر دوست دارم؟", []string{"چای", "قهوه", "دمنوش", "آبمیوه"}},
	{"km-4", "صبح‌ها معمولاً چطورم؟", []string{"پرانرژی", "خواب‌آلود", "بی‌حوصله تا قهوه", "بستگی دارد"}},
	{"km-5", "کدام ژانر فیلم را بیشتر دوست دارم؟", []string{"کمدی", "معمایی و جنایی", "عاشقانه", "علمی‌تخیلی"}},
	{"km-6", "زبان عشق اصلی من کدام است؟", []string{"کلمات محبت‌آمیز", "وقت باکیفیت", "هدیه", "لمس و آغوش"}},
	{"km-7", "اگر یک روز آزاد داشته باشم، احتمالاً…", []string{"تا لنگ ظهر می‌خوابم", "می‌روم بیرون", "سریال می‌بینم", "یک کار عقب‌افتاده انجام می‌دهم"}},
	{"km-8", "کدام فصل را بیشتر دوست دارم؟", []string{"بهار", "تابستان", "پاییز", "زمستان"}},
	{"km-9", "بیشتر از همه از چه چیزی می‌ترسم؟", []string{"ارتفاع", "تاریکی", "حشرات", "تنهایی"}},
	{"km-10", "غذای موردعلاقه‌ام بیشتر کدام دسته است؟", []string{"ایرانی سنتی", "فست‌فود", "ایتالیایی", "آسیایی"}},
	{"km-11", "در مهمانی‌ها معمولاً…", []string{"مرکز توجهم", "با چند نفر گپ می‌زنم", "زود خسته می‌شوم", "مسئول موسیقی‌ام"}},
	{"km-12", "بهترین هدیه برای من…", []string{"یک تجربه مشترک", "یک چیز کاربردی", "یک چیز دست‌ساز", "یک غافلگیری بزرگ"}},
	{"km-13", "وقتی عصبانی‌ام…", []string{"ساکت می‌شوم", "سریع حرفم را می‌زنم", "می‌روم قدم بزنم", "زود فراموش می‌کنم"}},
	{"km-14", "اگر یک حیوان بودم، کدام بودم؟", []string{"گربه", "سگ", "جغد", "دلفین"}},
	{"km-15", "سفر رؤیایی‌ام کجاست؟", []string{"ژاپن", "ایتالیا", "ایسلند", "یک جزیره گرمسیری"}},
	{"km-16", "کدام کار خانه را از همه کمتر دوست دارم؟", []string{"ظرف شستن", "اتوکشی", "جاروکشی", "خرید"}},
	{"km-17", "شیرینی موردعلاقه‌ام؟", []string{"شکلات", "بستنی", "کیک", "شیرینی سنتی"}},
	{"km-18", "در یک دیت، برایم مهم‌تر است که…", []string{"جای جدیدی برویم", "خوب گپ بزنیم", "غذای خوب بخوریم", "کلی بخندیم"}},
	{"km-19", "برای آرامش ترجیح می‌دهم…", []string{"موسیقی گوش بدهم", "کتاب بخوانم", "پیاده‌روی کنم", "بخوابم"}},
	{"km-20", "اگر یک‌شبه پولدار می‌شدم، اول…", []string{"سفر می‌رفتم", "خانه می‌خریدم", "به خانواده کمک می‌کردم", "سرمایه‌گذاری می‌کردم"}},
}

var knowMeByID = func() map[string]KnowMeQuestion {
	m := map[string]KnowMeQuestion{}
	for _, q := range knowMeQuestions {
		m[q.ID] = q
	}
	return m
}()
