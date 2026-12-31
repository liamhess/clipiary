#ifndef CL_MACOS_H
#define CL_MACOS_H

enum { CL_MENU_SHOW = 1, CL_MENU_UPDATES = 2, CL_MENU_QUIT = 3 };

void clCreateStatusItem(void);
void clSetStatusItemState(int highlighted, int disabled);
void clShowStatusMenu(int withUpdates);
void clSetupPanel(void *window, int minW, int minH, int maxW);
void clShowPanel(int width, int height);
void clHidePanel(void);
int clPanelVisible(void);
void clSetupPreview(void *window);
void clShowPreview(double rx, double ry, double rw, double rh, int width, int height);
void clHidePreview(void);
void clActivate(void);
void clSetInAppSwitcher(int on);
int clWindowOpen(void);

enum { CL_MATERIAL_NONE, CL_MATERIAL_ULTRA_THIN, CL_MATERIAL_THIN, CL_MATERIAL_REGULAR, CL_MATERIAL_THICK, CL_MATERIAL_ULTRA_THICK };
enum { CL_APPEARANCE_SYSTEM, CL_APPEARANCE_DARK, CL_APPEARANCE_LIGHT };
void clPlaceOnPanelScreen(void *window);
void clSetLook(void *settingsWindow, int material, int appearance, double radius);

// implemented in Go (macos_darwin.go)
extern void goStatusItemClicked(int right);
extern void goMenuItemChosen(int tag);
extern void goPanelLostFocus(int why); // 1: resigned key, 2: the app resigned active
extern void goPanelResized(int width, int height);
extern void goAppActivated(void);

#endif
