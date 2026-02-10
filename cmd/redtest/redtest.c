#include <u.h>
#include <libc.h>
#include <draw.h>
#include <thread.h>
#include <keyboard.h>

void
threadmain(int argc, char **argv)
{
	Image *green;
	Point sz, p;

	USED(argc);
	USED(argv);

	if(initdraw(nil, nil, "redtest") < 0)
		sysfatal("initdraw: %r");

	green = allocimage(display, Rect(0,0,1,1), RGB24, 1, DGreen);
	if(green == nil)
		sysfatal("allocimage: %r");

	/* white background */
	draw(screen, screen->r, display->white, nil, ZP);

	/* center "Hello World" */
	sz = stringsize(font, "Hello World");
	p.x = (screen->r.min.x + screen->r.max.x - sz.x) / 2;
	p.y = (screen->r.min.y + screen->r.max.y - sz.y) / 2;
	string(screen, p, green, ZP, font, "Hello World");

	flushimage(display, 1);

	sleep(5000);
	threadexitsall(nil);
}
