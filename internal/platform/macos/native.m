// Native macOS services for NumDeck. Compiled by cgo (manual reference
// counting). See native.h for the contract.
#import <objc/runtime.h>
#import <Cocoa/Cocoa.h>
#import <Carbon/Carbon.h>
#import <ApplicationServices/ApplicationServices.h>
#import <UserNotifications/UserNotifications.h>
#include <dlfcn.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include "native.h"

// Go callbacks (exported in macos.go).
extern int ndGoKey(int code, int down, int autorepeat, uint64_t flags, int64_t userData);
extern void ndGoFlags(uint64_t flags, int64_t userData);
extern void ndGoTapDisabled(void);
extern void ndGoHotkey(int id);
extern void ndGoMenu(int tag);
extern void ndGoOverlay(int kind, double a, double b);
extern void ndGoWindowVisible(int v);

static void onMain(dispatch_block_t b) {
    if ([NSThread isMainThread]) {
        b();
    } else {
        dispatch_async(dispatch_get_main_queue(), b);
    }
}

// onMainWait runs b on the main thread and waits up to 2 s; returns 0 on
// timeout (the main thread is busy), 1 otherwise.
static int onMainWait(dispatch_block_t b) {
    if ([NSThread isMainThread]) {
        b();
        return 1;
    }
    dispatch_semaphore_t done = dispatch_semaphore_create(0);
    dispatch_async(dispatch_get_main_queue(), ^{
        b();
        dispatch_semaphore_signal(done);
    });
    long r = dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 2 * NSEC_PER_SEC));
    dispatch_release(done);
    return r == 0;
}

static NSString *str(const char *s) { return s ? [NSString stringWithUTF8String:s] : @""; }

// ---------------------------------------------------------------------------
// Permissions and app state

int nd_ax_trusted(int prompt) {
    @autoreleasepool {
        NSDictionary *opts = @{(__bridge id)kAXTrustedCheckOptionPrompt : @(prompt ? YES : NO)};
        return AXIsProcessTrustedWithOptions((__bridge CFDictionaryRef)opts) ? 1 : 0;
    }
}

void nd_app_activate(void) {
    onMain(^{
        [NSApp unhide:nil];
        [NSApp activateIgnoringOtherApps:YES];
    });
}

int nd_macos_major(void) {
    return (int)[[NSProcessInfo processInfo] operatingSystemVersion].majorVersion;
}

// ---------------------------------------------------------------------------
// Synthesised input

int nd_post_key(uint16_t code, int down, uint64_t flags) {
    CGEventRef e = CGEventCreateKeyboardEvent(NULL, (CGKeyCode)code, down ? true : false);
    if (!e) return -1;
    CGEventSetFlags(e, (CGEventFlags)flags);
    CGEventSetIntegerValueField(e, kCGEventSourceUserData, ND_MARKER);
    CGEventPost(kCGHIDEventTap, e);
    CFRelease(e);
    return 0;
}

int nd_post_text(const uint16_t *s, int n) {
    // Quartz accepts at most 20 UTF-16 units per event.
    for (int i = 0; i < n; i += 20) {
        int k = n - i < 20 ? n - i : 20;
        for (int down = 1; down >= 0; down--) {
            CGEventRef e = CGEventCreateKeyboardEvent(NULL, 0, down ? true : false);
            if (!e) return -1;
            CGEventSetFlags(e, 0);
            CGEventKeyboardSetUnicodeString(e, (UniCharCount)k, (const UniChar *)(s + i));
            CGEventSetIntegerValueField(e, kCGEventSourceUserData, ND_MARKER);
            CGEventPost(kCGHIDEventTap, e);
            CFRelease(e);
        }
        usleep(4000);
    }
    return 0;
}

int nd_post_media(int key) {
    @autoreleasepool {
        for (int down = 1; down >= 0; down--) {
            NSEvent *ev = [NSEvent otherEventWithType:NSEventTypeSystemDefined
                                             location:NSZeroPoint
                                        modifierFlags:(down ? 0xa00 : 0xb00)
                                            timestamp:0
                                         windowNumber:0
                                              context:nil
                                              subtype:8
                                                data1:((key << 16) | ((down ? 0xa : 0xb) << 8))
                                                data2:-1];
            if (!ev) return -1;
            CGEventRef ce = [ev CGEvent];
            CGEventSetIntegerValueField(ce, kCGEventSourceUserData, ND_MARKER);
            CGEventPost(kCGHIDEventTap, ce);
        }
    }
    return 0;
}

int nd_set_clipboard(const char *utf8) {
    @autoreleasepool {
        NSPasteboard *pb = [NSPasteboard generalPasteboard];
        [pb clearContents];
        return [pb setString:str(utf8) forType:NSPasteboardTypeString] ? 0 : -1;
    }
}

int nd_lock_screen(void) {
    // SACLockScreenImmediate locks without needing Accessibility. It lives in
    // a private framework, so look it up at run time and let the caller fall
    // back to the Ctrl+Cmd+Q shortcut if it is missing.
    static void (*lockFn)(void);
    static int looked;
    if (!looked) {
        looked = 1;
        void *h = dlopen("/System/Library/PrivateFrameworks/login.framework/Versions/Current/login", RTLD_LAZY);
        if (h) lockFn = (void (*)(void))dlsym(h, "SACLockScreenImmediate");
    }
    if (!lockFn) return -1;
    lockFn();
    return 0;
}

// ---------------------------------------------------------------------------
// Keyboard event tap

static CFMachPortRef gTap;
static CFRunLoopRef gTapLoop;

static CGEventRef tapCallback(CGEventTapProxy proxy, CGEventType type, CGEventRef ev, void *ref) {
    switch (type) {
    case kCGEventTapDisabledByTimeout:
    case kCGEventTapDisabledByUserInput:
        // macOS disables a tap whose callback is too slow; turn it back on.
        if (gTap) CGEventTapEnable(gTap, true);
        ndGoTapDisabled();
        return ev;
    case kCGEventFlagsChanged:
        ndGoFlags(CGEventGetFlags(ev), CGEventGetIntegerValueField(ev, kCGEventSourceUserData));
        return ev;
    case kCGEventKeyDown:
    case kCGEventKeyUp: {
        int code = (int)CGEventGetIntegerValueField(ev, kCGKeyboardEventKeycode);
        int rep = (int)CGEventGetIntegerValueField(ev, kCGKeyboardEventAutorepeat);
        int64_t ud = CGEventGetIntegerValueField(ev, kCGEventSourceUserData);
        if (ndGoKey(code, type == kCGEventKeyDown, rep, CGEventGetFlags(ev), ud)) {
            return NULL; // swallowed
        }
        return ev;
    }
    default:
        return ev;
    }
}

int nd_tap_run(void) {
    CGEventMask mask = CGEventMaskBit(kCGEventKeyDown) | CGEventMaskBit(kCGEventKeyUp) |
                       CGEventMaskBit(kCGEventFlagsChanged);
    CFMachPortRef tap = CGEventTapCreate(kCGSessionEventTap, kCGHeadInsertEventTap, kCGEventTapOptionDefault,
                                         mask, tapCallback, NULL);
    if (!tap) return -1;
    CFRunLoopSourceRef src = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, tap, 0);
    CFRunLoopRef loop = CFRunLoopGetCurrent();
    CFRetain(loop);
    CFRunLoopAddSource(loop, src, kCFRunLoopCommonModes);
    gTap = tap;
    gTapLoop = loop;
    CGEventTapEnable(tap, true);
    CFRunLoopRun();
    CGEventTapEnable(tap, false);
    CFRunLoopRemoveSource(loop, src, kCFRunLoopCommonModes);
    CFRelease(src);
    CFMachPortInvalidate(tap);
    gTap = NULL;
    gTapLoop = NULL;
    CFRelease(tap);
    CFRelease(loop);
    return 0;
}

void nd_tap_stop(void) {
    CFRunLoopRef loop = gTapLoop;
    if (loop) CFRunLoopStop(loop);
}

// ---------------------------------------------------------------------------
// Carbon hotkeys

#define ND_MAX_HOTKEYS 256
static EventHotKeyRef gHotkeys[ND_MAX_HOTKEYS];
static int gHotkeyHandler;

static OSStatus hotkeyHandler(EventHandlerCallRef next, EventRef ev, void *ud) {
    EventHotKeyID hid;
    if (GetEventParameter(ev, kEventParamDirectObject, typeEventHotKeyID, NULL, sizeof(hid), NULL, &hid) == noErr) {
        ndGoHotkey((int)hid.id);
    }
    return noErr;
}

int nd_hotkey_register(int id, uint32_t code, uint32_t mods) {
    if (id <= 0 || id >= ND_MAX_HOTKEYS) return -50; // paramErr
    __block OSStatus st = noErr;
    int ok = onMainWait(^{
        if (!gHotkeyHandler) {
            EventTypeSpec spec = {kEventClassKeyboard, kEventHotKeyPressed};
            InstallApplicationEventHandler(NewEventHandlerUPP(hotkeyHandler), 1, &spec, NULL, NULL);
            gHotkeyHandler = 1;
        }
        if (gHotkeys[id]) {
            UnregisterEventHotKey(gHotkeys[id]);
            gHotkeys[id] = NULL;
        }
        EventHotKeyID hid = {'NUMD', (UInt32)id};
        EventHotKeyRef ref = NULL;
        st = RegisterEventHotKey(code, mods, hid, GetApplicationEventTarget(), 0, &ref);
        if (st == noErr) gHotkeys[id] = ref;
    });
    return ok ? (int)st : -1;
}

void nd_hotkey_unregister(int id) {
    if (id <= 0 || id >= ND_MAX_HOTKEYS) return;
    onMainWait(^{
        if (gHotkeys[id]) {
            UnregisterEventHotKey(gHotkeys[id]);
            gHotkeys[id] = NULL;
        }
    });
}

// ---------------------------------------------------------------------------
// Menu bar status item

@interface NDMenuTarget : NSObject
- (void)pick:(NSMenuItem *)item;
@end

@implementation NDMenuTarget
- (void)pick:(NSMenuItem *)item {
    ndGoMenu((int)item.tag);
}
@end

static NSStatusItem *gStatus;
static NDMenuTarget *gMenuTarget;

void nd_status_set(int active, const char *tooltip, const char *menu) {
    NSString *tip = [str(tooltip) retain];
    NSString *spec = [str(menu) retain];
    onMain(^{
        @autoreleasepool {
            if (!gStatus) {
                gStatus = [[[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength] retain];
                gMenuTarget = [[NDMenuTarget alloc] init];
            }
            NSImage *img = nil;
            if (@available(macOS 11.0, *)) {
                img = [NSImage imageWithSystemSymbolName:(active ? @"square.grid.3x3.fill" : @"square.grid.3x3")
                                accessibilityDescription:@"NumDeck"];
            }
            if (img) {
                [img setTemplate:YES];
                gStatus.button.image = img;
                gStatus.button.title = @"";
            } else {
                gStatus.button.title = @"▦";
            }
            gStatus.button.toolTip = tip;
            gStatus.button.alphaValue = active ? 1.0 : 0.55;

            NSMenu *m = [[[NSMenu alloc] initWithTitle:@"NumDeck"] autorelease];
            m.autoenablesItems = NO;
            for (NSString *line in [spec componentsSeparatedByString:@"\n"]) {
                if (line.length == 0) continue;
                NSArray *f = [line componentsSeparatedByString:@"\t"];
                if (f.count < 5) continue;
                int tag = [f[0] intValue];
                if (tag < 0) {
                    [m addItem:[NSMenuItem separatorItem]];
                    continue;
                }
                NSMenuItem *it = [[[NSMenuItem alloc] initWithTitle:f[4] action:@selector(pick:) keyEquivalent:@""] autorelease];
                it.target = gMenuTarget;
                it.tag = tag;
                it.state = [f[1] intValue] ? NSControlStateValueOn : NSControlStateValueOff;
                it.enabled = [f[2] intValue] ? YES : NO;
                it.indentationLevel = [f[3] intValue];
                [m addItem:it];
            }
            gStatus.menu = m;
        }
        [tip release];
        [spec release];
    });
}

void nd_status_remove(void) {
    onMainWait(^{
        if (gStatus) {
            [[NSStatusBar systemStatusBar] removeStatusItem:gStatus];
            [gStatus release];
            gStatus = nil;
        }
    });
}

// ---------------------------------------------------------------------------
// Overlay: the docked handle and the deck. Go sends one JSON model with
// both rectangles in y-down desktop points; these views draw it and report
// clicks, drags and resizes back through ndGoOverlay.

enum { ndEvHandleClick = 1, ndEvDrop = 2, ndEvRun = 3, ndEvResize = 4, ndEvClose = 5 };
static const CGFloat ndBaseW = 228, ndBaseH = 212; // = overlay.BaseW/BaseH

@interface NDPanel : NSPanel
@end

@implementation NDPanel
- (BOOL)canBecomeKeyWindow { return NO; }
- (BOOL)canBecomeMainWindow { return NO; }
@end

// Height of the main display: converts y-down desktop points to Cocoa's
// y-up screen coordinates.
static CGFloat mainHeight(void) {
    NSArray<NSScreen *> *screens = [NSScreen screens];
    return screens.count ? screens[0].frame.size.height : 0;
}

static NSRect fromDesk(double x, double y, double w, double h) { return NSMakeRect(x, mainHeight() - y - h, w, h); }

static NSColor *rgb(int r, int g, int b) { return [NSColor colorWithSRGBRed:r / 255.0 green:g / 255.0 blue:b / 255.0 alpha:1]; }

static NSColor *hexColor(NSString *s) {
    unsigned v = 0x8b5cf6;
    if ([s isKindOfClass:[NSString class]] && s.length == 7 && [s hasPrefix:@"#"]) {
        [[NSScanner scannerWithString:[s substringFromIndex:1]] scanHexInt:&v];
    }
    return rgb((v >> 16) & 0xff, (v >> 8) & 0xff, v & 0xff);
}

static NSImage *tinted(NSImage *img, NSColor *c) {
    NSImage *t = [[img copy] autorelease];
    [t setTemplate:NO];
    [t lockFocus];
    [c set];
    NSRectFillUsingOperation((NSRect){NSZeroPoint, t.size}, NSCompositingOperationSourceAtop);
    [t unlockFocus];
    return t;
}

static void drawText(NSString *s, NSRect r, NSFont *font, NSColor *color, NSTextAlignment align) {
    if (![s isKindOfClass:[NSString class]]) return;
    NSMutableParagraphStyle *p = [[[NSMutableParagraphStyle alloc] init] autorelease];
    p.alignment = align;
    p.lineBreakMode = NSLineBreakByTruncatingTail;
    NSDictionary *attrs = @{NSFontAttributeName : font, NSForegroundColorAttributeName : color, NSParagraphStyleAttributeName : p};
    NSSize sz = [s sizeWithAttributes:attrs];
    NSRect line = NSMakeRect(r.origin.x, r.origin.y + (r.size.height - sz.height) / 2, r.size.width, sz.height);
    [s drawWithRect:line options:NSStringDrawingUsesLineFragmentOrigin | NSStringDrawingTruncatesLastVisibleLine attributes:attrs];
}

// Deck layout in base (scale 1) coordinates, y-down.
static const CGFloat ndPad = 10, ndCellW = 66, ndCellH = 52, ndGap = 5, ndTop = 36; // = overlay.Deck*/Cell*
static const int ndOrder[9] = {7, 8, 9, 4, 5, 6, 1, 2, 3};

static NSRect cellRect(int i) {
    return NSMakeRect(ndPad + (i % 3) * (ndCellW + ndGap), ndTop + (i / 3) * (ndCellH + ndGap), ndCellW, ndCellH);
}

// ----- deck

@interface NDOverlayView : NSView
@property(retain) NSDictionary *model;
@property CGFloat scale;
@property int hoverKey, pressedKey;
@property BOOL resizing, closePressed;
@property NSPoint startMouse;
@property NSRect startFrame;
@property CGFloat startScale;
@end

@implementation NDOverlayView
- (BOOL)isFlipped { return YES; }
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }

- (NSDictionary *)deck { return self.model[@"deck"]; }
- (BOOL)interactive { return [self.deck[@"interactive"] boolValue]; }
- (BOOL)closable { return [self.deck[@"closable"] boolValue]; }
- (int)gripX { return [self.deck[@"gripX"] intValue] < 0 ? -1 : 1; }
- (int)gripY { return [self.deck[@"gripY"] intValue] < 0 ? -1 : 1; }

- (NSRect)gripRect {
    return NSMakeRect(self.gripX > 0 ? ndBaseW - 18 : 0, self.gripY > 0 ? ndBaseH - 18 : 0, 18, 18);
}
- (NSRect)closeRect { return NSMakeRect(ndBaseW - ndPad - 16, ndPad + 2, 16, 16); }

- (void)updateTrackingAreas {
    for (NSTrackingArea *t in [[self.trackingAreas copy] autorelease]) [self removeTrackingArea:t];
    NSTrackingArea *t = [[NSTrackingArea alloc]
        initWithRect:NSZeroRect
             options:NSTrackingMouseMoved | NSTrackingMouseEnteredAndExited | NSTrackingActiveAlways | NSTrackingInVisibleRect
               owner:self
            userInfo:nil];
    [self addTrackingArea:t];
    [t release];
    [super updateTrackingAreas];
}

// Point in base coordinates.
- (NSPoint)basePoint:(NSEvent *)e {
    NSPoint p = [self convertPoint:e.locationInWindow fromView:nil];
    CGFloat s = self.scale > 0 ? self.scale : 1;
    return NSMakePoint(p.x / s, p.y / s);
}

- (int)keyAt:(NSPoint)p {
    NSArray *cells = self.model[@"cells"];
    for (int i = 0; i < 9; i++) {
        if (NSPointInRect(p, cellRect(i))) {
            int key = ndOrder[i];
            NSDictionary *c = (cells.count >= 9) ? cells[key - 1] : nil;
            return [c[@"assigned"] boolValue] ? key : 0;
        }
    }
    return 0;
}

- (void)mouseMoved:(NSEvent *)e {
    if (!self.interactive || self.resizing) return;
    NSPoint p = [self basePoint:e];
    int k = [self keyAt:p];
    if (k != self.hoverKey) {
        self.hoverKey = k;
        [self setNeedsDisplay:YES];
    }
    if (k || (self.closable && NSPointInRect(p, self.closeRect))) {
        [[NSCursor pointingHandCursor] set];
    } else if (NSPointInRect(p, self.gripRect)) {
        [[NSCursor openHandCursor] set];
    } else {
        [[NSCursor arrowCursor] set];
    }
}

- (void)mouseExited:(NSEvent *)e {
    self.hoverKey = 0;
    [[NSCursor arrowCursor] set];
    [self setNeedsDisplay:YES];
}

- (void)mouseDown:(NSEvent *)e {
    if (!self.interactive) return;
    NSPoint p = [self basePoint:e];
    if (NSPointInRect(p, self.gripRect)) {
        self.resizing = YES;
        self.startMouse = [NSEvent mouseLocation];
        self.startFrame = self.window.frame;
        self.startScale = self.scale;
        [[NSCursor closedHandCursor] set];
    } else if (self.closable && NSPointInRect(p, self.closeRect)) {
        self.closePressed = YES;
    } else {
        self.pressedKey = [self keyAt:p];
    }
    [self setNeedsDisplay:YES];
}

- (void)mouseDragged:(NSEvent *)e {
    if (!self.resizing) return;
    NSPoint m = [NSEvent mouseLocation];
    // Growth along the diagonal away from the anchored corner (y-up screen).
    CGFloat dx = (m.x - self.startMouse.x) * self.gripX;
    CGFloat dy = (self.startMouse.y - m.y) * self.gripY;
    CGFloat lo = [self.deck[@"minScale"] doubleValue] ?: 0.7, hi = [self.deck[@"maxScale"] doubleValue] ?: 1.6;
    CGFloat s = self.startScale + (dx / ndBaseW + dy / ndBaseH) / 2;
    s = MAX(lo, MIN(hi, s));
    NSRect f = self.startFrame;
    CGFloat w = ndBaseW * s, h = ndBaseH * s;
    CGFloat x = self.gripX > 0 ? NSMinX(f) : NSMaxX(f) - w;
    CGFloat y = self.gripY > 0 ? NSMaxY(f) - h : NSMinY(f);
    self.scale = s;
    [self.window setFrame:NSMakeRect(x, y, w, h) display:YES];
    [self setNeedsDisplay:YES];
}

- (void)mouseUp:(NSEvent *)e {
    NSPoint p = [self basePoint:e];
    if (self.resizing) {
        self.resizing = NO;
        [[NSCursor arrowCursor] set];
        if (fabs(self.scale - self.startScale) > 0.001) ndGoOverlay(ndEvResize, self.scale, 0);
    } else if (self.closePressed) {
        self.closePressed = NO;
        if (NSPointInRect(p, self.closeRect)) ndGoOverlay(ndEvClose, 0, 0);
    } else if (self.pressedKey) {
        int k = self.pressedKey;
        self.pressedKey = 0;
        if ([self keyAt:p] == k) ndGoOverlay(ndEvRun, k, 0);
    }
    [self setNeedsDisplay:YES];
}

- (void)drawRect:(NSRect)dirty {
    NSDictionary *m = self.model;
    CGFloat s = self.scale > 0 ? self.scale : 1;
    NSColor *bg = rgb(0x12, 0x12, 0x16), *border = rgb(0x2c, 0x2c, 0x34), *cellBg = rgb(0x1c, 0x1c, 0x22);
    NSColor *text = rgb(0xf4, 0xf4, 0xf5), *muted = rgb(0x8a, 0x8a, 0x96), *dim = rgb(0x4a, 0x4a, 0x55);
    NSColor *on = rgb(0x22, 0xc5, 0x5e), *fail = rgb(0xef, 0x44, 0x44);

    [NSGraphicsContext saveGraphicsState];
    NSAffineTransform *t = [NSAffineTransform transform];
    [t scaleBy:s];
    [t concat];
    NSRect b = NSMakeRect(0, 0, ndBaseW, ndBaseH);

    NSBezierPath *frame = [NSBezierPath bezierPathWithRoundedRect:NSInsetRect(b, 0.5, 0.5) xRadius:14 yRadius:14];
    [bg setFill];
    [frame fill];
    [border setStroke];
    [frame stroke];

    BOOL active = [m[@"active"] boolValue];
    BOOL closable = self.closable;
    // Header: profile name and a status dot (green = shortcuts on, amber =
    // needs permission, grey = off).
    NSString *status = [m[@"status"] isKindOfClass:[NSString class]] ? m[@"status"] : @"";
    BOOL needs = [status rangeOfString:@"ermission"].location != NSNotFound;
    CGFloat right = closable ? ndBaseW - ndPad - 22 : ndBaseW - ndPad;
    CGFloat titleX = [self.deck[@"iconHeader"] boolValue] ? 34 : ndPad + 2; // overlay.HeaderTitleX
    drawText(m[@"profile"] ?: @"", NSMakeRect(titleX, ndPad, right - titleX - 14, 20),
             [NSFont systemFontOfSize:12 weight:NSFontWeightSemibold], text, NSTextAlignmentLeft);
    NSRect sd = NSMakeRect(right - 8, ndPad + 6.5, 7, 7);
    [NSGraphicsContext saveGraphicsState];
    if (active) {
        NSShadow *gs = [[[NSShadow alloc] init] autorelease];
        gs.shadowColor = [on colorWithAlphaComponent:0.8];
        gs.shadowBlurRadius = 4;
        gs.shadowOffset = NSZeroSize;
        [gs set];
    }
    [(active ? on : needs ? rgb(0xf5, 0x9e, 0x0b) : dim) setFill];
    [[NSBezierPath bezierPathWithOvalInRect:sd] fill];
    [NSGraphicsContext restoreGraphicsState];

    if (closable) {
        NSRect cr = self.closeRect;
        NSBezierPath *cb = [NSBezierPath bezierPathWithOvalInRect:NSInsetRect(cr, 1, 1)];
        [(self.closePressed ? rgb(0x3a, 0x3a, 0x44) : rgb(0x26, 0x26, 0x2e)) setFill];
        [cb fill];
        NSBezierPath *x = [NSBezierPath bezierPath];
        CGFloat c = 3.5;
        [x moveToPoint:NSMakePoint(NSMidX(cr) - c, NSMidY(cr) - c)];
        [x lineToPoint:NSMakePoint(NSMidX(cr) + c, NSMidY(cr) + c)];
        [x moveToPoint:NSMakePoint(NSMidX(cr) + c, NSMidY(cr) - c)];
        [x lineToPoint:NSMakePoint(NSMidX(cr) - c, NSMidY(cr) + c)];
        x.lineWidth = 1.5;
        x.lineCapStyle = NSLineCapStyleRound;
        [muted setStroke];
        [x stroke];
    }

    NSArray *cells = m[@"cells"];
    int hl = [m[@"highlight"] intValue];
    BOOL ok = [m[@"ok"] boolValue];
    for (int i = 0; i < 9; i++) {
        int key = ndOrder[i];
        NSRect r = cellRect(i);
        NSDictionary *c = (cells.count >= 9) ? cells[key - 1] : @{};
        NSColor *accent = hexColor(c[@"color"]);
        NSBezierPath *cp = [NSBezierPath bezierPathWithRoundedRect:NSInsetRect(r, 0.5, 0.5) xRadius:10 yRadius:10];
        if (hl == key || self.pressedKey == key) {
            NSColor *h = (hl == key && !ok) ? fail : accent;
            [[cellBg blendedColorWithFraction:0.35 ofColor:h] setFill];
            [cp fill];
            [h setStroke];
            cp.lineWidth = 2;
            [cp stroke];
        } else if (self.hoverKey == key) {
            [[cellBg blendedColorWithFraction:0.12 ofColor:accent] setFill];
            [cp fill];
            [[accent colorWithAlphaComponent:0.6] setStroke];
            cp.lineWidth = 1;
            [cp stroke];
        } else {
            [cellBg setFill];
            [cp fill];
        }
        drawText([NSString stringWithFormat:@"%d", key], NSMakeRect(r.origin.x + 6, r.origin.y + 3, 16, 12),
                 [NSFont monospacedDigitSystemFontOfSize:9 weight:NSFontWeightRegular], muted, NSTextAlignmentLeft);
        if (![c[@"assigned"] boolValue]) {
            drawText(@"—", r, [NSFont systemFontOfSize:11], dim, NSTextAlignmentCenter);
            continue;
        }
        NSRect iconRect = NSMakeRect(r.origin.x, r.origin.y + 7, r.size.width, 24);
        NSImage *img = nil;
        NSString *sym = c[@"symbol"];
        if (@available(macOS 11.0, *)) {
            if ([sym isKindOfClass:[NSString class]] && sym.length) {
                NSImage *base = [NSImage imageWithSystemSymbolName:sym accessibilityDescription:nil];
                NSImageSymbolConfiguration *cfg = [NSImageSymbolConfiguration configurationWithPointSize:15 weight:NSFontWeightRegular];
                img = [base imageWithSymbolConfiguration:cfg];
            }
        }
        if (img) {
            NSImage *ti = tinted(img, accent);
            NSSize sz = ti.size;
            NSRect dst = NSMakeRect(NSMidX(iconRect) - sz.width / 2, NSMidY(iconRect) - sz.height / 2, sz.width, sz.height);
            [ti drawInRect:dst fromRect:NSZeroRect operation:NSCompositingOperationSourceOver fraction:1 respectFlipped:YES hints:nil];
        } else {
            NSString *name = [c[@"name"] isKindOfClass:[NSString class]] ? c[@"name"] : @"?";
            NSString *first = name.length ? [name substringWithRange:[name rangeOfComposedCharacterSequenceAtIndex:0]] : @"?";
            drawText(first, iconRect, [NSFont systemFontOfSize:15 weight:NSFontWeightSemibold], accent, NSTextAlignmentCenter);
        }
        drawText(c[@"name"] ?: @"", NSMakeRect(r.origin.x + 4, r.origin.y + r.size.height - 19, r.size.width - 8, 15),
                 [NSFont systemFontOfSize:10 weight:NSFontWeightMedium], text, NSTextAlignmentCenter);
    }

    if (self.interactive) {
        // Resize grip: three short diagonal lines in the grip corner.
        NSRect g = self.gripRect;
        NSBezierPath *gp = [NSBezierPath bezierPath];
        for (int i = 0; i < 3; i++) {
            CGFloat d = 4 + i * 3.5;
            CGFloat cx = self.gripX > 0 ? NSMaxX(g) - 5 : NSMinX(g) + 5;
            CGFloat cy = self.gripY > 0 ? NSMaxY(g) - 5 : NSMinY(g) + 5;
            [gp moveToPoint:NSMakePoint(cx - d * self.gripX, cy)];
            [gp lineToPoint:NSMakePoint(cx, cy - d * self.gripY)];
        }
        gp.lineWidth = 1.2;
        gp.lineCapStyle = NSLineCapStyleRound;
        [(self.resizing ? muted : dim) setStroke];
        [gp stroke];
    }
    [NSGraphicsContext restoreGraphicsState];
}
@end

// ----- handle
//
// The tab is just the NumDeck icon floating at the screen edge, on a fully
// transparent window (clicks outside the icon pass through). It grows a
// little and glows when hovered, dragged or while the deck is open.

@interface NDHandleView : NSView
@property(retain) NSDictionary *model;
@property BOOL hover, dragging, pressed;
@property NSPoint startMouse, startOrigin;
@property CGFloat reveal; // 0 resting … 1 hovered/open
@property(retain) NSTimer *anim;
- (void)refresh;
@end

@implementation NDHandleView
- (BOOL)isFlipped { return YES; }
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }

- (CGFloat)target {
    return (self.hover || self.dragging || self.pressed || [self.model[@"open"] boolValue]) ? 1 : 0;
}

- (void)refresh {
    [self setNeedsDisplay:YES];
}

// Eases reveal towards its target at 60 fps, then stops.
- (void)animate {
    if (self.anim) return;
    self.anim = [NSTimer scheduledTimerWithTimeInterval:1.0 / 60 repeats:YES block:^(NSTimer *t) {
        CGFloat goal = [self target], d = goal - self.reveal;
        if (fabs(d) < 0.01) {
            self.reveal = goal;
            [self.anim invalidate];
            self.anim = nil;
        } else {
            self.reveal += d * 0.28;
        }
        [self refresh];
    }];
}

- (void)setFrameSize:(NSSize)s {
    [super setFrameSize:s];
    [self refresh];
}

- (void)updateTrackingAreas {
    for (NSTrackingArea *t in [[self.trackingAreas copy] autorelease]) [self removeTrackingArea:t];
    NSTrackingArea *t = [[NSTrackingArea alloc]
        initWithRect:NSZeroRect
             options:NSTrackingMouseEnteredAndExited | NSTrackingMouseMoved | NSTrackingActiveAlways | NSTrackingInVisibleRect
               owner:self
            userInfo:nil];
    [self addTrackingArea:t];
    [t release];
    [super updateTrackingAreas];
}

- (void)mouseEntered:(NSEvent *)e {
    self.hover = YES;
    [[NSCursor pointingHandCursor] set];
    [self animate];
}
- (void)mouseMoved:(NSEvent *)e {
    if (!self.dragging) [[NSCursor pointingHandCursor] set];
}
- (void)mouseExited:(NSEvent *)e {
    self.hover = NO;
    if (!self.dragging) [[NSCursor arrowCursor] set];
    [self animate];
}

- (void)mouseDown:(NSEvent *)e {
    self.startMouse = [NSEvent mouseLocation];
    self.startOrigin = self.window.frame.origin;
    self.dragging = NO;
    self.pressed = YES;
    [self animate];
    [self setNeedsDisplay:YES];
}

- (void)mouseDragged:(NSEvent *)e {
    NSPoint m = [NSEvent mouseLocation];
    CGFloat dx = m.x - self.startMouse.x, dy = m.y - self.startMouse.y;
    if (!self.dragging && hypot(dx, dy) < 4) return;
    if (!self.dragging) {
        self.dragging = YES;
        [[NSCursor closedHandCursor] set];
    }
    [self.window setFrameOrigin:NSMakePoint(self.startOrigin.x + dx, self.startOrigin.y + dy)];
}

- (void)mouseUp:(NSEvent *)e {
    self.pressed = NO;
    if (self.dragging) {
        self.dragging = NO;
        [[NSCursor pointingHandCursor] set];
        NSRect f = self.window.frame;
        ndGoOverlay(ndEvDrop, NSMidX(f), mainHeight() - NSMidY(f));
    } else {
        ndGoOverlay(ndEvHandleClick, 0, 0);
    }
    [self animate];
    [self setNeedsDisplay:YES];
}

- (void)drawRect:(NSRect)dirty {
    NSDictionary *m = self.model;
    int glow = [m[@"glow"] intValue];
    BOOL open = [m[@"open"] boolValue], active = [m[@"active"] boolValue];
    CGFloat t = self.reveal;
    NSColor *violet = rgb(0x8b, 0x5c, 0xf6), *red = rgb(0xef, 0x44, 0x44);
    NSRect b = self.bounds;

    CGFloat base = [m[@"size"] doubleValue] > 0 ? [m[@"size"] doubleValue] : 20;
    BOOL header = [m[@"edge"] isEqualToString:@"header"];
    CGFloat lw = base + (header ? 1 : 2) * t;
    if (self.pressed && !self.dragging) lw -= 1;
    NSRect logo = NSMakeRect(NSMidX(b) - lw / 2, NSMidY(b) - lw / 2, lw, lw);
    NSBezierPath *lp = [NSBezierPath bezierPathWithRoundedRect:logo xRadius:lw * 0.28 yRadius:lw * 0.28];

    // A soft drop shadow so the icon reads on any background…
    [NSGraphicsContext saveGraphicsState];
    NSShadow *ds = [[[NSShadow alloc] init] autorelease];
    ds.shadowColor = [NSColor colorWithWhite:0 alpha:0.45];
    ds.shadowBlurRadius = 4;
    ds.shadowOffset = NSMakeSize(0, -1);
    [ds set];
    [rgb(0x6d, 0x28, 0xd9) setFill];
    [lp fill];
    [NSGraphicsContext restoreGraphicsState];
    // …and a coloured glow when hovered, open, or a key just ran.
    CGFloat g = glow ? 1 : MAX(t, (open && !header) ? 1 : 0);
    if (g > 0.02) {
        [NSGraphicsContext saveGraphicsState];
        NSShadow *gs = [[[NSShadow alloc] init] autorelease];
        gs.shadowColor = [(glow == 2 ? red : violet) colorWithAlphaComponent:0.75 * g];
        gs.shadowBlurRadius = 5;
        gs.shadowOffset = NSZeroSize;
        [gs set];
        [rgb(0x6d, 0x28, 0xd9) setFill];
        [lp fill];
        [NSGraphicsContext restoreGraphicsState];
    }

    NSGradient *gr = glow == 2
        ? [[[NSGradient alloc] initWithStartingColor:rgb(0xf8, 0x71, 0x71) endingColor:rgb(0xdc, 0x26, 0x26)] autorelease]
        : [[[NSGradient alloc] initWithStartingColor:rgb(0xa7, 0x8b, 0xfa) endingColor:rgb(0x6d, 0x28, 0xd9)] autorelease];
    [gr drawInBezierPath:lp angle:90]; // flipped view: 90° runs top → bottom
    // Inner top highlight.
    [NSGraphicsContext saveGraphicsState];
    [lp addClip];
    NSBezierPath *hl = [NSBezierPath bezierPathWithRoundedRect:NSInsetRect(logo, 0.5, 0.5) xRadius:lw * 0.28 yRadius:lw * 0.28];
    [[NSColor colorWithWhite:1 alpha:0.28] setStroke];
    hl.lineWidth = 1;
    [hl stroke];
    [NSGraphicsContext restoreGraphicsState];
    CGFloat dot = lw * 0.15, step = lw * 0.23;
    for (int i = 0; i < 9; i++) {
        NSRect d = NSMakeRect(NSMidX(logo) - step - dot / 2 + (i % 3) * step, NSMidY(logo) - step - dot / 2 + (i / 3) * step, dot, dot);
        [[NSColor colorWithWhite:1 alpha:(i == 4 ? 1 : 0.8)] setFill];
        [[NSBezierPath bezierPathWithRoundedRect:d xRadius:dot * 0.3 yRadius:dot * 0.3] fill];
    }

    // Status light on the icon's corner: green with a soft glow while
    // shortcuts are on, grey otherwise.
    CGFloat sd = 5.5;
    NSRect sr = NSMakeRect(NSMaxX(logo) - sd / 2 - 1, NSMinY(logo) - sd / 2 + 1, sd, sd);
    NSBezierPath *sp = [NSBezierPath bezierPathWithOvalInRect:sr];
    [NSGraphicsContext saveGraphicsState];
    NSShadow *ss = [[[NSShadow alloc] init] autorelease];
    ss.shadowColor = active ? [rgb(0x22, 0xc5, 0x5e) colorWithAlphaComponent:0.9] : [NSColor colorWithWhite:0 alpha:0.4];
    ss.shadowBlurRadius = active ? 5 : 2;
    ss.shadowOffset = NSZeroSize;
    [ss set];
    [(active ? rgb(0x34, 0xd3, 0x99) : rgb(0x8a, 0x8a, 0x96)) setFill];
    [sp fill];
    [NSGraphicsContext restoreGraphicsState];
}
@end

static NDPanel *gPanel, *gHandle;
static NDOverlayView *gView;
static NDHandleView *gHandleView;

static NDPanel *makePanel(NSRect frame) {
    NDPanel *p = [[NDPanel alloc] initWithContentRect:frame
                                            styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel
                                              backing:NSBackingStoreBuffered
                                                defer:NO];
    p.opaque = NO;
    p.backgroundColor = [NSColor clearColor];
    p.hasShadow = YES;
    p.level = NSStatusWindowLevel;
    p.hidesOnDeactivate = NO;
    p.canHide = NO; // closing the window hides the app (Wails); the icon must stay
    p.releasedWhenClosed = NO;
    p.floatingPanel = YES;
    p.becomesKeyOnlyIfNeeded = YES;
    p.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary |
                           NSWindowCollectionBehaviorStationary | NSWindowCollectionBehaviorIgnoresCycle;
    return p;
}

void nd_overlay_render(const char *json) {
    NSData *data = [[NSData alloc] initWithBytes:json length:strlen(json)];
    onMain(^{
        @autoreleasepool {
            NSDictionary *model = [NSJSONSerialization JSONObjectWithData:data options:0 error:nil];
            [data release];
            if (![model isKindOfClass:[NSDictionary class]]) return;
            NSDictionary *h = model[@"handle"], *d = model[@"deck"];

            if ([h[@"show"] boolValue]) {
                NSRect f = fromDesk([h[@"x"] doubleValue], [h[@"y"] doubleValue], [h[@"w"] doubleValue], [h[@"h"] doubleValue]);
                if (!gHandle) {
                    gHandle = makePanel(f);
                    gHandle.hasShadow = NO; // the icon draws its own shadow
                    gHandle.level = NSStatusWindowLevel + 1; // above the deck, whose header it sits in
                    gHandleView = [[NDHandleView alloc] initWithFrame:(NSRect){NSZeroPoint, f.size}];
                    gHandleView.toolTip = @"NumDeck: click to open or minimise the deck, drag to move";
                    gHandle.contentView = gHandleView;
                }
                gHandleView.model = h;
                if (!gHandleView.dragging) [gHandle setFrame:f display:YES];
                gHandle.alphaValue = model[@"opacity"] ? MAX(0.3, [model[@"opacity"] doubleValue]) : 1;
                [gHandleView refresh];
                [gHandleView animate];
                [gHandle orderFrontRegardless];
            } else if (gHandle) {
                [gHandle orderOut:nil];
            }

            if ([d[@"show"] boolValue]) {
                NSRect f = fromDesk([d[@"x"] doubleValue], [d[@"y"] doubleValue], [d[@"w"] doubleValue], [d[@"h"] doubleValue]);
                if (!gPanel) {
                    gPanel = makePanel(f);
                    gView = [[NDOverlayView alloc] initWithFrame:(NSRect){NSZeroPoint, f.size}];
                    gView.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
                    gPanel.contentView = gView;
                }
                gView.model = model;
                gPanel.ignoresMouseEvents = ![d[@"interactive"] boolValue];
                gPanel.alphaValue = model[@"opacity"] ? [model[@"opacity"] doubleValue] : 0.94;
                if (!gView.resizing) {
                    gView.scale = [d[@"scale"] doubleValue] ?: 1;
                    [gPanel setFrame:f display:YES];
                }
                [gView setNeedsDisplay:YES];
                [gPanel orderFrontRegardless];
            } else if (gPanel) {
                gView.hoverKey = 0;
                [gPanel orderOut:nil];
            }
        }
    });
}

void nd_overlay_hide(void) {
    onMain(^{
        if (gPanel) [gPanel orderOut:nil];
        if (gHandle) [gHandle orderOut:nil];
    });
}

char *nd_screens_json(void) {
    __block char *out = NULL;
    onMainWait(^{
        @autoreleasepool {
            NSMutableArray *list = [NSMutableArray array];
            NSArray<NSScreen *> *screens = [NSScreen screens];
            CGFloat h0 = mainHeight();
            NSPoint mouse = [NSEvent mouseLocation];
            for (NSUInteger i = 0; i < screens.count; i++) {
                NSScreen *s = screens[i];
                NSString *name = @"Display";
                if (@available(macOS 10.15, *)) name = s.localizedName;
                NSString *label = [NSString stringWithFormat:@"%@ — %.0f×%.0f%@", name, s.frame.size.width,
                                                             s.frame.size.height, i == 0 ? @" (main)" : @""];
                NSRect v = s.visibleFrame;
                NSArray *work = @[ @(NSMinX(v)), @(h0 - NSMaxY(v)), @(NSMaxX(v)), @(h0 - NSMinY(v)) ];
                [list addObject:@{
                    @"index" : @(i + 1),
                    @"label" : label,
                    @"primary" : @(i == 0),
                    @"work" : work,
                    @"hasMouse" : @(NSPointInRect(mouse, s.frame))
                }];
            }
            NSData *d = [NSJSONSerialization dataWithJSONObject:list options:0 error:nil];
            out = strndup((const char *)d.bytes, d.length);
        }
    });
    return out;
}

// ---------------------------------------------------------------------------
// Notifications

void nd_notify(const char *title, const char *body) {
    NSString *t = [str(title) retain];
    NSString *b = [str(body) retain];
    onMain(^{
        // UNUserNotificationCenter aborts the process outside an app bundle.
        if (![[NSBundle mainBundle] bundleIdentifier]) {
            [t release];
            [b release];
            return;
        }
        UNUserNotificationCenter *c = [UNUserNotificationCenter currentNotificationCenter];
        [c requestAuthorizationWithOptions:UNAuthorizationOptionAlert
                         completionHandler:^(BOOL granted, NSError *err) {
                             if (granted) {
                                 UNMutableNotificationContent *content = [[[UNMutableNotificationContent alloc] init] autorelease];
                                 content.title = t;
                                 content.body = b;
                                 UNNotificationRequest *req =
                                     [UNNotificationRequest requestWithIdentifier:[[NSUUID UUID] UUIDString]
                                                                          content:content
                                                                          trigger:nil];
                                 [c addNotificationRequest:req withCompletionHandler:nil];
                             }
                             [t release];
                             [b release];
                         }];
    });
}

// ----- main window visibility

static int gWinVisible = -1;

static void ndCheckWindows(void) {
    BOOL vis = NO;
    if (![NSApp isHidden]) {
        for (NSWindow *w in [NSApp windows]) {
            if ([w isKindOfClass:[NDPanel class]] || !w.canBecomeMainWindow) continue;
            if (w.isVisible && !w.isMiniaturized) vis = YES;
        }
    }
    if (gWinVisible != vis) {
        gWinVisible = vis;
        ndGoWindowVisible(vis);
    }
}

void nd_watch_windows(void) {
    onMain(^{
        NSNotificationCenter *nc = [NSNotificationCenter defaultCenter];
        NSArray *names = @[ NSWindowDidChangeOcclusionStateNotification, NSWindowDidMiniaturizeNotification,
                            NSWindowDidDeminiaturizeNotification, NSWindowDidBecomeKeyNotification,
                            NSWindowWillCloseNotification, NSApplicationDidHideNotification,
                            NSApplicationDidUnhideNotification, NSWindowDidResignKeyNotification,
                            NSApplicationDidBecomeActiveNotification ];
        for (NSNotificationName n in names) {
            [nc addObserverForName:n object:nil queue:[NSOperationQueue mainQueue] usingBlock:^(NSNotification *note) {
                // After the change has taken effect (orderOut, close).
                dispatch_async(dispatch_get_main_queue(), ^{ ndCheckWindows(); });
            }];
        }
        // Wails "closes" the window by hiding the whole app ([NSApp hide:]).
        // A hidden app unhides, bringing its window back, as soon as any of
        // its windows is clicked, including the overlay icon. So make the
        // close button just take the window off screen instead.
        Class wd = NSClassFromString(@"WindowDelegate");
        if (wd && class_getInstanceMethod(wd, @selector(windowShouldClose:))) {
            IMP imp = imp_implementationWithBlock(^BOOL(id delegate, NSWindow *w) {
                [w orderOut:nil];
                return NO;
            });
            class_replaceMethod(wd, @selector(windowShouldClose:), imp, "c@:@");
        }
        // Some changes (orderOut) post no notification, so also check twice
        // a second (cheap).
        [NSTimer scheduledTimerWithTimeInterval:0.5 repeats:YES block:^(NSTimer *t) { ndCheckWindows(); }];
        ndCheckWindows();
    });
}
