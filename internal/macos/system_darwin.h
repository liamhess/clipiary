#ifndef CL_SYSTEM_H
#define CL_SYSTEM_H

typedef struct {
	void *p;
	int n;
} CLSysBytes;

int clAXTrusted(void);
void clPostPaste(void);
void clWaitKeyUp(int keyCode, int timeoutMs);
CLSysBytes clAppIcon(const char *bundleID, int px);
CLSysBytes clLocale(void);
int clOtherInstances(int *older);

#endif
