#ifndef CL_HOTKEY_H
#define CL_HOTKEY_H
int clRegisterHotKey(int id, int keyCode, int nsModifiers);
void clUnregisterAllHotKeys(void);
extern void goHotKey(int id);
#endif
