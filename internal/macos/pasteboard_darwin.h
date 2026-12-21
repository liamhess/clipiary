#ifndef CL_PASTEBOARD_H
#define CL_PASTEBOARD_H

// bytes with a length; n < 0: none (a nil string)
typedef struct {
	void *p;
	int n;
} CLBytes;

typedef struct {
	long changeCount;
	CLBytes types; // newline-separated
	CLBytes text;
	CLBytes rtf;
	CLBytes html;
	CLBytes png; // only without text
} CLClip;

long clPasteboardChangeCount(void);
CLClip clPasteboardRead(int rich);
CLBytes clPasteboardReadText(void); // n < 0: no text
void clClipFree(CLClip c);
long clPasteboardWrite(CLBytes text, CLBytes rtf, CLBytes html, CLBytes png);
CLBytes clFrontmostApp(void);
CLBytes clDefaultsJSON(const char *domain);

#endif
