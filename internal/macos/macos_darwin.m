// AppKit glue for the menu bar item and the panel window (see macos_darwin.go).
// Every exported function is safe to call from any thread: it runs on the main
// thread, inline when already there.
#import <Cocoa/Cocoa.h>
#include <stdlib.h>
#include "macos_darwin.h"

static void onMain(dispatch_block_t b) {
	if ([NSThread isMainThread]) {
		b();
	} else {
		dispatch_sync(dispatch_get_main_queue(), b);
	}
}

static NSStatusItem *statusItem;
static NSWindow *panel;
static NSWindow *preview;
static NSRunningApplication *previousApp;
static NSRunningApplication *lastOtherApp; // the app that was last in front, not counting Clipiary
static BOOL placing; // our own setFrame: not a user resize

// The status item's frame on screen (NSZeroRect without one).
static NSRect statusItemRect(void) {
	NSStatusBarButton *b = statusItem.button;
	if (b == nil || b.window == nil) {
		return NSZeroRect;
	}
	return [b.window convertRectToScreen:[b convertRect:b.bounds toView:nil]];
}

static BOOL mouseOverStatusItem(void) {
	return NSPointInRect([NSEvent mouseLocation], statusItemRect());
}

@interface CLTarget : NSObject
@end

@implementation CLTarget
- (void)statusItemClicked:(id)sender {
	NSEvent *e = [NSApp currentEvent];
	BOOL right = e.type == NSEventTypeRightMouseUp || (e.modifierFlags & NSEventModifierFlagControl) != 0;
	goStatusItemClicked(right ? 1 : 0);
}
- (void)menuItemChosen:(NSMenuItem *)item {
	goMenuItemChosen((int)item.tag);
}
- (void)panelResignedKey:(NSNotification *)n {
	// resizing (the frame's edge) or a click on the status item, whose own toggle closes the panel:
	// closing here would make that click reopen it
	if (NSPointInRect([NSEvent mouseLocation], NSInsetRect(panel.frame, -6, -6)) || mouseOverStatusItem()) {
		return;
	}
	goPanelLostFocus(1);
}
- (void)appResignedActive:(NSNotification *)n {
	if (panel.isVisible && !mouseOverStatusItem()) {
		goPanelLostFocus(2);
	}
}
- (void)appBecameActive:(NSNotification *)n {
	goAppActivated();
}
- (void)otherAppActivated:(NSNotification *)n {
	NSRunningApplication *app = n.userInfo[NSWorkspaceApplicationKey];
	if (app != nil && ![app isEqual:[NSRunningApplication currentApplication]]) {
		lastOtherApp = app;
	}
}
- (void)panelEndedResize:(NSNotification *)n {
	if (!placing) {
		goPanelResized((int)panel.frame.size.width, (int)panel.frame.size.height);
	}
}
@end

static CLTarget *target;

// The callbacks' receiver, made by whichever setup runs first (the panel's is before the status item's):
// observers added for a nil one are silently dropped.
static CLTarget *theTarget(void) {
	if (target == nil) {
		target = [CLTarget new];
	}
	return target;
}

void clCreateStatusItem(void) {
	onMain(^{
		theTarget();
		statusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
		statusItem.behavior = NSStatusItemBehaviorRemovalAllowed;
		NSImage *img = [NSImage imageWithSystemSymbolName:@"doc.on.clipboard" accessibilityDescription:@"Clipiary"];
		img.template = YES;
		statusItem.button.image = img;
		statusItem.button.imagePosition = NSImageLeft;
		statusItem.button.target = target;
		statusItem.button.action = @selector(statusItemClicked:);
		[statusItem.button sendActionOn:NSEventMaskLeftMouseUp | NSEventMaskRightMouseUp];
	});
}

void clSetStatusItemState(int highlighted, int disabled) {
	onMain(^{
		statusItem.button.highlighted = highlighted != 0;
		statusItem.button.appearsDisabled = disabled != 0;
	});
}

void clShowStatusMenu(int withUpdates) {
	// async: the menu tracks (blocks) until it closes, and the caller may be waiting
	dispatch_async(dispatch_get_main_queue(), ^{
		NSMenu *m = [NSMenu new];
		NSMenuItem *show = [[NSMenuItem alloc] initWithTitle:@"Show Clipiary" action:@selector(menuItemChosen:) keyEquivalent:@""];
		show.target = target;
		show.tag = CL_MENU_SHOW;
		[m addItem:show];
		if (withUpdates) {
			NSMenuItem *upd = [[NSMenuItem alloc] initWithTitle:@"Check for Updates…" action:@selector(menuItemChosen:) keyEquivalent:@""];
			upd.target = target;
			upd.tag = CL_MENU_UPDATES;
			[m addItem:upd];
		}
		[m addItem:[NSMenuItem separatorItem]];
		NSMenuItem *quit = [[NSMenuItem alloc] initWithTitle:@"Quit Clipiary" action:@selector(menuItemChosen:) keyEquivalent:@""];
		quit.target = target;
		quit.tag = CL_MENU_QUIT;
		[m addItem:quit];
		statusItem.menu = m;
		[statusItem.button performClick:nil];
		statusItem.menu = nil;
	});
}

void clSetupPanel(void *window, int minW, int minH, int maxW) {
	onMain(^{
		panel = (__bridge NSWindow *)window;
		panel.styleMask |= NSWindowStyleMaskResizable;
		panel.minSize = NSMakeSize(minW, minH);
		panel.maxSize = NSMakeSize(maxW, CGFLOAT_MAX);
		panel.hidesOnDeactivate = NO;
		panel.restorable = NO;
		// v1's: over full-screen apps, on the active Space, not in ⌘` cycling
		panel.level = NSFloatingWindowLevel;
		panel.collectionBehavior = NSWindowCollectionBehaviorAuxiliary | NSWindowCollectionBehaviorStationary |
			NSWindowCollectionBehaviorMoveToActiveSpace | NSWindowCollectionBehaviorFullScreenAuxiliary;
		NSNotificationCenter *nc = [NSNotificationCenter defaultCenter];
		theTarget();
		[nc addObserver:target selector:@selector(panelResignedKey:) name:NSWindowDidResignKeyNotification object:panel];
		[nc addObserver:target selector:@selector(panelEndedResize:) name:NSWindowDidEndLiveResizeNotification object:panel];
		[nc addObserver:target selector:@selector(appResignedActive:) name:NSApplicationDidResignActiveNotification object:nil];
		[nc addObserver:target selector:@selector(appBecameActive:) name:NSApplicationDidBecomeActiveNotification object:nil];
		NSRunningApplication *front = [[NSWorkspace sharedWorkspace] frontmostApplication];
		if (![front isEqual:[NSRunningApplication currentApplication]]) {
			lastOtherApp = front;
		}
		[[[NSWorkspace sharedWorkspace] notificationCenter] addObserver:target selector:@selector(otherAppActivated:)
			name:NSWorkspaceDidActivateApplicationNotification object:nil];
	});
}

// windowOpen: the panel or another real window (the settings) is on screen; the status item's and the
// preview's don't count.
static BOOL windowOpen(void) {
	if (panel.isVisible) {
		return YES;
	}
	for (NSWindow *w in NSApp.windows) {
		if (w != preview && w.isVisible && w.canBecomeMainWindow) {
			return YES;
		}
	}
	return NO;
}

int clWindowOpen(void) {
	__block int v = 0;
	onMain(^{
		v = windowOpen() ? 1 : 0;
	});
	return v;
}

// clShowPanel remembers the app in front, activates Clipiary and shows the panel below the status item
// (v1's FloatingPanel.open): left edge at the item, kept on screen, at most as tall as the space below it.
void clShowPanel(int width, int height) {
	onMain(^{
		NSRunningApplication *front = [[NSWorkspace sharedWorkspace] frontmostApplication];
		if (![front isEqual:[NSRunningApplication currentApplication]]) {
			previousApp = front;
		} else if (previousApp == nil && !windowOpen()) {
			// ⌘Tab or the Dock brought Clipiary to the front before the panel: pasting goes to the app before it
			previousApp = lastOtherApp;
		}
		NSScreen *screen = [NSScreen mainScreen];
		NSRect item = statusItemRect();
		if (!NSIsEmptyRect(item)) {
			for (NSScreen *s in [NSScreen screens]) {
				if (NSPointInRect(NSMakePoint(NSMidX(item), NSMidY(item)), s.frame)) {
					screen = s;
				}
			}
		}
		NSSize size = NSMakeSize(width, height);
		NSPoint origin;
		if (screen == nil) {
			origin = panel.frame.origin;
		} else if (!NSIsEmptyRect(item)) {
			NSRect vis = screen.visibleFrame;
			size.width = MIN(size.width, vis.size.width);
			size.height = MIN(size.height, NSMinY(item) - NSMinY(vis));
			origin = NSMakePoint(MIN(NSMinX(item), NSMaxX(vis) - size.width), NSMinY(item) - size.height);
		} else {
			NSRect vis = screen.visibleFrame;
			size.width = MIN(size.width, vis.size.width);
			size.height = MIN(size.height, vis.size.height);
			origin = NSMakePoint(NSMidX(vis) - size.width / 2, NSMidY(vis) - size.height / 2);
		}
		placing = YES;
		[panel setFrame:NSMakeRect(origin.x, origin.y, size.width, size.height) display:YES];
		placing = NO;
		[NSApp activateIgnoringOtherApps:YES];
		[panel orderFrontRegardless];
		[panel makeKeyWindow];
		[panel invalidateShadow];
		statusItem.button.highlighted = YES;
	});
}

void clHidePanel(void) {
	onMain(^{
		[panel orderOut:nil];
		statusItem.button.highlighted = NO;
		// back to where the user was, unless they already went elsewhere (⌘-Tab)
		NSRunningApplication *prev = previousApp;
		previousApp = nil;
		if ([[[NSWorkspace sharedWorkspace] frontmostApplication] isEqual:[NSRunningApplication currentApplication]]) {
			[prev activateWithOptions:0];
		}
	});
}

int clPanelVisible(void) {
	__block int v = 0;
	onMain(^{
		v = panel.isVisible ? 1 : 0;
	});
	return v;
}

void clSetupPreview(void *window) {
	onMain(^{
		preview = (__bridge NSWindow *)window;
		preview.level = NSFloatingWindowLevel;
		preview.hidesOnDeactivate = NO;
		preview.restorable = NO;
		preview.ignoresMouseEvents = NO;
		preview.collectionBehavior = NSWindowCollectionBehaviorAuxiliary | NSWindowCollectionBehaviorMoveToActiveSpace |
			NSWindowCollectionBehaviorFullScreenAuxiliary;
	});
}

// clShowPreview puts the preview beside the panel, its middle at the row's (v1's popover on the row's
// trailing edge): right of the panel if it fits, else left; kept on the screen. Never key: the panel keeps the keys.
void clShowPreview(double rx, double ry, double rw, double rh, int width, int height) {
	onMain(^{
		if (preview == nil || panel == nil) {
			return;
		}
		NSRect pf = panel.frame;
		NSScreen *screen = panel.screen ?: [NSScreen mainScreen];
		NSRect vis = screen.visibleFrame;
		CGFloat gap = 6;
		CGFloat w = MIN(width, vis.size.width), h = MIN(height, vis.size.height);
		CGFloat x = NSMaxX(pf) + gap;
		if (x + w > NSMaxX(vis)) {
			x = MAX(NSMinX(vis), NSMinX(pf) - gap - w);
		}
		CGFloat rowMid = NSMaxY(pf) - (ry + rh / 2);
		CGFloat y = MIN(MAX(rowMid - h / 2, NSMinY(vis)), NSMaxY(vis) - h);
		[preview setFrame:NSMakeRect(x, y, w, h) display:YES];
		[preview orderFrontRegardless];
		[preview invalidateShadow];
	});
}

void clHidePreview(void) {
	onMain(^{
		[preview orderOut:nil];
	});
}

// clActivate brings Clipiary to the front (its settings window takes the keys then).
void clActivate(void) {
	onMain(^{
		[NSApp activateIgnoringOtherApps:YES];
	});
}

// clSetInAppSwitcher makes Clipiary a regular app (in ⌘Tab's switcher, and so in the Dock) or an accessory
// one. Changing it can take the focus from the window it's changed in (the settings): that gets it back.
void clSetInAppSwitcher(int on) {
	onMain(^{
		NSApplicationActivationPolicy policy = on ? NSApplicationActivationPolicyRegular : NSApplicationActivationPolicyAccessory;
		if (NSApp.activationPolicy == policy) {
			return;
		}
		NSWindow *key = NSApp.keyWindow;
		[NSApp setActivationPolicy:policy];
		if (key != nil) {
			dispatch_async(dispatch_get_main_queue(), ^{
				[NSApp activateIgnoringOtherApps:YES];
				[key makeKeyAndOrderFront:nil];
			});
		}
	});
}

// The theme's native look (internal/themes.Look): the panel's vibrancy below the page (v1's
// SwiftUI materials as their nearest AppKit ones), in the panel's rounded shape, and every window's
// appearance (the material's tint, the scroll bars, the settings window's title bar).
static NSVisualEffectView *panelEffect;

static NSImage *roundedMask(CGFloat r) {
	CGFloat side = r * 2 + 1;
	NSImage *img = [NSImage imageWithSize:NSMakeSize(side, side) flipped:NO drawingHandler:^BOOL(NSRect rect) {
		[[NSColor blackColor] setFill];
		[[NSBezierPath bezierPathWithRoundedRect:rect xRadius:r yRadius:r] fill];
		return YES;
	}];
	img.capInsets = NSEdgeInsetsMake(r, r, r, r);
	img.resizingMode = NSImageResizingModeStretch;
	return img;
}

void clSetLook(void *settingsWindow, int material, int appearance, double radius) {
	onMain(^{
		NSAppearance *look = nil;
		if (appearance == CL_APPEARANCE_DARK) {
			look = [NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];
		} else if (appearance == CL_APPEARANCE_LIGHT) {
			look = [NSAppearance appearanceNamed:NSAppearanceNameAqua];
		}
		NSWindow *settings = (__bridge NSWindow *)settingsWindow;
		for (NSWindow *w in @[ panel ?: (id)[NSNull null], preview ?: (id)[NSNull null], settings ?: (id)[NSNull null] ]) {
			if ([w isKindOfClass:[NSWindow class]]) {
				w.appearance = look;
			}
		}
		if (panel == nil) {
			return;
		}
		NSView *content = panel.contentView;
		if (material == CL_MATERIAL_NONE) {
			panelEffect.hidden = YES;
		} else {
			if (panelEffect == nil) {
				panelEffect = [[NSVisualEffectView alloc] initWithFrame:content.bounds];
				panelEffect.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
				panelEffect.blendingMode = NSVisualEffectBlendingModeBehindWindow;
				panelEffect.state = NSVisualEffectStateActive;
				[content addSubview:panelEffect positioned:NSWindowBelow relativeTo:nil];
			}
			// SwiftUI's materials (v1's) let the desktop through far more than AppKit's popover or menu: the
			// sidebar's is the nearest to its regular one
			NSVisualEffectMaterial m = NSVisualEffectMaterialSidebar;
			switch (material) {
			case CL_MATERIAL_ULTRA_THIN: m = NSVisualEffectMaterialFullScreenUI; break;
			case CL_MATERIAL_THIN: m = NSVisualEffectMaterialSidebar; break;
			case CL_MATERIAL_THICK: m = NSVisualEffectMaterialMenu; break;
			case CL_MATERIAL_ULTRA_THICK: m = NSVisualEffectMaterialPopover; break;
			}
			// trying others: CLIPIARY_DEBUG_MATERIAL=<NSVisualEffectMaterial's number> for every material theme
			const char *debug = getenv("CLIPIARY_DEBUG_MATERIAL");
			if (debug != NULL && *debug != 0) {
				m = (NSVisualEffectMaterial)atoi(debug);
			}
			panelEffect.material = m;
			panelEffect.maskImage = roundedMask(radius);
			panelEffect.frame = content.bounds;
			panelEffect.hidden = NO;
		}
		[panel invalidateShadow];
	});
}

// clPlaceOnPanelScreen moves window to the middle of the screen the panel is on (the status item's when
// it's closed), unless it's on that screen already (where the user may have moved it).
void clPlaceOnPanelScreen(void *window) {
	onMain(^{
		NSWindow *w = (__bridge NSWindow *)window;
		NSScreen *screen = nil;
		if (panel != nil && panel.visible) {
			screen = panel.screen;
		}
		if (screen == nil) {
			NSRect item = statusItemRect();
			for (NSScreen *s in [NSScreen screens]) {
				if (!NSIsEmptyRect(item) && NSPointInRect(NSMakePoint(NSMidX(item), NSMidY(item)), s.frame)) {
					screen = s;
				}
			}
		}
		if (screen == nil || w == nil || (w.visible && w.screen == screen)) {
			return;
		}
		if (w.screen == screen && NSIntersectsRect(w.frame, screen.visibleFrame)) {
			return;
		}
		NSRect vis = screen.visibleFrame;
		NSSize size = NSMakeSize(MIN(w.frame.size.width, vis.size.width), MIN(w.frame.size.height, vis.size.height));
		[w setFrame:NSMakeRect(NSMidX(vis) - size.width / 2, NSMidY(vis) - size.height / 2, size.width, size.height) display:NO];
	});
}
