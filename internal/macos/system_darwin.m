// Accessibility trust, the synthetic ⌘V, app icons, the user's locale and the login item (see system_darwin.go).
#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>
#import <ServiceManagement/ServiceManagement.h>
#include "system_darwin.h"

int clAXTrusted(void) { return AXIsProcessTrusted() ? 1 : 0; }

// clPostPaste: ⌘V as the user would type it (v1: HID system state, V down and up with ⌘, to the HID tap).
void clPostPaste(void) {
	CGEventSourceRef src = CGEventSourceCreate(kCGEventSourceStateHIDSystemState);
	CGEventRef down = CGEventCreateKeyboardEvent(src, 9, true);
	CGEventRef up = CGEventCreateKeyboardEvent(src, 9, false);
	CGEventSetFlags(down, kCGEventFlagMaskCommand);
	CGEventSetFlags(up, kCGEventFlagMaskCommand);
	CGEventPost(kCGHIDEventTap, down);
	CGEventPost(kCGHIDEventTap, up);
	CFRelease(down);
	CFRelease(up);
	if (src) {
		CFRelease(src);
	}
}

// clWaitKeyUp waits (≤ timeoutMs) until the key and ⌃⌥⇧ aren't held any more: a hotkey's paste
// types ⌘V only then, as a key-down of a key still held down (⌃⌥⌘V's V) doesn't arrive.
void clWaitKeyUp(int keyCode, int timeoutMs) {
	for (int waited = 0; waited < timeoutMs; waited += 10) {
		CGEventFlags f = CGEventSourceFlagsState(kCGEventSourceStateHIDSystemState);
		BOOL held = CGEventSourceKeyState(kCGEventSourceStateHIDSystemState, (CGKeyCode)keyCode) ||
			(f & (kCGEventFlagMaskControl | kCGEventFlagMaskAlternate | kCGEventFlagMaskShift));
		if (!held) {
			return;
		}
		usleep(10000);
	}
}

static CLSysBytes sysBytes(NSData *d) {
	CLSysBytes out = {NULL, 0};
	if (d.length > 0) {
		out.p = malloc(d.length);
		memcpy(out.p, d.bytes, d.length);
		out.n = (int)d.length;
	}
	return out;
}

// clAppIcon: the app's icon as a PNG of px×px pixels (empty: no such app).
CLSysBytes clAppIcon(const char *bundleID, int px) {
	__block CLSysBytes out = {NULL, 0};
	NSString *bid = [NSString stringWithUTF8String:bundleID];
	dispatch_block_t b = ^{
		@autoreleasepool {
			NSURL *url = [[NSWorkspace sharedWorkspace] URLForApplicationWithBundleIdentifier:bid];
			if (url == nil) {
				return;
			}
			NSImage *icon = [[NSWorkspace sharedWorkspace] iconForFile:url.path];
			NSBitmapImageRep *rep = [[NSBitmapImageRep alloc] initWithBitmapDataPlanes:NULL pixelsWide:px pixelsHigh:px
				bitsPerSample:8 samplesPerPixel:4 hasAlpha:YES isPlanar:NO colorSpaceName:NSDeviceRGBColorSpace bytesPerRow:0 bitsPerPixel:0];
			[NSGraphicsContext saveGraphicsState];
			[NSGraphicsContext setCurrentContext:[NSGraphicsContext graphicsContextWithBitmapImageRep:rep]];
			[icon drawInRect:NSMakeRect(0, 0, px, px) fromRect:NSZeroRect operation:NSCompositingOperationCopy fraction:1.0];
			[NSGraphicsContext restoreGraphicsState];
			out = sysBytes([rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}]);
		}
	};
	if ([NSThread isMainThread]) {
		b();
	} else {
		dispatch_sync(dispatch_get_main_queue(), b);
	}
	return out;
}

// clLocale: "identifier\ngrouping separator\ndecimal separator\n24h (1/0)".
CLSysBytes clLocale(void) {
	@autoreleasepool {
		NSLocale *l = [NSLocale currentLocale];
		NSString *hours = [NSDateFormatter dateFormatFromTemplate:@"j" options:0 locale:l];
		BOOL h24 = [hours rangeOfString:@"H"].location != NSNotFound || [hours rangeOfString:@"k"].location != NSNotFound;
		NSString *s = [NSString stringWithFormat:@"%@\n%@\n%@\n%d", l.localeIdentifier, l.groupingSeparator ?: @",", l.decimalSeparator ?: @".", h24 ? 1 : 0];
		return sysBytes([s dataUsingEncoding:NSUTF8StringEncoding]);
	}
}

// clOtherInstances: how many other apps with Clipiary's bundle ID run (v1, another v2 build); older: how many
// of them started before this one.
int clOtherInstances(int *older) {
	__block int n = 0, o = 0;
	dispatch_block_t b = ^{
		NSString *bid = [[NSBundle mainBundle] bundleIdentifier];
		if (bid == nil) {
			return;
		}
		NSRunningApplication *me = [NSRunningApplication currentApplication];
		for (NSRunningApplication *a in [NSRunningApplication runningApplicationsWithBundleIdentifier:bid]) {
			if (a.processIdentifier != me.processIdentifier && !a.terminated) {
				n++;
				if (a.launchDate && me.launchDate && [a.launchDate compare:me.launchDate] == NSOrderedAscending) {
					o++;
				}
			}
		}
	};
	if ([NSThread isMainThread]) {
		b();
	} else {
		dispatch_sync(dispatch_get_main_queue(), b);
	}
	*older = o;
	return n;
}

// clLoginItem: 0 Clipiary isn't a login item, 1 it is, 2 it is but turned off in System Settings.
int clLoginItem(void) {
	@autoreleasepool {
		switch ([SMAppService mainAppService].status) {
		case SMAppServiceStatusEnabled:
			return 1;
		case SMAppServiceStatusRequiresApproval:
			return 2;
		default: // also NotFound: what macOS says of an app that never registered
			return 0;
		}
	}
}

// clSetLoginItem adds this bundle to the login items or removes it; NULL, or what went wrong (to be freed).
char *clSetLoginItem(int on) {
	@autoreleasepool {
		SMAppService *app = [SMAppService mainAppService];
		NSError *err = nil;
		BOOL ok = on ? [app registerAndReturnError:&err] : [app unregisterAndReturnError:&err];
		return ok ? NULL : strdup((err.localizedDescription ?: @"unknown error").UTF8String);
	}
}

// clOpenLoginItems opens System Settings' Login Items.
void clOpenLoginItems(void) { [SMAppService openSystemSettingsLoginItems]; }
