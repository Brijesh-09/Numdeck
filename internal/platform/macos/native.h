// Native macOS services for NumDeck, implemented in native.m (Objective-C,
// manual reference counting). Every function is safe to call from any
// thread: AppKit work is dispatched to the main queue.
#ifndef NUMDECK_NATIVE_H
#define NUMDECK_NATIVE_H

#include <stdint.h>

// Marker stored in kCGEventSourceUserData of every event NumDeck posts, so
// its own event tap can ignore them ("NUMD").
#define ND_MARKER 0x4E554D44

// Permissions and app state
int nd_ax_trusted(int prompt);
void nd_app_activate(void);
int nd_macos_major(void);

// Synthesised input (needs Accessibility permission)
int nd_post_key(uint16_t code, int down, uint64_t flags);
int nd_post_text(const uint16_t *s, int n);
int nd_post_media(int nxkey);
int nd_set_clipboard(const char *utf8);
int nd_lock_screen(void);

// Keyboard event tap. nd_tap_run blocks the calling thread running a
// CFRunLoop until nd_tap_stop; it returns -1 if the tap cannot be created
// (no Accessibility permission).
int nd_tap_run(void);
void nd_tap_stop(void);

// Carbon global hotkeys (no permission needed). Returns an OSStatus.
int nd_hotkey_register(int id, uint32_t code, uint32_t mods);
void nd_hotkey_unregister(int id);

// Menu bar status item. menu is one item per line:
// tag \t checked \t enabled \t indent \t title  (tag -1 = separator)
void nd_status_set(int active, const char *tooltip, const char *menu);
void nd_status_remove(void);

// Overlay: the docked handle and the deck. json describes both (see
// overlay_darwin.go); events come back through ndGoOverlay.
void nd_overlay_render(const char *json);
void nd_overlay_hide(void);
char *nd_screens_json(void); // caller frees

void nd_notify(const char *title, const char *body);

// Reports the main window's visibility through ndGoWindowVisible whenever
// it changes (closed/hidden, minimised, app hidden, reopened).
void nd_watch_windows(void);

#endif
