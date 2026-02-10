#define Cursor OSXCursor
#define Point OSXPoint
#define Rect OSXRect

#import <Cocoa/Cocoa.h>
#import <Metal/Metal.h>
#import <QuartzCore/CAMetalLayer.h>
#import <CoreFoundation/CoreFoundation.h>
#import <mach/mach_time.h>

#undef Cursor
#undef Point
#undef Rect

#include "cocoa.h"

#define LOG if(0)NSLog

// Helper: dispatch synchronously to the main queue, but if we're
// already on the main thread, run the block directly to avoid deadlock.
static inline void
run_on_main_sync(void (^block)(void))
{
	if([NSThread isMainThread])
		block();
	else
		dispatch_sync(dispatch_get_main_queue(), block);
}

@class DrawView;
@class DrawLayer;

@interface AppDelegate : NSObject<NSApplicationDelegate>
@end

static AppDelegate *myApp = NULL;

@implementation AppDelegate
- (void)applicationDidFinishLaunching:(id)arg
{
	NSMenu *m, *sm;

	LOG(@"applicationDidFinishLaunching");

	sm = [NSMenu new];
	[sm addItemWithTitle:@"Toggle Full Screen" action:@selector(toggleFullScreen:) keyEquivalent:@"f"];
	[sm addItemWithTitle:@"Hide" action:@selector(hide:) keyEquivalent:@"h"];
	[sm addItemWithTitle:@"Quit" action:@selector(terminate:) keyEquivalent:@"q"];
	m = [NSMenu new];
	[m addItemWithTitle:@"DEVDRAW" action:NULL keyEquivalent:@""];
	[m setSubmenu:sm forItem:[m itemWithTitle:@"DEVDRAW"]];
	[NSApp setMainMenu:m];

	goStarted();
}

- (BOOL)applicationShouldTerminateAfterLastWindowClosed:(NSApplication *)theApplication {
	return YES;
}
@end

@interface DrawLayer : CAMetalLayer
@property (nonatomic, retain) id<MTLCommandQueue> cmd;
@property (nonatomic, retain) id<MTLTexture> texture;
@end

@implementation DrawLayer
- (void)display
{
	@autoreleasepool{
		LOG(@"DrawLayer display: texture=%p %dx%d", self.texture,
			(int)self.texture.width, (int)self.texture.height);
		id<CAMetalDrawable> drawable = [self nextDrawable];
		if(!drawable){
			LOG(@"DrawLayer display: no drawable, retrying");
			[self setNeedsDisplay];
			return;
		}
		LOG(@"DrawLayer display: drawable=%p tex=%dx%d",
			drawable, (int)drawable.texture.width, (int)drawable.texture.height);

		id<MTLCommandBuffer> cbuf = [self.cmd commandBuffer];
		id<MTLBlitCommandEncoder> blit = [cbuf blitCommandEncoder];
		[blit copyFromTexture:self.texture
			sourceSlice:0
			sourceLevel:0
			sourceOrigin:MTLOriginMake(0, 0, 0)
			sourceSize:MTLSizeMake(self.texture.width, self.texture.height, self.texture.depth)
			toTexture:drawable.texture
			destinationSlice:0
			destinationLevel:0
			destinationOrigin:MTLOriginMake(0, 0, 0)];
		[blit endEncoding];

		[cbuf presentDrawable:drawable];
		drawable = nil;
		[cbuf addCompletedHandler:^(id<MTLCommandBuffer> cmdBuff){
			if(cmdBuff.error){
				NSLog(@"command buffer finished with error: %@",
					cmdBuff.error.localizedDescription);
			}
		}];
		[cbuf commit];
	}
}
@end

static uint32_t
msec(void)
{
	static mach_timebase_info_data_t tb;
	if(tb.denom == 0)
		mach_timebase_info(&tb);
	return (uint32_t)(mach_absolute_time() * tb.numer / tb.denom / 1000000);
}

/* Key conversion table matching C mac-screen.m keycvt exactly. */
static int
keycvt(int code)
{
	switch(code){
	case '\r': return '\n';
	case 127: return '\b';
	case NSUpArrowFunctionKey: return 0xF00E;
	case NSDownArrowFunctionKey: return 0x80;
	case NSLeftArrowFunctionKey: return 0xF011;
	case NSRightArrowFunctionKey: return 0xF012;
	case NSInsertFunctionKey: return 0xF014;
	case NSDeleteFunctionKey: return 0x7f;
	case NSHomeFunctionKey: return 0xF00D;
	case NSEndFunctionKey: return 0xF018;
	case NSPageUpFunctionKey: return 0xF00F;
	case NSPageDownFunctionKey: return 0xF013;
	case NSF1FunctionKey: return 0xF001;
	case NSF2FunctionKey: return 0xF002;
	case NSF3FunctionKey: return 0xF003;
	case NSF4FunctionKey: return 0xF004;
	case NSF5FunctionKey: return 0xF005;
	case NSF6FunctionKey: return 0xF006;
	case NSF7FunctionKey: return 0xF007;
	case NSF8FunctionKey: return 0xF008;
	case NSF9FunctionKey: return 0xF009;
	case NSF10FunctionKey: return 0xF00A;
	case NSF11FunctionKey: return 0xF00B;
	case NSF12FunctionKey: return 0xF00C;
	case NSBeginFunctionKey:
	case NSPrintScreenFunctionKey:
	case NSScrollLockFunctionKey:
	case NSF13FunctionKey:
	case NSF14FunctionKey:
	case NSF15FunctionKey:
	case NSF16FunctionKey:
	case NSF17FunctionKey:
	case NSF18FunctionKey:
	case NSF19FunctionKey:
	case NSF20FunctionKey:
	case NSF21FunctionKey:
	case NSF22FunctionKey:
	case NSF23FunctionKey:
	case NSF24FunctionKey:
	case NSF25FunctionKey:
	case NSF26FunctionKey:
	case NSF27FunctionKey:
	case NSF28FunctionKey:
	case NSF29FunctionKey:
	case NSF30FunctionKey:
	case NSF31FunctionKey:
	case NSF32FunctionKey:
	case NSF33FunctionKey:
	case NSF34FunctionKey:
	case NSF35FunctionKey:
	case NSPauseFunctionKey:
	case NSSysReqFunctionKey:
	case NSBreakFunctionKey:
	case NSResetFunctionKey:
	case NSStopFunctionKey:
	case NSMenuFunctionKey:
	case NSUserFunctionKey:
	case NSSystemFunctionKey:
	case NSPrintFunctionKey:
	case NSClearLineFunctionKey:
	case NSClearDisplayFunctionKey:
	case NSInsertLineFunctionKey:
	case NSDeleteLineFunctionKey:
	case NSInsertCharFunctionKey:
	case NSDeleteCharFunctionKey:
	case NSPrevFunctionKey:
	case NSNextFunctionKey:
	case NSSelectFunctionKey:
	case NSExecuteFunctionKey:
	case NSUndoFunctionKey:
	case NSRedoFunctionKey:
	case NSFindFunctionKey:
	case NSHelpFunctionKey:
	case NSModeSwitchFunctionKey: return 0;
	default: return code;
	}
}

enum {
	Kalt = 0xF100,
	Kcmd = 0xF200,
	Kbs  = 0x08,
	Kleft = 0xF011,
	Kright = 0xF012,
};

@interface DrawView : NSView<NSTextInputClient,NSWindowDelegate>
@property (nonatomic, retain) DrawLayer *dlayer;
@property (nonatomic, retain) NSWindow *win;
@property (nonatomic, retain) NSCursor *currentCursor;
@end

@implementation DrawView
{
	NSMutableString *_tmpText;
	NSRange _markedRange;
	NSRange _selectedRange;
	NSRect _lastInputRect;
	int _imgW;
	int _imgH;
}

- (id)init
{
	self = [super init];
	[self setAllowedTouchTypes:NSTouchTypeMaskDirect|NSTouchTypeMaskIndirect];
	_tmpText = [[NSMutableString alloc] initWithCapacity:2];
	_markedRange = NSMakeRange(NSNotFound, 0);
	_selectedRange = NSMakeRange(0, 0);
	return self;
}

- (CALayer*)makeBackingLayer { return [DrawLayer layer]; }
- (BOOL)wantsUpdateLayer { return YES; }
- (BOOL)isOpaque { return YES; }
- (BOOL)isFlipped { return YES; }
- (BOOL)acceptsFirstResponder { return YES; }

- (void)initImgW:(int*)w h:(int*)h dpi:(int*)dpi {
	@autoreleasepool {
		CGFloat scale;
		NSSize size;
		MTLTextureDescriptor *textureDesc;

		size = [self convertSizeToBacking:[self bounds].size];
		_imgW = (int)size.width;
		_imgH = (int)size.height;
		*w = _imgW;
		*h = _imgH;

		textureDesc = [MTLTextureDescriptor
			texture2DDescriptorWithPixelFormat:MTLPixelFormatBGRA8Unorm
			width:size.width
			height:size.height
			mipmapped:NO];
		textureDesc.allowGPUOptimizedContents = YES;
		textureDesc.usage = MTLTextureUsageShaderRead;
		textureDesc.cpuCacheMode = MTLCPUCacheModeWriteCombined;
		self.dlayer.texture = [self.dlayer.device newTextureWithDescriptor:textureDesc];

		scale = [self.win backingScaleFactor];
		[self.dlayer setDrawableSize:size];
		[self.dlayer setContentsScale:scale];

		*dpi = (int)(scale * 110);
	}
}

- (void)topwin {
	[self.win makeKeyAndOrderFront:nil];
	[NSApp activateIgnoringOtherApps:YES];
}

- (void)setlabel:(const char*)label {
	if(label == NULL)
		return;
	@autoreleasepool{
		NSString *s = [[NSString alloc] initWithUTF8String:label];
		[self.win setTitle:s];
		[[NSApp dockTile] setBadgeLabel:s];
	}
}

- (void)setcursor:(void*)clr16 set:(void*)set16 ox:(int)ox16 oy:(int)oy16
           clr32:(void*)clr32 set32:(void*)set32 ox2:(int)ox32 oy2:(int)oy32
{
	NSBitmapImageRep *r, *r2;
	NSImage *img;
	NSPoint hotspot;
	unsigned char *plane[5], *plane2[5];
	unsigned char *c16 = clr16, *s16 = set16;
	unsigned char *c32 = clr32, *s32 = set32;

	r = [[NSBitmapImageRep alloc]
		initWithBitmapDataPlanes:nil
		pixelsWide:16
		pixelsHigh:16
		bitsPerSample:1
		samplesPerPixel:2
		hasAlpha:YES
		isPlanar:YES
		colorSpaceName:NSDeviceWhiteColorSpace
		bytesPerRow:2
		bitsPerPixel:0];
	[r getBitmapDataPlanes:plane];
	for(int b=0; b<32; b++){
		plane[0][b] = ~s16[b] & c16[b];
		plane[1][b] = s16[b] | c16[b];
	}

	r2 = [[NSBitmapImageRep alloc]
		initWithBitmapDataPlanes:nil
		pixelsWide:32
		pixelsHigh:32
		bitsPerSample:1
		samplesPerPixel:2
		hasAlpha:YES
		isPlanar:YES
		colorSpaceName:NSDeviceWhiteColorSpace
		bytesPerRow:4
		bitsPerPixel:0];
	[r2 getBitmapDataPlanes:plane2];
	for(int b=0; b<128; b++){
		plane2[0][b] = ~s32[b] & c32[b];
		plane2[1][b] = s32[b] | c32[b];
	}

	img = [[NSImage alloc] initWithSize:NSMakeSize(16, 16)];
	[img addRepresentation:r2];
	[img addRepresentation:r];

	hotspot = NSMakePoint(-ox16, -oy16);
	self.currentCursor = [[NSCursor alloc] initWithImage:img hotSpot:hotspot];
	[self.win invalidateCursorRectsForView:self];
}

- (void)setmouse:(int)mx y:(int)my {
	@autoreleasepool{
		NSPoint q;
		q = [self.win convertPointFromBacking:NSMakePoint(mx, my)];
		q = [self convertPoint:q toView:nil];
		q = [self.win convertPointToScreen:q];
		q.y = NSScreen.screens[0].frame.size.height - q.y;
		CGWarpMouseCursorPosition(NSPointToCGPoint(q));
		CGAssociateMouseAndMouseCursorPosition(true);
	}
}

- (void)doFlush:(int)x0 y0:(int)y0 x1:(int)x1 y1:(int)y1
        pixels:(void*)pixels stride:(int)stride imgw:(int)imgw imgh:(int)imgh
{
	@autoreleasepool{
		int rx0=x0, ry0=y0, rx1=x1, ry1=y1;
		int tw = (int)self.dlayer.texture.width;
		int th = (int)self.dlayer.texture.height;
		LOG(@"doFlush: in=(%d,%d)-(%d,%d) tex=%dx%d img=%dx%d stride=%d",
			x0, y0, x1, y1, tw, th, imgw, imgh, stride);
		if(rx0 < 0) rx0 = 0;
		if(ry0 < 0) ry0 = 0;
		if(rx1 > tw) rx1 = tw;
		if(ry1 > th) ry1 = th;
		if(rx1 > imgw) rx1 = imgw;
		if(ry1 > imgh) ry1 = imgh;
		if(rx0 >= rx1 || ry0 >= ry1)
			return;

		unsigned char *base = (unsigned char*)pixels + ry0*stride + rx0*4;
		[self.dlayer.texture
			replaceRegion:MTLRegionMake2D(rx0, ry0, rx1-rx0, ry1-ry0)
			mipmapLevel:0
			withBytes:base
			bytesPerRow:stride];

		NSRect nr = NSMakeRect(rx0, ry0, rx1-rx0, ry1-ry0);
		nr = [self.win convertRectFromBacking:nr];
		[self.dlayer setNeedsDisplayInRect:nr];
	}
}

- (void)windowDidResize:(NSNotification *)notification {
	if(![self inLiveResize] && _imgW > 0) {
		goMouseResized();
	}
}
- (void)viewDidEndLiveResize
{
	[super viewDidEndLiveResize];
	if(_imgW > 0)
		goMouseResized();
}

- (void)viewDidChangeBackingProperties
{
	[super viewDidChangeBackingProperties];
	if(_imgW > 0)
		goMouseResized();
}

- (void)windowDidBecomeKey:(id)arg {
	[self sendmouse:0];
}

- (void)windowDidResignKey:(id)arg {
	goAbortCompose();
}

- (void)mouseMoved:(NSEvent*)e{ [self getmouse:e];}
- (void)mouseDown:(NSEvent*)e{ [self getmouse:e];}
- (void)mouseDragged:(NSEvent*)e{ [self getmouse:e];}
- (void)mouseUp:(NSEvent*)e{ [self getmouse:e];}
- (void)otherMouseDown:(NSEvent*)e{ [self getmouse:e];}
- (void)otherMouseDragged:(NSEvent*)e{ [self getmouse:e];}
- (void)otherMouseUp:(NSEvent*)e{ [self getmouse:e];}
- (void)rightMouseDown:(NSEvent*)e{ [self getmouse:e];}
- (void)rightMouseDragged:(NSEvent*)e{ [self getmouse:e];}
- (void)rightMouseUp:(NSEvent*)e{ [self getmouse:e];}

- (void)scrollWheel:(NSEvent*)e
{
	CGFloat s = [e scrollingDeltaY];
	if(s > 0.0f)
		[self sendmouse:8];
	else if (s < 0.0f)
		[self sendmouse:16];
}

- (void)keyDown:(NSEvent*)e
{
	[self interpretKeyEvents:[NSArray arrayWithObject:e]];
	[self resetLastInputRect];
}

- (void)flagsChanged:(NSEvent*)e
{
	static NSEventModifierFlags omod;
	NSEventModifierFlags m;
	NSUInteger b;

	m = [e modifierFlags];
	b = [NSEvent pressedMouseButtons];
	b = (b&~6) | (b&4)>>1 | (b&2)<<1;
	if(b){
		int x = 0;
		if(m & ~omod & NSEventModifierFlagControl)
			x = 1;
		if(m & ~omod & NSEventModifierFlagOption)
			x = 2;
		if(m & ~omod & NSEventModifierFlagCommand)
			x = 4;
		b |= x;
		if(m & NSEventModifierFlagShift)
			b <<= 5;
		[self sendmouse:b];
	}else if(m & ~omod & NSEventModifierFlagOption)
		goKeystroke(Kalt);

	omod = m;
}

- (void)magnifyWithEvent:(NSEvent*)e
{
	if(fabs([e magnification]) > 0.02)
		[[self window] toggleFullScreen:nil];
}

- (void)getmouse:(NSEvent *)e
{
	NSUInteger b;
	NSEventModifierFlags m;

	b = [NSEvent pressedMouseButtons];
	b = b&~6 | (b&4)>>1 | (b&2)<<1;

	m = [e modifierFlags];
	if(b == 1){
		if(m & NSEventModifierFlagOption){
			goAbortCompose();
			b = 2;
		}else
		if(m & NSEventModifierFlagCommand)
			b = 4;
	}
	if(m & NSEventModifierFlagShift)
		b <<= 5;
	[self sendmouse:b];
}

- (void)sendmouse:(NSUInteger)b
{
	NSPoint p;
	p = [self.window convertPointToBacking:
		[self.window mouseLocationOutsideOfEventStream]];
	p.y = _imgH - p.y;
	goMouseTrack((int)p.x, (int)p.y, (int)b, msec());
}

- (void)resetCursorRects {
	[super resetCursorRects];
	if(self.currentCursor)
		[self addCursorRect:self.bounds cursor:self.currentCursor];
}

// NSTextInputClient protocol
- (BOOL)hasMarkedText { return _markedRange.location != NSNotFound; }
- (NSRange)markedRange { return _markedRange; }
- (NSRange)selectedRange { return _selectedRange; }

- (void)setMarkedText:(id)string
	selectedRange:(NSRange)sRange
	replacementRange:(NSRange)rRange
{
	NSString *str;
	[self clearInput];

	if([string isKindOfClass:[NSAttributedString class]])
		str = [string string];
	else
		str = string;

	if(rRange.location == NSNotFound){
		if(_markedRange.location != NSNotFound)
			rRange = _markedRange;
		else
			rRange = _selectedRange;
	}

	if(str.length == 0){
		[_tmpText deleteCharactersInRange:rRange];
		[self unmarkText];
	}else{
		_markedRange = NSMakeRange(rRange.location, str.length);
		[_tmpText replaceCharactersInRange:rRange withString:str];
	}
	_selectedRange.location = rRange.location + sRange.location;
	_selectedRange.length = sRange.length;

	if(_tmpText.length){
		for(NSUInteger i = 0; i <= _tmpText.length; ++i){
			if(i == _markedRange.location)
				goKeystroke('[');
			if(_selectedRange.length){
				if(i == _selectedRange.location)
					goKeystroke('{');
				if(i == NSMaxRange(_selectedRange))
					goKeystroke('}');
			}
			if(i == NSMaxRange(_markedRange))
				goKeystroke(']');
			if(i < _tmpText.length)
				goKeystroke([_tmpText characterAtIndex:i]);
		}
		int l = 1 + (int)_tmpText.length - (int)NSMaxRange(_selectedRange)
			+ (_selectedRange.length > 0);
		for(int i = 0; i < l; ++i)
			goKeystroke(Kleft);
	}
}

- (void)unmarkText {
	NSUInteger len = [_tmpText length];
	[_tmpText deleteCharactersInRange:NSMakeRange(0, len)];
	_markedRange = NSMakeRange(NSNotFound, 0);
	_selectedRange = NSMakeRange(0, 0);
}

- (NSArray<NSAttributedStringKey>*)validAttributesForMarkedText { return @[]; }

- (NSAttributedString*)attributedSubstringForProposedRange:(NSRange)r
	actualRange:(NSRangePointer)actualRange
{
	NSRange sr = NSMakeRange(0, [_tmpText length]);
	sr = NSIntersectionRange(sr, r);
	if(actualRange)
		*actualRange = sr;
	if(sr.length)
		return [[NSAttributedString alloc]
			initWithString:[_tmpText substringWithRange:sr]];
	return nil;
}

- (void)insertText:(id)s replacementRange:(NSRange)r {
	[self clearInput];
	NSUInteger len = [s length];
	for(NSUInteger i = 0; i < len; ++i)
		goKeystroke([s characterAtIndex:i]);
	[_tmpText deleteCharactersInRange:NSMakeRange(0, _tmpText.length)];
	_markedRange = NSMakeRange(NSNotFound, 0);
	_selectedRange = NSMakeRange(0, 0);
}

- (NSUInteger)characterIndexForPoint:(NSPoint)point { return 0; }

- (NSRect)firstRectForCharacterRange:(NSRange)r actualRange:(NSRangePointer)actualRange {
	if(actualRange)
		*actualRange = r;
	return [[self window] convertRectToScreen:_lastInputRect];
}

- (void)doCommandBySelector:(SEL)s {
	NSEvent *e = [NSApp currentEvent];
	int c = [[e characters] characterAtIndex:0];
	int k = keycvt(c);
	NSEventModifierFlags m = [e modifierFlags];

	if(m & NSEventModifierFlagCommand){
		if((m & NSEventModifierFlagShift) && 'a' <= k && k <= 'z')
			k += 'A' - 'a';
		if(' '<=k && k<='~')
			k += Kcmd;
	}
	if(k>0)
		goKeystroke(k);
}

- (void)resetLastInputRect {
	_lastInputRect = NSZeroRect;
}

- (void)clearInput {
	if(_tmpText.length){
		int l = 1 + (int)_tmpText.length - (int)NSMaxRange(_selectedRange)
			+ (_selectedRange.length > 0);
		for(int i = 0; i < l; ++i)
			goKeystroke(Kright);
		l = (int)_tmpText.length+2+2*(_selectedRange.length > 0);
		for(int i = 0; i < l; ++i)
			goKeystroke(Kbs);
	}
}

- (NSApplicationPresentationOptions)window:(id)arg
		willUseFullScreenPresentationOptions:(NSApplicationPresentationOptions)proposedOptions {
	NSApplicationPresentationOptions o = proposedOptions;
	o &= ~(NSApplicationPresentationAutoHideDock | NSApplicationPresentationAutoHideMenuBar);
	o |= NSApplicationPresentationHideDock | NSApplicationPresentationHideMenuBar;
	return o;
}
@end

/* ---- C entry points called from Go via CGo ---- */

static DrawView *theView = nil;

void
cocoa_run_app(void)
{
	@autoreleasepool{
		[NSApplication sharedApplication];
		[NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
		myApp = [AppDelegate new];
		[NSApp setDelegate:myApp];
		[NSApp run];
	}
}

void*
cocoa_attach(const char *label, const char *winsize, int *w, int *h, int *dpi)
{
	__block DrawView *view;
	run_on_main_sync(^(void){
		@autoreleasepool{
			NSRect sr = [[NSScreen mainScreen] frame];
			NSRect r = [[NSScreen mainScreen] visibleFrame];
			NSWindowStyleMask Winstyle = NSWindowStyleMaskTitled
				| NSWindowStyleMaskClosable
				| NSWindowStyleMaskMiniaturizable
				| NSWindowStyleMaskResizable;

			if(label == NULL || *label == '\0')
				Winstyle &= ~NSWindowStyleMaskTitled;

			/* Default to 2/3 of screen. */
			r.size.width = sr.size.width*2/3;
			r.size.height = sr.size.height*2/3;
			r.origin.x = 0;
			r.origin.y = sr.size.height - r.size.height;
			r = [NSWindow contentRectForFrameRect:r styleMask:Winstyle];

			NSWindow *win = [[NSWindow alloc]
				initWithContentRect:r
				styleMask:Winstyle
				backing:NSBackingStoreBuffered defer:NO];
			[win setTitle:@"devdraw"];
			[win center];
			[win setCollectionBehavior:NSWindowCollectionBehaviorFullScreenPrimary];
			[win setContentMinSize:NSMakeSize(64,64)];
			[win setOpaque:YES];
			[win setRestorable:NO];
			[win setAcceptsMouseMovedEvents:YES];

			view = [DrawView new];
			theView = view;
			view.win = win;
			view.currentCursor = nil;
			[win setContentView:view];
			[win setDelegate:view];
			[view setWantsLayer:YES];
			[view setLayerContentsRedrawPolicy:NSViewLayerContentsRedrawOnSetNeedsDisplay];

			id<MTLDevice> device = nil;
			NSArray *allDevices = MTLCopyAllDevices();
			for(id mtlDevice in allDevices) {
				if ([mtlDevice isLowPower] && ![mtlDevice isRemovable]) {
					device = mtlDevice;
					break;
				}
			}
			if(!device)
				device = MTLCreateSystemDefaultDevice();

			DrawLayer *layer = (DrawLayer*)[view layer];
			view.dlayer = layer;
			layer.device = device;
			layer.cmd = [device newCommandQueue];
			layer.pixelFormat = MTLPixelFormatBGRA8Unorm;
			layer.framebufferOnly = YES;
			layer.opaque = YES;

			/* Transparent stub sublayer for fullscreen workaround. */
			CALayer *stub = [CALayer layer];
			stub.frame = CGRectMake(0, 0, 1, 1);
			[stub setNeedsDisplay];
			[layer addSublayer:stub];

			[NSEvent setMouseCoalescingEnabled:NO];

			[view initImgW:w h:h dpi:dpi];
			[view topwin];
			if(label)
				[view setlabel:label];
		}
	});
	return (void*)view;
}

void
cocoa_flush(void *v, int x0, int y0, int x1, int y1,
    void *pixels, int stride, int imgw, int imgh)
{
	DrawView *view = (DrawView*)v;
	CFRunLoopPerformBlock(CFRunLoopGetMain(), kCFRunLoopCommonModes, ^(void){
		[view doFlush:x0 y0:y0 x1:x1 y1:y1
			pixels:pixels stride:stride imgw:imgw imgh:imgh];
	});
	CFRunLoopWakeUp(CFRunLoopGetMain());
}

void
cocoa_set_cursor(void *v, void *clr16, void *set16,
    int ox16, int oy16, void *clr32, void *set32, int ox32, int oy32)
{
	DrawView *view = (DrawView*)v;
	if(clr16 == NULL){
		run_on_main_sync(^(void){
			view.currentCursor = [NSCursor arrowCursor];
			[view.win invalidateCursorRectsForView:view];
		});
		return;
	}
	run_on_main_sync(^(void){
		[view setcursor:clr16 set:set16 ox:ox16 oy:oy16
			clr32:clr32 set32:set32 ox2:ox32 oy2:oy32];
	});
}

void
cocoa_set_label(void *v, const char *label)
{
	DrawView *view = (DrawView*)v;
	run_on_main_sync(^(void){
		[view setlabel:label];
	});
}

void
cocoa_set_mouse(void *v, int x, int y)
{
	DrawView *view = (DrawView*)v;
	CFRunLoopPerformBlock(CFRunLoopGetMain(), kCFRunLoopCommonModes, ^(void){
		[view setmouse:x y:y];
	});
	CFRunLoopWakeUp(CFRunLoopGetMain());
}

void
cocoa_top_win(void *v)
{
	DrawView *view = (DrawView*)v;
	run_on_main_sync(^(void){
		[view topwin];
	});
}

void
cocoa_resize_window(void *v, int x0, int y0, int x1, int y1)
{
	DrawView *view = (DrawView*)v;
	int dx = x1-x0, dy = y1-y0;
	CFRunLoopPerformBlock(CFRunLoopGetMain(), kCFRunLoopCommonModes, ^(void){
		NSSize s = [view convertSizeFromBacking:NSMakeSize(dx, dy)];
		[view.win setContentSize:s];
	});
	CFRunLoopWakeUp(CFRunLoopGetMain());
}

void
cocoa_resize_img(void *v, int *w, int *h, int *dpi)
{
	DrawView *view = (DrawView*)v;
	run_on_main_sync(^(void){
		[view initImgW:w h:h dpi:dpi];
	});
}

char*
cocoa_get_snarf(void)
{
	char __block *ret = NULL;
	run_on_main_sync(^(void){
		@autoreleasepool{
			NSPasteboard *pb = [NSPasteboard generalPasteboard];
			NSString *s = [pb stringForType:NSPasteboardTypeString];
			if(s)
				ret = strdup((char*)[s UTF8String]);
		}
	});
	return ret;
}

void
cocoa_put_snarf(const char *s)
{
	if(s == NULL || strlen(s) >= 64*1024)
		return;
	run_on_main_sync(^(void){
		@autoreleasepool{
			NSArray *t = [NSArray arrayWithObject:NSPasteboardTypeString];
			NSPasteboard *pb = [NSPasteboard generalPasteboard];
			NSString *str = [[NSString alloc] initWithUTF8String:s];
			[pb declareTypes:t owner:nil];
			[pb setString:str forType:NSPasteboardTypeString];
		}
	});
}

void
cocoa_shutdown(void)
{
	[NSApp terminate:myApp];
}
