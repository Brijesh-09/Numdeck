package overlay

// symbols maps the Lucide icon names used by the UI to SF Symbols for the
// macOS overlay.
var symbols = map[string]string{
	"Globe": "globe", "AppWindow": "macwindow", "FolderOpen": "folder", "Folder": "folder.fill",
	"SquareTerminal": "terminal", "FileCode": "doc.text", "Code": "chevron.left.forwardslash.chevron.right",
	"Keyboard": "keyboard", "Music": "music.note", "Monitor": "display", "TextCursorInput": "character.cursor.ibeam",
	"ClipboardCopy": "doc.on.clipboard", "Clipboard": "list.clipboard", "Timer": "timer", "Mic": "mic",
	"MicOff": "mic.slash", "Video": "video", "Mail": "envelope", "Calendar": "calendar", "NotebookPen": "note.text",
	"MessageSquare": "message", "Users": "person.2", "HardDrive": "externaldrive", "Calculator": "plus.forwardslash.minus",
	"Bot": "bubble.left.and.text.bubble.right", "Sparkles": "sparkles", "Search": "magnifyingglass", "BrainCircuit": "brain",
	"Camera": "camera", "Scissors": "scissors", "CircleDot": "record.circle", "LayoutGrid": "square.grid.2x2",
	"Minimize2": "arrow.down.right.and.arrow.up.left", "Lock": "lock", "Activity": "waveform.path.ecg",
	"Settings": "gearshape", "ChevronRight": "chevron.right", "ChevronLeft": "chevron.left", "Plus": "plus",
	"Bell": "bell", "Play": "playpause", "SkipForward": "forward.end", "SkipBack": "backward.end",
	"Volume2": "speaker.wave.3", "Volume1": "speaker.wave.1", "VolumeX": "speaker.slash", "Headphones": "headphones",
	"Tv": "tv", "Film": "film", "ListMusic": "music.note.list", "Radio": "radio", "Container": "shippingbox",
	"GitBranch": "arrow.triangle.branch", "Rocket": "paperplane", "Zap": "bolt", "Star": "star", "Heart": "heart",
	"Coffee": "cup.and.saucer", "Briefcase": "briefcase", "House": "house", "Link": "link", "Image": "photo",
	"Gamepad2": "gamecontroller", "Laptop": "laptopcomputer", "Cloud": "cloud", "Send": "paperplane.fill",
	"Pencil": "pencil", "Smile": "face.smiling", "Download": "arrow.down.circle", "Upload": "arrow.up.circle",
	"RefreshCw": "arrow.clockwise", "Power": "power", "Moon": "moon", "Sun": "sun.max", "Wifi": "wifi",
	"Bluetooth": "dot.radiowaves.left.and.right", "Printer": "printer", "Trash2": "trash", "Save": "square.and.arrow.down",
	"Share2": "square.and.arrow.up", "Bookmark": "bookmark", "Workflow": "point.3.connected.trianglepath.dotted",
}

// Symbol returns the SF Symbol name for a Lucide icon name, or "".
func Symbol(name string) string { return symbols[name] }
