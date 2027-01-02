// The Mac window of Let's Play Radio. It starts the launcher, which is the Go
// program beside it, and shows the launcher's page in macOS's own web view.
// So the Dock shows this app's icon, and no browser is needed.
//
// A web view leaves some things to its app: printing, saving files, copying,
// the location, and links that lead elsewhere. They are at the end.

#import <Cocoa/Cocoa.h>
#import <CoreLocation/CoreLocation.h>
#import <WebKit/WebKit.h>

static NSString *const bridge = @""
"(() => { const app = webkit.messageHandlers.app;"
"window.print = () => { app.postMessage({ do: 'print' }); };"
"Object.defineProperty(navigator, 'clipboard', { value: { writeText: text => app.postMessage({ do: 'copy', text: String(text) }) } });"
"Object.defineProperty(navigator, 'geolocation', { value: { getCurrentPosition: (ok, no) => {"
"app.postMessage({ do: 'locate' }).then(c => ok({ coords: c }), e => no && no(e)); } } });"
"})();";

@interface App : NSObject <NSApplicationDelegate, NSWindowDelegate, WKNavigationDelegate, WKUIDelegate, WKDownloadDelegate, WKScriptMessageHandlerWithReply, CLLocationManagerDelegate>
@property NSWindow *window;
@property WKWebView *web;
@property NSMutableArray<NSWindow *> *others; // such as a log to print
@property NSString *address;                  // the file in which the launcher leaves its address
@property NSURL *home;
@property NSMapTable<WKDownload *, NSURL *> *saving;
@property id awake;
@property CLLocationManager *locator;
@property (copy) void (^located)(id, NSString *);
@end

@implementation App

- (void)applicationDidFinishLaunching:(NSNotification *)n {
	self.others = [NSMutableArray array];
	self.saving = [NSMapTable strongToStrongObjectsMapTable];
	[self makeMenu];
	WKWebViewConfiguration *c = [WKWebViewConfiguration new];
	c.mediaTypesRequiringUserActionForPlayback = WKAudiovisualMediaTypeNone; // the ID reminder's beep
	[c.userContentController addUserScript:[[WKUserScript alloc] initWithSource:bridge injectionTime:WKUserScriptInjectionTimeAtDocumentStart forMainFrameOnly:YES]];
	[c.userContentController addScriptMessageHandlerWithReply:self contentWorld:WKContentWorld.pageWorld name:@"app"];
	self.window = [self windowWith:c size:NSMakeSize(1240, 820)];
	self.web = (WKWebView *)self.window.contentView;
	self.window.title = @"Let's Play Radio";
	self.window.minSize = NSMakeSize(420, 400);
	[self.window center];
	[self.window setFrameAutosaveName:@"main"];
	[self.window makeKeyAndOrderFront:nil];
	[NSApp activateIgnoringOtherApps:YES];
	[self startLauncher];

	// Keep the ID reminder on time when the window is minimized or covered.
	self.awake = [NSProcessInfo.processInfo beginActivityWithOptions:NSActivityUserInitiatedAllowingIdleSystemSleep reason:@"ID timer"];
	NSTimer *t = [NSTimer timerWithTimeInterval:1 repeats:YES block:^(NSTimer *timer) {
		if (!(self.window.occlusionState & NSWindowOcclusionStateVisible)) [self.web evaluateJavaScript:@"window.tick && tick(); 0" completionHandler:nil];
	}];
	[NSRunLoop.mainRunLoop addTimer:t forMode:NSRunLoopCommonModes];
}

// startLauncher runs the Go program. It leaves its address in a file, and it
// ends when this app does.
- (void)startLauncher {
	self.address = [NSTemporaryDirectory() stringByAppendingPathComponent:[@"letsplayradio-" stringByAppendingString:NSUUID.UUID.UUIDString]];
	NSTask *t = [NSTask new];
	t.executableURL = [NSBundle.mainBundle.executableURL.URLByDeletingLastPathComponent URLByAppendingPathComponent:@"launcher"];
	NSMutableDictionary *env = [NSProcessInfo.processInfo.environment mutableCopy];
	env[@"HFL_WINDOW"] = [NSString stringWithFormat:@"%d %@", getpid(), self.address];
	t.environment = env;
	NSError *e;
	if (![t launchAndReturnError:&e]) {
		[self fail:e.localizedDescription];
		return;
	}
	[self waitForAddress:0];
}

- (void)waitForAddress:(int)tries {
	NSString *s = [NSString stringWithContentsOfFile:self.address encoding:NSUTF8StringEncoding error:nil];
	if ([s hasPrefix:@"http://127.0.0.1:"] && [s hasSuffix:@"\n"]) {
		[NSFileManager.defaultManager removeItemAtPath:self.address error:nil];
		self.home = [NSURL URLWithString:[s stringByTrimmingCharactersInSet:NSCharacterSet.whitespaceAndNewlineCharacterSet]];
		[self.web loadRequest:[NSURLRequest requestWithURL:self.home]];
		return;
	}
	if (tries > 300) { // 30 seconds
		[self fail:@"It did not start in time. Open it again. If that does not help, restart the Mac."];
		return;
	}
	dispatch_after(dispatch_time(DISPATCH_TIME_NOW, NSEC_PER_SEC / 10), dispatch_get_main_queue(), ^{ [self waitForAddress:tries + 1]; });
}

- (void)fail:(NSString *)why {
	NSAlert *a = [NSAlert new];
	a.messageText = @"Let's Play Radio cannot start";
	a.informativeText = why ?: @"";
	[a runModal];
	[NSApp terminate:nil];
}

- (NSWindow *)windowWith:(WKWebViewConfiguration *)c size:(NSSize)size {
	NSRect r = { NSZeroPoint, size };
	WKWebView *v = [[WKWebView alloc] initWithFrame:r configuration:c];
	v.navigationDelegate = self;
	v.UIDelegate = self;
	[v addObserver:self forKeyPath:@"title" options:0 context:nil];
	NSWindow *w = [[NSWindow alloc] initWithContentRect:r styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable | NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable backing:NSBackingStoreBuffered defer:NO];
	w.releasedWhenClosed = NO;
	w.tabbingMode = NSWindowTabbingModeDisallowed;
	w.contentView = v;
	w.delegate = self;
	return w;
}

- (void)windowWillClose:(NSNotification *)n {
	if (n.object == self.window) [NSApp terminate:nil];
	else {
		NSWindow *w = n.object;
		[w.contentView removeObserver:self forKeyPath:@"title"];
		[self.others removeObject:w];
	}
}

- (BOOL)applicationShouldHandleReopen:(NSApplication *)a hasVisibleWindows:(BOOL)any {
	[self.window makeKeyAndOrderFront:nil];
	return NO;
}

- (BOOL)applicationSupportsSecureRestorableState:(NSApplication *)a { return YES; }

- (void)makeMenu {
	NSMenu *bar = [NSMenu new];
	NSMenu *(^add)(NSString *) = ^(NSString *title) {
		NSMenuItem *i = [bar addItemWithTitle:title action:nil keyEquivalent:@""];
		return i.submenu = [[NSMenu alloc] initWithTitle:title];
	};
	NSMenu *m = add(@"Let's Play Radio");
	[m addItemWithTitle:@"About Let's Play Radio" action:@selector(orderFrontStandardAboutPanel:) keyEquivalent:@""];
	[m addItem:NSMenuItem.separatorItem];
	[m addItemWithTitle:@"Hide Let's Play Radio" action:@selector(hide:) keyEquivalent:@"h"];
	[m addItemWithTitle:@"Quit Let's Play Radio" action:@selector(terminate:) keyEquivalent:@"q"];
	m = add(@"File");
	[m addItemWithTitle:@"Print…" action:@selector(printPage:) keyEquivalent:@"p"];
	[m addItemWithTitle:@"Close Window" action:@selector(performClose:) keyEquivalent:@"w"];
	m = add(@"Edit");
	[m addItemWithTitle:@"Undo" action:@selector(undo:) keyEquivalent:@"z"];
	[m addItemWithTitle:@"Redo" action:@selector(redo:) keyEquivalent:@"Z"];
	[m addItem:NSMenuItem.separatorItem];
	[m addItemWithTitle:@"Cut" action:@selector(cut:) keyEquivalent:@"x"];
	[m addItemWithTitle:@"Copy" action:@selector(copy:) keyEquivalent:@"c"];
	[m addItemWithTitle:@"Paste" action:@selector(paste:) keyEquivalent:@"v"];
	[m addItemWithTitle:@"Select All" action:@selector(selectAll:) keyEquivalent:@"a"];
	m = add(@"View");
	[m addItemWithTitle:@"Reload" action:@selector(reload:) keyEquivalent:@"r"];
	[m addItemWithTitle:@"Actual Size" action:@selector(zoomReset:) keyEquivalent:@"0"];
	[m addItemWithTitle:@"Zoom In" action:@selector(zoomMore:) keyEquivalent:@"+"];
	[m addItemWithTitle:@"Zoom Out" action:@selector(zoomLess:) keyEquivalent:@"-"];
	m = add(@"Window");
	[m addItemWithTitle:@"Minimize" action:@selector(performMiniaturize:) keyEquivalent:@"m"];
	[m addItemWithTitle:@"Zoom" action:@selector(performZoom:) keyEquivalent:@""];
	NSApp.mainMenu = bar;
	NSApp.windowsMenu = m;
}

- (void)zoomReset:(id)s { self.web.pageZoom = 1; }
- (void)zoomMore:(id)s { self.web.pageZoom = MIN(self.web.pageZoom * 1.1, 3); }
- (void)zoomLess:(id)s { self.web.pageZoom = MAX(self.web.pageZoom / 1.1, .5); }

// Pages. Only the launcher's own ones are shown here. The rest go to the
// usual browser.

- (BOOL)isOwn:(NSURL *)u {
	if ([u.scheme isEqual:@"about"] || [u.scheme isEqual:@"blob"]) return YES;
	return self.home && [u.scheme isEqual:self.home.scheme] && [u.host isEqual:self.home.host] && [u.port isEqual:self.home.port];
}

- (void)webView:(WKWebView *)v decidePolicyForNavigationAction:(WKNavigationAction *)a decisionHandler:(void (^)(WKNavigationActionPolicy))then {
	NSURL *u = a.request.URL;
	if ([self isOwn:u]) {
		then(a.shouldPerformDownload ? WKNavigationActionPolicyDownload : WKNavigationActionPolicyAllow);
		return;
	}
	then(WKNavigationActionPolicyCancel);
	if (a.navigationType == WKNavigationTypeLinkActivated && [@[ @"http", @"https", @"mailto" ] containsObject:u.scheme ?: @""]) [NSWorkspace.sharedWorkspace openURL:u];
}

- (void)webView:(WKWebView *)v decidePolicyForNavigationResponse:(WKNavigationResponse *)r decisionHandler:(void (^)(WKNavigationResponsePolicy))then {
	NSString *how = [r.response isKindOfClass:NSHTTPURLResponse.class] ? [(NSHTTPURLResponse *)r.response valueForHTTPHeaderField:@"Content-Disposition"] : nil;
	then([how hasPrefix:@"attachment"] || !r.canShowMIMEType ? WKNavigationResponsePolicyDownload : WKNavigationResponsePolicyAllow);
}

- (WKWebView *)webView:(WKWebView *)v createWebViewWithConfiguration:(WKWebViewConfiguration *)c forNavigationAction:(WKNavigationAction *)a windowFeatures:(WKWindowFeatures *)f {
	if (![self isOwn:a.request.URL]) {
		if ([@[ @"http", @"https", @"mailto" ] containsObject:a.request.URL.scheme ?: @""]) [NSWorkspace.sharedWorkspace openURL:a.request.URL];
		return nil;
	}
	NSWindow *w = [self windowWith:c size:NSMakeSize(900, 760)];
	w.title = @"Let's Play Radio";
	[w center];
	[w makeKeyAndOrderFront:nil];
	[self.others addObject:w];
	return (WKWebView *)w.contentView;
}

- (void)observeValueForKeyPath:(NSString *)k ofObject:(WKWebView *)v change:(NSDictionary *)c context:(void *)x {
	if (v.title.length) v.window.title = v.title;
}

- (void)webViewWebContentProcessDidTerminate:(WKWebView *)v { [v reload]; }

- (void)webView:(WKWebView *)v runJavaScriptAlertPanelWithMessage:(NSString *)m initiatedByFrame:(WKFrameInfo *)f completionHandler:(void (^)(void))then {
	NSAlert *a = [NSAlert new];
	a.messageText = m;
	[a beginSheetModalForWindow:v.window completionHandler:^(NSModalResponse r) { then(); }];
}

- (void)webView:(WKWebView *)v runJavaScriptConfirmPanelWithMessage:(NSString *)m initiatedByFrame:(WKFrameInfo *)f completionHandler:(void (^)(BOOL))then {
	NSAlert *a = [NSAlert new];
	a.messageText = m;
	[a addButtonWithTitle:@"OK"];
	[a addButtonWithTitle:@"Cancel"];
	[a beginSheetModalForWindow:v.window completionHandler:^(NSModalResponse r) { then(r == NSAlertFirstButtonReturn); }];
}

// Saving a file asks where, and then shows it in Finder.

- (void)webView:(WKWebView *)v navigationAction:(WKNavigationAction *)a didBecomeDownload:(WKDownload *)d { d.delegate = self; }
- (void)webView:(WKWebView *)v navigationResponse:(WKNavigationResponse *)r didBecomeDownload:(WKDownload *)d { d.delegate = self; }

- (void)download:(WKDownload *)d decideDestinationUsingResponse:(NSURLResponse *)r suggestedFilename:(NSString *)name completionHandler:(void (^)(NSURL *))then {
	NSSavePanel *p = [NSSavePanel savePanel];
	p.nameFieldStringValue = name;
	p.directoryURL = [NSFileManager.defaultManager URLsForDirectory:NSDownloadsDirectory inDomains:NSUserDomainMask].firstObject;
	[p beginSheetModalForWindow:self.window completionHandler:^(NSModalResponse ok) {
		if (ok != NSModalResponseOK) {
			then(nil);
			return;
		}
		// The panel asked about replacing, and a download does not write over a file.
		if ([NSFileManager.defaultManager fileExistsAtPath:p.URL.path]) [NSFileManager.defaultManager trashItemAtURL:p.URL resultingItemURL:nil error:nil];
		[self.saving setObject:p.URL forKey:d];
		then(p.URL);
	}];
}

- (void)downloadDidFinish:(WKDownload *)d {
	NSURL *u = [self.saving objectForKey:d];
	[self.saving removeObjectForKey:d];
	if (u) [NSWorkspace.sharedWorkspace activateFileViewerSelectingURLs:@[ u ]];
}

- (void)download:(WKDownload *)d didFailWithError:(NSError *)e resumeData:(NSData *)more {
	if (![self.saving objectForKey:d]) return; // cancelled in the panel
	[self.saving removeObjectForKey:d];
	NSAlert *a = [NSAlert new];
	a.messageText = @"The file was not saved";
	a.informativeText = e.localizedDescription;
	[a beginSheetModalForWindow:self.window completionHandler:nil];
}

// What the page asks for through the script at the top.

- (void)userContentController:(WKUserContentController *)c didReceiveScriptMessage:(WKScriptMessage *)m replyHandler:(void (^)(id, NSString *))reply {
	NSDictionary *b = [m.body isKindOfClass:NSDictionary.class] ? m.body : @{};
	if (![self isOwn:m.frameInfo.request.URL]) {
		reply(nil, @"not allowed");
	} else if ([b[@"do"] isEqual:@"print"]) {
		reply(@YES, nil);
		[self print:m.webView];
	} else if ([b[@"do"] isEqual:@"copy"] && [b[@"text"] isKindOfClass:NSString.class]) {
		[NSPasteboard.generalPasteboard clearContents];
		[NSPasteboard.generalPasteboard setString:b[@"text"] forType:NSPasteboardTypeString];
		reply(@YES, nil);
	} else if ([b[@"do"] isEqual:@"locate"]) {
		[self locate:reply];
	} else {
		reply(nil, @"unknown");
	}
}

- (void)printPage:(id)s {
	NSView *v = NSApp.keyWindow.contentView;
	if ([v isKindOfClass:WKWebView.class]) [self print:(WKWebView *)v];
}

- (void)print:(WKWebView *)v {
	NSPrintInfo *i = [NSPrintInfo.sharedPrintInfo copy];
	i.horizontalPagination = NSPrintingPaginationModeFit;
	i.verticallyCentered = NO;
	i.topMargin = i.bottomMargin = i.leftMargin = i.rightMargin = 34; // 12 mm, as the pages ask for
	NSPrintOperation *o = [v printOperationWithPrintInfo:i];
	o.view.frame = v.bounds; // without a size it prints empty pages
	[o runOperationModalForWindow:v.window delegate:nil didRunSelector:nil contextInfo:nil];
}

- (void)locate:(void (^)(id, NSString *))reply {
	[self gotLocation:nil problem:@"asked again"];
	self.located = reply;
	if (!self.locator) {
		self.locator = [CLLocationManager new];
		self.locator.delegate = self; // this also reports the permission as it is now
	} else {
		[self locationManagerDidChangeAuthorization:self.locator];
	}
	dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 60 * NSEC_PER_SEC), dispatch_get_main_queue(), ^{
		if (self.located == reply) [self gotLocation:nil problem:@"no answer"];
	});
}

- (void)locationManagerDidChangeAuthorization:(CLLocationManager *)l {
	if (!self.located) return;
	switch (l.authorizationStatus) {
	case kCLAuthorizationStatusNotDetermined: [l requestWhenInUseAuthorization]; break;
	case kCLAuthorizationStatusAuthorizedAlways: [l requestLocation]; break;
	default: [self gotLocation:nil problem:@"not allowed"];
	}
}

- (void)locationManager:(CLLocationManager *)l didUpdateLocations:(NSArray<CLLocation *> *)all {
	CLLocationCoordinate2D c = all.lastObject.coordinate;
	[self gotLocation:@{ @"latitude" : @(c.latitude), @"longitude" : @(c.longitude) } problem:nil];
}

- (void)locationManager:(CLLocationManager *)l didFailWithError:(NSError *)e { [self gotLocation:nil problem:e.localizedDescription]; }

- (void)gotLocation:(NSDictionary *)c problem:(NSString *)p {
	void (^reply)(id, NSString *) = self.located;
	self.located = nil;
	if (reply) reply(c, p);
}

@end

int main(void) {
	@autoreleasepool {
		static App *app;
		app = [App new];
		NSApplication.sharedApplication.delegate = app;
		[NSApp run];
	}
	return 0;
}
