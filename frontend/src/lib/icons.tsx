import {
  Activity, AppWindow, Bell, Bluetooth, Bookmark, Bot, BrainCircuit, Briefcase, Calculator, Calendar, Camera,
  ChevronLeft, ChevronRight, CircleDot, Clipboard, ClipboardCopy, Cloud, Code, Coffee, Container, Download, FileCode,
  Film, Folder, FolderOpen, Gamepad2, GitBranch, Globe, HardDrive, Headphones, Heart, House, Image, Keyboard, Laptop,
  LayoutGrid, Link, ListMusic, Lock, Mail, MessageSquare, Mic, MicOff, Minimize2, Monitor, Moon, Music, NotebookPen,
  Pencil, Play, Plus, Power, Printer, Radio, RefreshCw, Rocket, Save, Scissors, Search, Send, Settings, Share2,
  SkipBack, SkipForward, Smile, Sparkles, SquareTerminal, Star, Sun, TextCursorInput, Timer, Trash2, Tv, Upload,
  Users, Video, Volume1, Volume2, VolumeX, Wifi, Workflow, Zap, type LucideIcon,
} from "lucide-react";

// Curated icon set. Names match the Go presets and the overlay's glyph map
// (internal/overlay/overlay.go), so icons render both here and in the overlay.
export const ICONS: Record<string, LucideIcon> = {
  Globe, AppWindow, FolderOpen, Folder, SquareTerminal, FileCode, Code, Keyboard, Music, Monitor, TextCursorInput,
  ClipboardCopy, Clipboard, Timer, Mic, MicOff, Video, Mail, Calendar, NotebookPen, MessageSquare, Users, HardDrive,
  Calculator, Bot, Sparkles, Search, BrainCircuit, Camera, Scissors, CircleDot, LayoutGrid, Minimize2, Lock, Activity,
  Settings, ChevronRight, ChevronLeft, Plus, Bell, Play, SkipForward, SkipBack, Volume2, Volume1, VolumeX, Headphones,
  Tv, Film, ListMusic, Radio, Container, GitBranch, Rocket, Zap, Star, Heart, Coffee, Briefcase, House, Link, Image,
  Gamepad2, Laptop, Cloud, Send, Pencil, Smile, Download, Upload, RefreshCw, Power, Moon, Sun, Wifi, Bluetooth,
  Printer, Trash2, Save, Share2, Bookmark, Workflow,
};

export const ICON_NAMES = Object.keys(ICONS);

export function Icon({ name, className, style }: { name: string; className?: string; style?: React.CSSProperties }) {
  const C = ICONS[name] ?? Zap;
  return <C className={className} style={style} aria-hidden />;
}
