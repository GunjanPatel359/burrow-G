package theme

// Tone is one palette color at the two depths a palette controls. At 16
// colors and without color, the shared looks in looks.go are used instead.
type Tone struct {
	Hex  string // truecolor, "#rrggbb"
	X256 uint8  // xterm 256 index, 16..255, picked per theme to keep contrast
}

// Palette is the set of colors a theme is built from. Every theme fills every
// slot; theme_test.go checks the contrast of each pair a slot is drawn on.
type Palette struct {
	Text             Tone // titles, values
	Muted            Tone // secondary text, hints, timestamps
	Border           Tone // rules and the dialog frame
	Accent           Tone // the theme's one color: headers, marker, stars, matches, keys in hints
	Success          Tone
	Warning          Tone // busy spinner
	Error            Tone
	Selected         Tone // selected row background, focused pane
	SelectedInactive Tone // selected row background, unfocused pane
	Surface          Tone // dialog and command bar suggestions background
	Background       Tone // the whole window, while burrow-G runs
}

const (
	Default      = "tokyo-night"
	DefaultLight = "catppuccin-latte"
)

// palettes holds every theme. Colors marked "was" were nudged from the
// upstream value to reach the minimum contrast. Add a theme by adding an entry
// here, then run the theme tests.
var palettes = map[string]Palette{
	"ayu-mirage": {
		Text:             Tone{"#cbccc6", 252},
		Muted:            Tone{"#868f9e", 246}, // was #707a8c
		Border:           Tone{"#707a8c", 244},
		Accent:           Tone{"#73d0ff", 117},
		Success:          Tone{"#bae67e", 149},
		Warning:          Tone{"#ffd580", 222},
		Error:            Tone{"#f28779", 210},
		Selected:         Tone{"#2a3a4b", 237},
		SelectedInactive: Tone{"#292e39", 236},
		Surface:          Tone{"#273141", 236},
		Background:       Tone{"#1f2430", 235},
	},
	"catppuccin-latte": {
		Text:             Tone{"#4c4f69", 239},
		Muted:            Tone{"#5d6378", 60}, // was #9ca0b0
		Border:           Tone{"#787d93", 244},
		Accent:           Tone{"#2b57b0", 25}, // was #1e66f5
		Success:          Tone{"#226f0f", 22}, // was #40a02b
		Warning:          Tone{"#7d4f10", 94}, // was #df8e1d
		Error:            Tone{"#b02a3a", 124},
		Selected:         Tone{"#d6ddec", 253},
		SelectedInactive: Tone{"#e5e7ed", 254},
		Surface:          Tone{"#e4e7ed", 254},
		Background:       Tone{"#eff1f5", 231},
	},
	"catppuccin-mocha": {
		Text:             Tone{"#cdd6f4", 189},
		Muted:            Tone{"#9093a6", 246}, // was #6c7086
		Border:           Tone{"#72778e", 103},
		Accent:           Tone{"#8fb8fa", 111}, // was #89b4fa
		Success:          Tone{"#a6e3a1", 150},
		Warning:          Tone{"#f9e2af", 223},
		Error:            Tone{"#f38ba8", 211},
		Selected:         Tone{"#2d3249", 236},
		SelectedInactive: Tone{"#29293a", 235},
		Surface:          Tone{"#2e2e40", 235},
		Background:       Tone{"#1e1e2e", 234},
	},
	"cheesecake": { // from monkeytype's cheesecake
		Text:             Tone{"#3a3335", 237},
		Muted:            Tone{"#825867", 95},
		Border:           Tone{"#95707d", 244},
		Accent:           Tone{"#8e2949", 89},
		Success:          Tone{"#12661f", 22},
		Warning:          Tone{"#8e2949", 89},
		Error:            Tone{"#006e04", 22},
		Selected:         Tone{"#ebd6cc", 253},
		SelectedInactive: Tone{"#eee5d5", 254},
		Surface:          Tone{"#f0e6d1", 254},
		Background:       Tone{"#f9f0df", 255},
	},
	"cocoa": { // made for burrow-G
		Text:             Tone{"#e2d6c2", 188},
		Muted:            Tone{"#a69585", 246},
		Border:           Tone{"#88796e", 244},
		Accent:           Tone{"#dba569", 179},
		Success:          Tone{"#8cb278", 108},
		Warning:          Tone{"#dba569", 179},
		Error:            Tone{"#ec837b", 174},
		Selected:         Tone{"#453526", 237},
		SelectedInactive: Tone{"#3a2f26", 236},
		Surface:          Tone{"#3a2d25", 236},
		Background:       Tone{"#2f241c", 235},
	},
	"dracula": {
		Text:             Tone{"#f8f8f2", 231},
		Muted:            Tone{"#8693b9", 110}, // was #6272a4
		Border:           Tone{"#707eac", 103},
		Accent:           Tone{"#caa8fa", 183}, // was #bd93f9
		Success:          Tone{"#50fa7b", 84},
		Warning:          Tone{"#f1fa8c", 228},
		Error:            Tone{"#ff5555", 203},
		Selected:         Tone{"#3d3a4f", 237},
		SelectedInactive: Tone{"#343641", 237},
		Surface:          Tone{"#333644", 236},
		Background:       Tone{"#282a36", 235},
	},
	"everblush": { // from monkeytype's everblush
		Text:             Tone{"#dadada", 253},
		Muted:            Tone{"#898e8d", 245},
		Border:           Tone{"#838887", 102},
		Accent:           Tone{"#8ccf7e", 114},
		Success:          Tone{"#83d185", 114},
		Warning:          Tone{"#8ccf7e", 114},
		Error:            Tone{"#e57474", 174},
		Selected:         Tone{"#24322a", 236},
		SelectedInactive: Tone{"#202629", 235},
		Surface:          Tone{"#22292c", 235},
		Background:       Tone{"#141b1e", 234},
	},
	"everforest-dark": {
		Text:             Tone{"#d3c6aa", 187},
		Muted:            Tone{"#96a199", 247}, // was #859289
		Border:           Tone{"#859289", 245},
		Accent:           Tone{"#9dcbc5", 152}, // was #7fbbb3
		Success:          Tone{"#a7c080", 150},
		Warning:          Tone{"#dcbf84", 222}, // was #dbbc7f
		Error:            Tone{"#e67e80", 210},
		Selected:         Tone{"#3c494d", 238},
		SelectedInactive: Tone{"#373e42", 237},
		Surface:          Tone{"#374147", 237},
		Background:       Tone{"#2d353b", 236},
	},
	"github-dark": {
		Text:             Tone{"#c9d1d9", 252},
		Muted:            Tone{"#8b949e", 246},
		Border:           Tone{"#8b949e", 246},
		Accent:           Tone{"#58a6ff", 75},
		Success:          Tone{"#3fb950", 77},
		Warning:          Tone{"#d29922", 136},
		Error:            Tone{"#f85149", 203},
		Selected:         Tone{"#172435", 235},
		SelectedInactive: Tone{"#181d23", 234},
		Surface:          Tone{"#151920", 233},
		Background:       Tone{"#0d1117", 232},
	},
	"github-light": {
		Text:             Tone{"#24292f", 235},
		Muted:            Tone{"#5d666f", 241},
		Border:           Tone{"#6e7781", 243},
		Accent:           Tone{"#2060b5", 25},
		Success:          Tone{"#007129", 22},
		Warning:          Tone{"#875700", 94}, // was #9a6700
		Error:            Tone{"#b22d31", 124},
		Selected:         Tone{"#d8e0eb", 254},
		SelectedInactive: Tone{"#e7e7e7", 254},
		Surface:          Tone{"#e1ebef", 254},
		Background:       Tone{"#f3f3f3", 255},
	},
	"gruvbox-dark": {
		Text:             Tone{"#ebdbb2", 187},
		Muted:            Tone{"#a29588", 247}, // was #928374
		Border:           Tone{"#928374", 102},
		Accent:           Tone{"#a6bfb5", 152}, // was #83a598
		Success:          Tone{"#b8bb26", 142},
		Warning:          Tone{"#fabd2f", 214},
		Error:            Tone{"#fb533f", 203}, // was #fb4934
		Selected:         Tone{"#383c3a", 237},
		SelectedInactive: Tone{"#343330", 236},
		Surface:          Tone{"#383534", 236},
		Background:       Tone{"#282828", 235},
	},
	"hanok": { // from monkeytype's hanok
		Text:             Tone{"#393b3b", 237},
		Muted:            Tone{"#6d5340", 240},
		Border:           Tone{"#876c59", 95},
		Accent:           Tone{"#513a2a", 238},
		Success:          Tone{"#214a23", 238},
		Warning:          Tone{"#513a2a", 238},
		Error:            Tone{"#a11e34", 124},
		Selected:         Tone{"#d1c9b9", 251},
		SelectedInactive: Tone{"#dad4c5", 188},
		Surface:          Tone{"#e0d2c1", 188},
		Background:       Tone{"#e4dece", 253},
	},
	"iceberg-dark": { // from monkeytype's iceberg_dark
		Text:             Tone{"#c6c8d1", 251},
		Muted:            Tone{"#868ba5", 103},
		Border:           Tone{"#6b7089", 243},
		Accent:           Tone{"#84a0c6", 110},
		Success:          Tone{"#7fab7f", 108},
		Warning:          Tone{"#84a0c6", 110},
		Error:            Tone{"#e27878", 174},
		Selected:         Tone{"#242a36", 235},
		SelectedInactive: Tone{"#21232c", 235},
		Surface:          Tone{"#232531", 235},
		Background:       Tone{"#161821", 234},
	},
	"iceberg-light": { // from monkeytype's iceberg_light
		Text:             Tone{"#33374c", 237},
		Muted:            Tone{"#5b5f70", 59},
		Border:           Tone{"#74788a", 243},
		Accent:           Tone{"#2d539e", 25},
		Success:          Tone{"#176922", 22},
		Warning:          Tone{"#2d539e", 25},
		Error:            Tone{"#a42b59", 125},
		Selected:         Tone{"#d0d6e2", 253},
		SelectedInactive: Tone{"#dddee2", 253},
		Surface:          Tone{"#dcdeeb", 253},
		Background:       Tone{"#e8e9ec", 255},
	},
	"kanagawa": {
		Text:             Tone{"#dcd7ba", 187},
		Muted:            Tone{"#9a9991", 145}, // was #727169
		Border:           Tone{"#7b7a71", 244},
		Accent:           Tone{"#a7bce4", 153}, // was #7e9cd8
		Success:          Tone{"#98bb6c", 107},
		Warning:          Tone{"#e6c384", 222},
		Error:            Tone{"#e46876", 167},
		Selected:         Tone{"#313340", 236},
		SelectedInactive: Tone{"#2a2a31", 235},
		Surface:          Tone{"#253241", 236},
		Background:       Tone{"#1f1f28", 234},
	},
	"lavender": { // from monkeytype's muted
		Text:             Tone{"#dcdcdc", 253},
		Muted:            Tone{"#9faabb", 248},
		Border:           Tone{"#939eae", 247},
		Accent:           Tone{"#c5b4e3", 182},
		Success:          Tone{"#9ecc9e", 115},
		Warning:          Tone{"#c5b4e3", 182},
		Error:            Tone{"#edc1cd", 252},
		Selected:         Tone{"#48464c", 238},
		SelectedInactive: Tone{"#3f3f3f", 238},
		Surface:          Tone{"#454545", 238},
		Background:       Tone{"#353535", 237},
	},
	"lil-dragon": { // from monkeytype's lil_dragon
		Text:             Tone{"#212b42", 236},
		Muted:            Tone{"#675579", 60},
		Border:           Tone{"#7e6f8d", 96},
		Accent:           Tone{"#6944a5", 91},
		Success:          Tone{"#146620", 22},
		Warning:          Tone{"#6b42aa", 91},
		Error:            Tone{"#90376b", 125},
		Selected:         Tone{"#dacde5", 252},
		SelectedInactive: Tone{"#dfd6e5", 253},
		Surface:          Tone{"#e3d6e9", 253},
		Background:       Tone{"#ebe1ef", 254},
	},
	"lilac-mist": { // from monkeytype's lilac_mist
		Text:             Tone{"#4e3649", 237},
		Muted:            Tone{"#815a71", 96},
		Border:           Tone{"#967588", 244},
		Accent:           Tone{"#a03b77", 125},
		Success:          Tone{"#207029", 22},
		Warning:          Tone{"#a33678", 125},
		Error:            Tone{"#b22d2f", 124},
		Selected:         Tone{"#ebdae5", 254},
		SelectedInactive: Tone{"#ece7eb", 254},
		Surface:          Tone{"#f3e3f5", 254},
		Background:       Tone{"#f6f2f5", 255},
	},
	"luna": { // from monkeytype's luna
		Text:             Tone{"#fbdfe7", 224},
		Muted:            Tone{"#9c8bb3", 139},
		Border:           Tone{"#7e7190", 244},
		Accent:           Tone{"#f57699", 204},
		Success:          Tone{"#6ebb71", 107},
		Warning:          Tone{"#f57699", 204},
		Error:            Tone{"#efc050", 214},
		Selected:         Tone{"#3d293c", 236},
		SelectedInactive: Tone{"#2e2a39", 236},
		Surface:          Tone{"#2d2838", 236},
		Background:       Tone{"#211e2e", 234},
	},
	"monokai": {
		Text:             Tone{"#f8f8f2", 231},
		Muted:            Tone{"#98947f", 246}, // was #75715e
		Border:           Tone{"#827e69", 101},
		Accent:           Tone{"#66d9ef", 81},
		Success:          Tone{"#a6e22e", 148},
		Warning:          Tone{"#e6db74", 185},
		Error:            Tone{"#fa4989", 204}, // was #f92672
		Selected:         Tone{"#2f3f3d", 237},
		SelectedInactive: Tone{"#34342e", 236},
		Surface:          Tone{"#35352d", 236},
		Background:       Tone{"#272822", 235},
	},
	"moonlight": { // from monkeytype's moonlight
		Text:             Tone{"#ccccb5", 251},
		Muted:            Tone{"#8291b0", 103},
		Border:           Tone{"#677693", 243},
		Accent:           Tone{"#c69f68", 144},
		Success:          Tone{"#84b585", 108},
		Warning:          Tone{"#c69f68", 144},
		Error:            Tone{"#f26868", 203},
		Selected:         Tone{"#2f3030", 236},
		SelectedInactive: Tone{"#242930", 235},
		Surface:          Tone{"#141a22", 234},
		Background:       Tone{"#191f28", 234},
	},
	"nord": {
		Text:             Tone{"#d8dee9", 253},
		Muted:            Tone{"#8e99ae", 247}, // was #616e88
		Border:           Tone{"#7b88a1", 103},
		Accent:           Tone{"#8fc4d3", 152}, // was #88c0d0
		Success:          Tone{"#a3be8c", 108},
		Warning:          Tone{"#ebcb8b", 222},
		Error:            Tone{"#cf888f", 174}, // was #bf616a
		Selected:         Tone{"#3b4753", 238},
		SelectedInactive: Tone{"#383e4a", 237},
		Surface:          Tone{"#363e4c", 237},
		Background:       Tone{"#2e3440", 235},
	},
	"nord-light": { // from monkeytype's nord_light
		Text:             Tone{"#2e5655", 23},
		Muted:            Tone{"#57637d", 60},
		Border:           Tone{"#6a7791", 243},
		Accent:           Tone{"#3c6566", 59},
		Success:          Tone{"#3e6840", 58},
		Warning:          Tone{"#3c6566", 59},
		Error:            Tone{"#9b414c", 95},
		Selected:         Tone{"#d5dde2", 253},
		SelectedInactive: Tone{"#e1e6ea", 254},
		Surface:          Tone{"#dfe5f0", 254},
		Background:       Tone{"#eceff4", 255},
	},
	"olivia": { // from monkeytype's olivia
		Text:             Tone{"#e8e5e3", 254},
		Muted:            Tone{"#9c8a8a", 245},
		Border:           Tone{"#806f6e", 243},
		Accent:           Tone{"#deaf9d", 181},
		Success:          Tone{"#9bc99c", 115},
		Warning:          Tone{"#deaf9d", 181},
		Error:            Tone{"#d7777f", 174},
		Selected:         Tone{"#352e2e", 236},
		SelectedInactive: Tone{"#282729", 235},
		Surface:          Tone{"#262223", 235},
		Background:       Tone{"#1c1b1d", 234},
	},
	"one-dark": {
		Text:             Tone{"#abb2bf", 249},
		Muted:            Tone{"#888f9d", 246}, // was #5c6370
		Border:           Tone{"#767f8f", 244},
		Accent:           Tone{"#70b7f1", 117}, // was #61afef
		Success:          Tone{"#98c379", 150},
		Warning:          Tone{"#e5c07b", 179},
		Error:            Tone{"#e17079", 210}, // was #e06c75
		Selected:         Tone{"#313e4d", 237},
		SelectedInactive: Tone{"#30343c", 236},
		Surface:          Tone{"#313640", 236},
		Background:       Tone{"#282c34", 235},
	},
	"rose-pine": {
		Text:             Tone{"#e0def4", 189},
		Muted:            Tone{"#706c88", 103}, // was #6e6a86
		Border:           Tone{"#6e6a86", 60},
		Accent:           Tone{"#c4a7e7", 183},
		Success:          Tone{"#3a8aaa", 31}, // was #31748f
		Warning:          Tone{"#f6c177", 222},
		Error:            Tone{"#eb6f92", 168},
		Selected:         Tone{"#282436", 235},
		SelectedInactive: Tone{"#252330", 235},
		Surface:          Tone{"#1e1c2d", 233},
		Background:       Tone{"#191724", 232},
	},
	"rose-pine-dawn": {
		Text:             Tone{"#524e6a", 239},
		Muted:            Tone{"#686278", 60}, // was #9893a5
		Border:           Tone{"#827c90", 244},
		Accent:           Tone{"#6d5786", 24}, // was #907aa9
		Success:          Tone{"#256781", 24},
		Warning:          Tone{"#89550e", 94}, // was #ea9d34
		Error:            Tone{"#9b435f", 95}, // was #b4637a
		Selected:         Tone{"#e6dede", 254},
		SelectedInactive: Tone{"#eee8e3", 255},
		Surface:          Tone{"#ede8e3", 254},
		Background:       Tone{"#f8f2eb", 255},
	},
	"serika-dark": { // from monkeytype's serika_dark
		Text:             Tone{"#d1d0c5", 252},
		Muted:            Tone{"#a5a8ab", 248},
		Border:           Tone{"#888a8d", 245},
		Accent:           Tone{"#e2b714", 178},
		Success:          Tone{"#84d287", 114},
		Warning:          Tone{"#e2b714", 178},
		Error:            Tone{"#ff969c", 210},
		Selected:         Tone{"#494532", 238},
		SelectedInactive: Tone{"#3c3d40", 237},
		Surface:          Tone{"#2c2e31", 236},
		Background:       Tone{"#323437", 236},
	},
	"solarized-dark": {
		Text:             Tone{"#8b9b9d", 247}, // was #839496
		Muted:            Tone{"#657e86", 66},  // was #586e75
		Border:           Tone{"#5f777e", 66},
		Accent:           Tone{"#479fde", 75}, // was #268bd2
		Success:          Tone{"#859900", 106},
		Warning:          Tone{"#c09200", 136}, // was #b58900
		Error:            Tone{"#e56562", 167}, // was #dc322f
		Selected:         Tone{"#063545", 236},
		SelectedInactive: Tone{"#08323c", 236},
		Surface:          Tone{"#032f3b", 236},
		Background:       Tone{"#002b36", 234},
	},
	"solarized-light": {
		Text:             Tone{"#42545b", 239}, // was #657b83
		Muted:            Tone{"#576868", 241}, // was #93a1a1
		Border:           Tone{"#718282", 244},
		Accent:           Tone{"#12659c", 24},  // was #268bd2
		Success:          Tone{"#5a6800", 58},  // was #859900
		Warning:          Tone{"#7c5c00", 94},  // was #b58900
		Error:            Tone{"#b32f29", 124}, // was #dc322f
		Selected:         Tone{"#dce1d8", 253},
		SelectedInactive: Tone{"#efe9d9", 255},
		Surface:          Tone{"#f0e9d6", 255},
		Background:       Tone{"#faf3e1", 255},
	},
	"tokyo-night": {
		Text:             Tone{"#c0caf5", 189},
		Muted:            Tone{"#737ca7", 103}, // was #565f89
		Border:           Tone{"#626d9d", 103},
		Accent:           Tone{"#7aa2f7", 111},
		Success:          Tone{"#9ece6a", 149},
		Warning:          Tone{"#e0af68", 179},
		Error:            Tone{"#f7768e", 211},
		Selected:         Tone{"#262d41", 236},
		SelectedInactive: Tone{"#242632", 235},
		Surface:          Tone{"#20253a", 235},
		Background:       Tone{"#1a1b26", 234},
	},
}
