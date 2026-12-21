// RTF → runs of one formatting, for the Markdown conversion (v1's RTFConverter read the same).
#import <Cocoa/Cocoa.h>
#include "rtf_darwin.h"

CLRTFBytes clRTFRuns(const void *rtf, int n) {
	CLRTFBytes out = {NULL, 0};
	@autoreleasepool {
		NSAttributedString *s = [[NSAttributedString alloc] initWithRTF:[NSData dataWithBytes:rtf length:n] documentAttributes:nil];
		if (s == nil) {
			return out;
		}
		NSMutableArray *runs = [NSMutableArray array];
		[s enumerateAttributesInRange:NSMakeRange(0, s.length) options:0 usingBlock:^(NSDictionary *attrs, NSRange r, BOOL *stop) {
			NSFont *font = attrs[NSFontAttributeName];
			NSFontTraitMask traits = font ? [[NSFontManager sharedFontManager] traitsOfFont:font] : 0;
			NSMutableDictionary *run = [@{ @"text": [s.string substringWithRange:r] } mutableCopy];
			if (traits & NSBoldFontMask) run[@"bold"] = @YES;
			if (traits & NSItalicFontMask) run[@"italic"] = @YES;
			if (traits & NSFixedPitchFontMask) run[@"mono"] = @YES;
			if (font) run[@"size"] = @(font.pointSize);
			id link = attrs[NSLinkAttributeName];
			if ([link isKindOfClass:[NSURL class]]) run[@"link"] = [(NSURL *)link absoluteString];
			else if ([link isKindOfClass:[NSString class]]) run[@"link"] = link;
			[runs addObject:run];
		}];
		NSData *json = [NSJSONSerialization dataWithJSONObject:runs options:0 error:nil];
		if (json.length > 0) {
			out.p = malloc(json.length);
			memcpy(out.p, json.bytes, json.length);
			out.n = (int)json.length;
		}
	}
	return out;
}
