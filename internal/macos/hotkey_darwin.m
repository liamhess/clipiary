// Global hotkeys (Carbon's RegisterEventHotKey, as v1's GlobalHotKeyManager): see hotkey_darwin.go.
#import <Cocoa/Cocoa.h>
#import <Carbon/Carbon.h>
#include "hotkey_darwin.h"

static EventHandlerRef handler;
static NSMutableDictionary<NSNumber *, NSValue *> *refs;

static OSStatus onHotKey(EventHandlerCallRef call, EventRef event, void *data) {
	EventHotKeyID hk;
	if (GetEventParameter(event, kEventParamDirectObject, typeEventHotKeyID, NULL, sizeof hk, NULL, &hk) == noErr && hk.signature == 'CLIP') {
		goHotKey((int)hk.id);
	}
	return noErr;
}

static void hkMain(dispatch_block_t b) {
	if ([NSThread isMainThread]) {
		b();
	} else {
		dispatch_sync(dispatch_get_main_queue(), b);
	}
}

int clRegisterHotKey(int id, int keyCode, int nsModifiers) {
	__block int ok = 0;
	hkMain(^{
		if (handler == NULL) {
			EventTypeSpec spec = {kEventClassKeyboard, kEventHotKeyPressed};
			InstallApplicationEventHandler(NewEventHandlerUPP(onHotKey), 1, &spec, NULL, &handler);
			refs = [NSMutableDictionary dictionary];
		}
		// NSEvent's modifier bits → Carbon's
		UInt32 mods = 0;
		if (nsModifiers & NSEventModifierFlagCommand) mods |= cmdKey;
		if (nsModifiers & NSEventModifierFlagShift) mods |= shiftKey;
		if (nsModifiers & NSEventModifierFlagOption) mods |= optionKey;
		if (nsModifiers & NSEventModifierFlagControl) mods |= controlKey;
		EventHotKeyID hk = {'CLIP', (UInt32)id};
		EventHotKeyRef ref = NULL;
		if (RegisterEventHotKey((UInt32)keyCode, mods, hk, GetApplicationEventTarget(), 0, &ref) == noErr) {
			refs[@(id)] = [NSValue valueWithPointer:ref];
			ok = 1;
		}
	});
	return ok;
}

void clUnregisterAllHotKeys(void) {
	hkMain(^{
		for (NSValue *v in refs.allValues) {
			UnregisterEventHotKey((EventHotKeyRef)v.pointerValue);
		}
		[refs removeAllObjects];
	});
}
