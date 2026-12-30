package io.github.herryg91.sandi;

import android.app.Activity;
import android.os.Bundle;
import android.view.View;
import android.view.ViewGroup;
import android.view.accessibility.AccessibilityNodeInfo;
import android.widget.FrameLayout;
import java.util.HashMap;
import java.util.Map;

// What TalkBack finds in the window, which draws itself: one empty view over each thing on screen. The
// views draw nothing and take no touches. Fyne has the same, but its views cannot be pressed.
public final class ScreenReader extends FrameLayout {
    // Kinds, as internal/pkg/a11y numbers them: 0 is a text and 2 a field that holds no secret.
    private static final int BUTTON = 1;
    private static final int SECRET_FIELD = 3;

    private static ScreenReader layer;

    private Map<Long, Item> items = new HashMap<Long, Item>();

    private ScreenReader(Activity activity) {
        super(activity);
        // The window draws under the status bar, where the activity's own content does not start.
        ((ViewGroup) activity.getWindow().getDecorView()).addView(this, new LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT));
    }

    // Runs in Go.
    private static native void pressed(long id);

    // Called from Go when something on screen changed: numbers holds id, kind, focus, x, y, width and height of each name.
    static void show(final Activity activity, final String[] names, final String numbers) {
        activity.runOnUiThread(new Runnable() {
            @Override public void run() {
                if (layer == null || layer.getContext() != activity) {
                    layer = new ScreenReader(activity);
                }
                layer.replace(names, numbers.isEmpty() ? new String[0] : numbers.split(" "));
            }
        });
    }

    // A thing that stays on screen keeps its view, so that TalkBack keeps its place.
    private void replace(String[] names, String[] numbers) {
        Map<Long, Item> old = items;
        items = new HashMap<Long, Item>();
        Item first = null;
        Item focused = null;
        for (int i = 0; i < names.length; i++) {
            long id = Long.parseLong(numbers[7 * i]);
            int[] n = new int[7];
            for (int k = 1; k < 7; k++) {
                n[k] = Integer.parseInt(numbers[7 * i + k]);
            }
            Item item = old.remove(id);
            if (item == null) {
                item = new Item(id, names[i], n[1]);
                addView(item);
            }
            LayoutParams place = new LayoutParams(n[5], n[6]);
            place.leftMargin = n[3];
            place.topMargin = n[4];
            item.setLayoutParams(place);
            items.put(id, item);
            first = first == null ? item : first;
            focused = n[2] == 1 ? item : focused;
        }
        boolean lost = false;
        for (Item gone : old.values()) {
            lost = lost || gone.isAccessibilityFocused();
            removeView(gone);
        }
        final Item next = focused != null ? focused : first;
        if (lost && next != null) {
            next.post(new Runnable() {
                @Override public void run() {
                    next.performAccessibilityAction(AccessibilityNodeInfo.ACTION_ACCESSIBILITY_FOCUS, null);
                }
            });
        }
    }

    private final class Item extends View {
        private final long id;
        private final int kind;

        Item(long id, String name, int kind) {
            super(ScreenReader.this.getContext());
            this.id = id;
            this.kind = kind;
            setContentDescription(name);
            setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_YES);
        }

        @Override public void onInitializeAccessibilityNodeInfo(AccessibilityNodeInfo info) {
            super.onInitializeAccessibilityNodeInfo(info);
            info.setClassName(kind == BUTTON ? "android.widget.Button" : kind == 0 ? "android.widget.TextView" : "android.widget.EditText");
            info.setPassword(kind == SECRET_FIELD);
            if (kind != 0) {
                info.setClickable(true);
                info.addAction(AccessibilityNodeInfo.ACTION_CLICK);
            }
        }

        @Override public boolean performAccessibilityAction(int action, Bundle arguments) {
            if (action == AccessibilityNodeInfo.ACTION_CLICK && kind != 0) {
                pressed(id);
                return true;
            }
            return super.performAccessibilityAction(action, arguments);
        }
    }
}
