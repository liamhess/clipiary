// Copy-on-select's macOS side (v1's FrontmostAppMonitor, SelectionObserver, SelectionReader,
// ThirdPartyAccessibilityActivator, the paste event tap): see ax_darwin.go.
#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>
#include "ax_darwin.h"

static void axMain(dispatch_block_t b) {
	if ([NSThread isMainThread]) {
		b();
	} else {
		dispatch_sync(dispatch_get_main_queue(), b);
	}
}

static CLBytes axBytes(NSString *s) {
	CLBytes b = {NULL, -1};
	if (s == nil) {
		return b;
	}
	NSData *d = [s dataUsingEncoding:NSUTF8StringEncoding];
	b.n = (int)d.length;
	if (d.length > 0) {
		b.p = malloc(d.length);
		memcpy(b.p, d.bytes, d.length);
	}
	return b;
}

// --- the app in front ---

static id appObserver;

void clStartAppMonitor(void) {
	axMain(^{
		if (appObserver) {
			return;
		}
		appObserver = [[[NSWorkspace sharedWorkspace] notificationCenter]
			addObserverForName:NSWorkspaceDidActivateApplicationNotification object:nil queue:[NSOperationQueue mainQueue]
			usingBlock:^(NSNotification *n) {
				goFrontmostChanged();
			}];
	});
}

int clFrontmostPID(void) {
	__block int pid = 0;
	axMain(^{
		pid = [[NSWorkspace sharedWorkspace] frontmostApplication].processIdentifier;
	});
	return pid;
}

// --- AX helpers ---

static id copyAttr(AXUIElementRef el, CFStringRef name) {
	CFTypeRef v = NULL;
	if (el == NULL || AXUIElementCopyAttributeValue(el, name, &v) != kAXErrorSuccess || v == NULL) {
		return nil;
	}
	return CFBridgingRelease(v);
}

static id copyParamAttr(AXUIElementRef el, CFStringRef name, CFTypeRef param) {
	CFTypeRef v = NULL;
	if (AXUIElementCopyParameterizedAttributeValue(el, name, param, &v) != kAXErrorSuccess || v == NULL) {
		return nil;
	}
	return CFBridgingRelease(v);
}

static NSString *stringAttr(AXUIElementRef el, CFStringRef name) {
	id v = copyAttr(el, name);
	if ([v isKindOfClass:[NSString class]]) {
		return v;
	}
	if ([v isKindOfClass:[NSAttributedString class]]) {
		return [(NSAttributedString *)v string];
	}
	return nil;
}

static BOOL isElement(id v) { return v != nil && CFGetTypeID((__bridge CFTypeRef)v) == AXUIElementGetTypeID(); }

// the focused element: system-wide first, else the app's (v1)
static id focusedElement(AXUIElementRef app) {
	AXUIElementRef sys = AXUIElementCreateSystemWide();
	id f = copyAttr(sys, kAXFocusedUIElementAttribute);
	CFRelease(sys);
	if (isElement(f)) {
		return f;
	}
	f = copyAttr(app, kAXFocusedUIElementAttribute);
	return isElement(f) ? f : nil;
}

static BOOL isSecure(AXUIElementRef el) {
	NSString *role = stringAttr(el, kAXRoleAttribute), *sub = stringAttr(el, kAXSubroleAttribute);
	return [role isEqual:(__bridge NSString *)kAXSecureTextFieldSubrole] || [sub isEqual:(__bridge NSString *)kAXSecureTextFieldSubrole];
}

// v1's order: AXSelectedText, the selected text marker range, the selected range (as a string or from the value)
static NSString *selectedText(AXUIElementRef el) {
	NSString *s = stringAttr(el, kAXSelectedTextAttribute);
	if (s) {
		return s;
	}
	id marker = copyAttr(el, CFSTR("AXSelectedTextMarkerRange"));
	if (marker && CFGetTypeID((__bridge CFTypeRef)marker) == AXTextMarkerRangeGetTypeID()) {
		id v = copyParamAttr(el, CFSTR("AXStringForTextMarkerRange"), (__bridge CFTypeRef)marker);
		if ([v isKindOfClass:[NSString class]]) {
			return v;
		}
		v = copyParamAttr(el, CFSTR("AXAttributedStringForTextMarkerRange"), (__bridge CFTypeRef)marker);
		if ([v isKindOfClass:[NSAttributedString class]]) {
			return [(NSAttributedString *)v string];
		}
	}
	id rv = copyAttr(el, kAXSelectedTextRangeAttribute);
	CFRange r;
	if (rv && CFGetTypeID((__bridge CFTypeRef)rv) == AXValueGetTypeID() && AXValueGetValue((__bridge AXValueRef)rv, kAXValueTypeCFRange, &r)) {
		id v = copyParamAttr(el, kAXStringForRangeParameterizedAttribute, (__bridge CFTypeRef)rv);
		if ([v isKindOfClass:[NSString class]]) {
			return v;
		}
		NSString *value = stringAttr(el, kAXValueAttribute);
		if (value && r.location >= 0 && r.length >= 0 && (NSUInteger)(r.location + r.length) <= value.length) {
			return [value substringWithRange:NSMakeRange(r.location, r.length)];
		}
	}
	return nil;
}

CLSelection clReadSelection(int pid) {
	__block CLSelection out;
	memset(&out, 0, sizeof out);
	out.text.n = -1;
	axMain(^{
		@autoreleasepool {
			AXUIElementRef app = AXUIElementCreateApplication(pid);
			id focused = focusedElement(app);
			NSString *reason = nil;
			if (focused == nil) {
				reason = @"Focused element unavailable";
			} else if (isSecure((__bridge AXUIElementRef)focused)) {
				out.secure = 1;
				reason = @"Secure text field";
			} else {
				AXUIElementRef f = (__bridge AXUIElementRef)focused;
				NSMutableArray *cands = [NSMutableArray arrayWithObject:focused];
				for (id c in @[ copyAttr(f, CFSTR("AXActiveElement")) ?: [NSNull null], copyAttr(f, CFSTR("AXEditableAncestor")) ?: [NSNull null],
					   copyAttr(f, CFSTR("AXHighestEditableAncestor")) ?: [NSNull null], copyAttr(app, CFSTR("AXActiveElement")) ?: [NSNull null] ]) {
					if (isElement(c) && ![cands containsObject:c]) {
						[cands addObject:c];
					}
				}
				for (id c in cands) {
					if (isSecure((__bridge AXUIElementRef)c)) {
						continue;
					}
					NSString *s = selectedText((__bridge AXUIElementRef)c);
					if (s) {
						out.text = axBytes(s);
						break;
					}
				}
				if (out.text.n < 0) {
					reason = @"Selected text unavailable";
				}
			}
			out.reason = axBytes(reason ?: @"");
			CFRelease(app);
		}
	});
	return out;
}

void clSelectionFree(CLSelection s) {
	free(s.text.p);
	free(s.reason.p);
}

// --- the observer of the app in front ---

static AXObserverRef observer;
static AXUIElementRef observedApp;
static AXUIElementRef observedFocus;

static void observeFocused(void);

static void axCallback(AXObserverRef o, AXUIElementRef el, CFStringRef note, void *refcon) {
	if (CFEqual(note, kAXFocusedUIElementChangedNotification) || CFEqual(note, kAXFocusedWindowChangedNotification)) {
		observeFocused();
	}
	goSelectionEvent();
}

static void watch(AXUIElementRef el, CFStringRef note) {
	if (observer && el) {
		AXObserverAddNotification(observer, el, note, NULL);
	}
}

static void unwatch(AXUIElementRef el, CFStringRef note) {
	if (observer && el) {
		AXObserverRemoveNotification(observer, el, note);
	}
}

static void observeFocused(void) {
	if (observedFocus) {
		unwatch(observedFocus, kAXSelectedTextChangedNotification);
		unwatch(observedFocus, kAXValueChangedNotification);
		CFRelease(observedFocus);
		observedFocus = NULL;
	}
	id f = focusedElement(observedApp);
	if (f) {
		observedFocus = (AXUIElementRef)CFBridgingRetain(f);
		watch(observedFocus, kAXSelectedTextChangedNotification);
		watch(observedFocus, kAXValueChangedNotification);
	}
}

static void tearDown(void) {
	if (observer) {
		if (observedFocus) {
			unwatch(observedFocus, kAXSelectedTextChangedNotification);
			unwatch(observedFocus, kAXValueChangedNotification);
		}
		if (observedApp) {
			for (NSString *n in @[ (__bridge NSString *)kAXFocusedWindowChangedNotification, (__bridge NSString *)kAXFocusedUIElementChangedNotification,
				   (__bridge NSString *)kAXSelectedTextChangedNotification, (__bridge NSString *)kAXValueChangedNotification ]) {
				unwatch(observedApp, (__bridge CFStringRef)n);
			}
		}
		CFRunLoopRemoveSource(CFRunLoopGetMain(), AXObserverGetRunLoopSource(observer), kCFRunLoopDefaultMode);
		CFRelease(observer);
		observer = NULL;
	}
	if (observedFocus) {
		CFRelease(observedFocus);
		observedFocus = NULL;
	}
	if (observedApp) {
		CFRelease(observedApp);
		observedApp = NULL;
	}
}

void clAttachObserver(int pid) {
	axMain(^{
		tearDown();
		if (pid <= 0 || AXObserverCreate(pid, axCallback, &observer) != kAXErrorSuccess) {
			observer = NULL;
			return;
		}
		observedApp = AXUIElementCreateApplication(pid);
		CFRunLoopAddSource(CFRunLoopGetMain(), AXObserverGetRunLoopSource(observer), kCFRunLoopDefaultMode);
		watch(observedApp, kAXFocusedWindowChangedNotification);
		watch(observedApp, kAXFocusedUIElementChangedNotification);
		watch(observedApp, kAXSelectedTextChangedNotification);
		watch(observedApp, kAXValueChangedNotification);
		observeFocused();
	});
}

// Chromium and Electron build their accessibility tree only when asked like this
void clActivateThirdParty(int pid) {
	axMain(^{
		if (pid <= 0) {
			return;
		}
		AXUIElementRef app = AXUIElementCreateApplication(pid);
		AXUIElementSetAttributeValue(app, CFSTR("AXManualAccessibility"), kCFBooleanTrue);
		AXUIElementSetAttributeValue(app, CFSTR("AXEnhancedUserInterface"), kCFBooleanTrue);
		CFRelease(app);
	});
}

// --- Input Monitoring, the paste tap ---

int clInputMonitoringTrusted(void) { return CGPreflightListenEventAccess() ? 1 : 0; }
int clRequestInputMonitoring(void) { return CGRequestListenEventAccess() ? 1 : 0; }

static CFMachPortRef tap;
static id pasteMonitor;

static BOOL isCommandV(int64_t key, CGEventFlags f) {
	return key == 9 && (f & kCGEventFlagMaskCommand) && !(f & kCGEventFlagMaskControl) && !(f & kCGEventFlagMaskAlternate);
}

static CGEventRef tapCallback(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *refcon) {
	if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
		if (tap) {
			CGEventTapEnable(tap, true);
		}
	} else if (type == kCGEventKeyDown && isCommandV(CGEventGetIntegerValueField(event, kCGKeyboardEventKeycode), CGEventGetFlags(event))) {
		// before the app in front gets ⌘V: smart paste puts the previous clipboard back first
		goCommandV(1);
	}
	return event;
}

// clStartPasteTap: the session event tap on key downs (v1); 0 while it can't be created (no permission yet)
int clStartPasteTap(void) {
	__block int ok = 0;
	axMain(^{
		if (tap) {
			ok = 1;
			return;
		}
		tap = CGEventTapCreate(kCGSessionEventTap, kCGHeadInsertEventTap, kCGEventTapOptionDefault, CGEventMaskBit(kCGEventKeyDown), tapCallback, NULL);
		if (!tap) {
			return;
		}
		CFRunLoopSourceRef src = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, tap, 0);
		CFRunLoopAddSource(CFRunLoopGetMain(), src, kCFRunLoopCommonModes);
		CFRelease(src);
		CGEventTapEnable(tap, true);
		if (pasteMonitor) {
			[NSEvent removeMonitor:pasteMonitor];
			pasteMonitor = nil;
		}
		ok = 1;
	});
	return ok;
}

// clStartPasteMonitor: without the tap, a global key monitor still sees ⌘V (too late for smart paste)
void clStartPasteMonitor(void) {
	axMain(^{
		if (tap || pasteMonitor) {
			return;
		}
		pasteMonitor = [NSEvent addGlobalMonitorForEventsMatchingMask:NSEventMaskKeyDown handler:^(NSEvent *e) {
			if (isCommandV(e.keyCode, (CGEventFlags)e.modifierFlags)) {
				goCommandV(0);
			}
		}];
	});
}

// clPostCopy types ⌘C (v1's Anki fallback)
void clPostCopy(void) {
	CGEventSourceRef src = CGEventSourceCreate(kCGEventSourceStateCombinedSessionState);
	CGEventRef cmdDown = CGEventCreateKeyboardEvent(src, 55, true), down = CGEventCreateKeyboardEvent(src, 8, true);
	CGEventRef up = CGEventCreateKeyboardEvent(src, 8, false), cmdUp = CGEventCreateKeyboardEvent(src, 55, false);
	CGEventSetFlags(down, kCGEventFlagMaskCommand);
	CGEventSetFlags(up, kCGEventFlagMaskCommand);
	CGEventPost(kCGHIDEventTap, cmdDown);
	CGEventPost(kCGHIDEventTap, down);
	CGEventPost(kCGHIDEventTap, up);
	CGEventPost(kCGHIDEventTap, cmdUp);
	CFRelease(cmdDown);
	CFRelease(down);
	CFRelease(up);
	CFRelease(cmdUp);
	if (src) {
		CFRelease(src);
	}
}

void clOpenURL(const char *url) {
	NSString *u = [NSString stringWithUTF8String:url];
	dispatch_async(dispatch_get_main_queue(), ^{
		[[NSWorkspace sharedWorkspace] openURL:[NSURL URLWithString:u]];
	});
}
