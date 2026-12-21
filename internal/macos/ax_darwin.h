#ifndef CL_AX_H
#define CL_AX_H

#include "pasteboard_darwin.h"

typedef struct {
	CLBytes text; // n < 0: none read
	int secure;
	CLBytes reason;
} CLSelection;

void clStartAppMonitor(void);
int clFrontmostPID(void);
void clAttachObserver(int pid);
void clActivateThirdParty(int pid);
CLSelection clReadSelection(int pid);
void clSelectionFree(CLSelection s);
int clInputMonitoringTrusted(void);
int clRequestInputMonitoring(void);
int clStartPasteTap(void);
void clStartPasteMonitor(void);
void clPostCopy(void);
void clOpenURL(const char *url);

// implemented in Go (ax_darwin.go)
extern void goFrontmostChanged(void);
extern void goSelectionEvent(void);
extern void goCommandV(int early);

#endif
