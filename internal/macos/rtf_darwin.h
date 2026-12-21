#ifndef CL_RTF_H
#define CL_RTF_H
typedef struct {
	void *p;
	int n;
} CLRTFBytes;
CLRTFBytes clRTFRuns(const void *rtf, int n);
#endif
