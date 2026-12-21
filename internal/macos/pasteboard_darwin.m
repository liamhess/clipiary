// NSPasteboard, NSWorkspace and NSUserDefaults for the clipboard capture and the v1 import
// (see pasteboard_darwin.go). Strings cross as UTF-8 bytes with a length; the caller frees them.
#import <Cocoa/Cocoa.h>
#include "pasteboard_darwin.h"

static void onMainSync(dispatch_block_t b) {
	if ([NSThread isMainThread]) {
		b();
	} else {
		dispatch_sync(dispatch_get_main_queue(), b);
	}
}

static CLBytes bytesOf(NSData *d) {
	CLBytes out = {NULL, 0};
	if (d == nil || d.length == 0) {
		return out;
	}
	out.p = malloc(d.length);
	memcpy(out.p, d.bytes, d.length);
	out.n = (int)d.length;
	return out;
}

static CLBytes utf8Of(NSString *s) {
	if (s == nil) {
		CLBytes none = {NULL, -1};
		return none;
	}
	CLBytes b = bytesOf([s dataUsingEncoding:NSUTF8StringEncoding]);
	if (b.p == NULL) {
		b.n = 0; // an empty string, not none
	}
	return b;
}

long clPasteboardChangeCount(void) {
	__block long n = 0;
	onMainSync(^{
		n = (long)[NSPasteboard generalPasteboard].changeCount;
	});
	return n;
}

CLClip clPasteboardRead(int rich) {
	__block CLClip c;
	memset(&c, 0, sizeof c);
	c.text.n = -1;
	c.html.n = -1;
	onMainSync(^{
		@autoreleasepool {
			NSPasteboard *pb = [NSPasteboard generalPasteboard];
			c.changeCount = (long)pb.changeCount;
			c.types = utf8Of([pb.types componentsJoinedByString:@"\n"] ?: @"");
			NSString *text = [pb stringForType:NSPasteboardTypeString];
			if (text != nil) {
				c.text = utf8Of(text);
				if (rich) {
					c.rtf = bytesOf([pb dataForType:NSPasteboardTypeRTF]);
					c.html = utf8Of([pb stringForType:NSPasteboardTypeHTML]);
				}
				return;
			}
			// no text: an image, as PNG (v1: NSImage → TIFF → bitmap → PNG)
			NSImage *img = [[NSImage alloc] initWithPasteboard:pb];
			if (img != nil) {
				NSData *tiff = img.TIFFRepresentation;
				NSBitmapImageRep *rep = tiff ? [NSBitmapImageRep imageRepWithData:tiff] : nil;
				c.png = bytesOf([rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}]);
			}
		}
	});
	return c;
}

// clPasteboardReadText: only the plain text, never the image (which clPasteboardRead turns into a PNG)
CLBytes clPasteboardReadText(void) {
	__block CLBytes out;
	onMainSync(^{
		@autoreleasepool {
			out = utf8Of([[NSPasteboard generalPasteboard] stringForType:NSPasteboardTypeString]);
		}
	});
	return out;
}

void clClipFree(CLClip c) {
	free(c.types.p);
	free(c.text.p);
	free(c.rtf.p);
	free(c.html.p);
	free(c.png.p);
}

static NSString *stringOf(CLBytes b) {
	if (b.n < 0) {
		return nil;
	}
	return [[NSString alloc] initWithBytes:b.p length:b.n encoding:NSUTF8StringEncoding] ?: @"";
}

long clPasteboardWrite(CLBytes text, CLBytes rtf, CLBytes html, CLBytes png) {
	__block long n = -1;
	onMainSync(^{
		@autoreleasepool {
			NSPasteboard *pb = [NSPasteboard generalPasteboard];
			[pb clearContents];
			BOOL ok;
			if (png.n > 0) {
				NSImage *img = [[NSImage alloc] initWithData:[NSData dataWithBytes:png.p length:png.n]];
				ok = img != nil && [pb writeObjects:@[ img ]];
			} else {
				// one item with every form (v1's writeClipboardSnapshot): apps take the richest they read
				NSPasteboardItem *item = [NSPasteboardItem new];
				if (rtf.n > 0) {
					[item setData:[NSData dataWithBytes:rtf.p length:rtf.n] forType:NSPasteboardTypeRTF];
				}
				NSString *h = stringOf(html);
				if (h.length > 0) {
					[item setString:h forType:NSPasteboardTypeHTML];
				}
				[item setString:stringOf(text) ?: @"" forType:NSPasteboardTypeString];
				ok = [pb writeObjects:@[ item ]];
			}
			n = ok ? (long)pb.changeCount : -1;
		}
	});
	return n;
}

CLBytes clFrontmostApp(void) {
	__block CLBytes out;
	onMainSync(^{
		NSRunningApplication *app = [[NSWorkspace sharedWorkspace] frontmostApplication];
		NSString *s = [NSString stringWithFormat:@"%@\n%@", app.bundleIdentifier ?: @"", app.localizedName ?: @""];
		out = utf8Of(app ? s : @"");
	});
	return out;
}

// clDefaultsJSON: an app's preferences (CFPreferences, as `defaults read` sees them) as JSON,
// only the values JSON has (strings, numbers, booleans, arrays and dictionaries of those).
static id jsonable(id v) {
	if ([v isKindOfClass:[NSString class]] || [v isKindOfClass:[NSNumber class]]) {
		return v;
	}
	if ([v isKindOfClass:[NSArray class]]) {
		NSMutableArray *a = [NSMutableArray array];
		for (id e in (NSArray *)v) {
			id j = jsonable(e);
			if (j) {
				[a addObject:j];
			}
		}
		return a;
	}
	if ([v isKindOfClass:[NSDictionary class]]) {
		NSMutableDictionary *d = [NSMutableDictionary dictionary];
		[(NSDictionary *)v enumerateKeysAndObjectsUsingBlock:^(id k, id e, BOOL *stop) {
			id j = jsonable(e);
			if (j && [k isKindOfClass:[NSString class]]) {
				d[k] = j;
			}
		}];
		return d;
	}
	return nil;
}

CLBytes clDefaultsJSON(const char *domain) {
	@autoreleasepool {
		CFStringRef app = CFStringCreateWithCString(NULL, domain, kCFStringEncodingUTF8);
		CFArrayRef keys = CFPreferencesCopyKeyList(app, kCFPreferencesCurrentUser, kCFPreferencesAnyHost);
		NSDictionary *all = @{};
		if (keys != NULL) {
			CFDictionaryRef d = CFPreferencesCopyMultiple(keys, app, kCFPreferencesCurrentUser, kCFPreferencesAnyHost);
			if (d != NULL) {
				all = CFBridgingRelease(d);
			}
			CFRelease(keys);
		}
		CFRelease(app);
		NSData *json = [NSJSONSerialization dataWithJSONObject:jsonable(all) options:0 error:nil];
		return bytesOf(json ?: [@"{}" dataUsingEncoding:NSUTF8StringEncoding]);
	}
}
