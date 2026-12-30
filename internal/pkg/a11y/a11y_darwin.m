//go:build darwin && !ios

#import <AppKit/AppKit.h>
#import <objc/runtime.h>

extern void a11yPressed(uint64_t ident);

// The kinds of a11y.go.
enum { kindLabel, kindButton, kindField, kindSecretField };

// SandiNode is one thing on screen. It draws nothing and its value is never given out.
@interface SandiNode : NSAccessibilityElement
@property uint64_t ident;
@property int kind;
@end

@implementation SandiNode
- (BOOL)accessibilityPerformPress {
	if (self.kind == kindLabel) return NO;
	a11yPressed(self.ident);
	return YES;
}
@end

static __weak NSView* view;
static NSMutableDictionary<NSNumber*, SandiNode*>* nodes;
static NSMutableDictionary<NSNumber*, SandiNode*>* next;
static NSMutableArray<SandiNode*>* order;
static __weak SandiNode* focused;
static __weak SandiNode* nextFocused;

static id focusedElement(id self, SEL _cmd) { return focused ?: self; }

void a11y_begin(uintptr_t window) {
	view = [(__bridge NSWindow*)(void*)window contentView];
	next = [NSMutableDictionary dictionary];
	order = [NSMutableArray array];
	nextFocused = nil;
}

void a11y_node(uint64_t ident, const char* name, int kind, int hasFocus, int x, int y, int w, int h) {
	SandiNode* n = nodes[@(ident)];
	if (!n) {
		NSString* label = [NSString stringWithUTF8String:name] ?: @"";
		n = [[SandiNode alloc] init];
		n.ident = ident;
		n.kind = kind;
		n.accessibilityLabel = label;
		n.accessibilityEnabled = YES;
		switch (kind) {
		case kindButton: n.accessibilityRole = NSAccessibilityButtonRole; break;
		case kindField: n.accessibilityRole = NSAccessibilityTextFieldRole; break;
		case kindSecretField:
			n.accessibilityRole = NSAccessibilityTextFieldRole;
			n.accessibilitySubrole = NSAccessibilitySecureTextFieldSubrole;
			break;
		default:
			n.accessibilityRole = NSAccessibilityStaticTextRole;
			n.accessibilityValue = label;
		}
		n.accessibilityParent = view;
	}
	// Pixels from the top left corner become points from the bottom left one.
	CGFloat scale = view.window.backingScaleFactor;
	n.accessibilityFrameInParentSpace = NSMakeRect(x / scale, view.bounds.size.height - (y + h) / scale, w / scale, h / scale);
	n.accessibilityFocused = hasFocus;
	if (hasFocus) nextFocused = n;
	next[@(ident)] = n;
	[order addObject:n];
}

void a11y_end(void) {
	// AppKit asks the view with the keyboard which element inside it has the focus.
	class_replaceMethod(view.class, @selector(accessibilityFocusedUIElement), (IMP)focusedElement, "@@:");
	BOOL moved = nextFocused && nextFocused != focused;
	nodes = next;
	focused = nextFocused;
	view.accessibilityElement = YES;
	view.accessibilityRole = NSAccessibilityGroupRole;
	view.accessibilityChildren = order;
	next = nil;
	order = nil;
	NSAccessibilityPostNotification(view, NSAccessibilityLayoutChangedNotification);
	if (moved) NSAccessibilityPostNotification(focused, NSAccessibilityFocusedUIElementChangedNotification);
}
