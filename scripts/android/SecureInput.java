package io.github.herryg91.sandi;

import android.app.Activity;
import android.content.Context;
import android.os.Build;
import android.text.Editable;
import android.text.InputType;
import android.text.TextWatcher;
import android.text.method.KeyListener;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.view.accessibility.AccessibilityNodeInfo;
import android.view.inputmethod.EditorInfo;
import android.widget.EditText;
import java.lang.reflect.Field;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;

// The hidden field that the keyboard types into, in place of the one Fyne makes. Fyne passes typed
// text on as modified UTF-8, one printable character at a time, which loses emoji, tabs and some
// spaces; this field hands over whole edits as UTF-8 bytes (spec 003 research R4). Fyne sets the field
// up again each time the keyboard opens: those changes are not typing, and never lower the protection.
public final class SecureInput extends EditText {
    static final int PLAIN = 0;
    static final int SECRET = 1;
    static final int SECRET_LINES = 2;
    static final int WIPE = 3;

    private static final int PASSWORD = InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD |
        InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS;

    private int mode;
    private int setups;
    private boolean ready;

    private SecureInput(Context context) {
        super(context);
        // Other apps' accessibility services could read what is typed here; ScreenReader names the real field.
        setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
        super.addTextChangedListener(new Typing());
        ready = true;
    }

    // Runs in Go; deletes counts characters, not UTF-16 units.
    private static native void typed(int deletes, byte[] text);

    // Called from Go when a field gets the focus (PLAIN, SECRET or SECRET_LINES), or to forget what was typed.
    static void apply(final Activity activity, final int mode) {
        activity.runOnUiThread(new Runnable() {
            @Override public void run() {
                try {
                    Field slot = activity.getClass().getDeclaredField("mTextEdit");
                    slot.setAccessible(true);
                    EditText old = (EditText) slot.get(activity);
                    if (old != null && !(old instanceof SecureInput)) {
                        SecureInput field = new SecureInput(activity);
                        field.setVisibility(old.getVisibility());
                        ((ViewGroup) old.getParent()).removeView(old);
                        activity.addContentView(field, old.getLayoutParams());
                        slot.set(activity, field);
                        old = field;
                        followKeyboard(activity);
                    }
                    if (old != null) {
                        ((SecureInput) old).prepare(mode);
                    }
                } catch (ReflectiveOperationException e) {
                    throw new IllegalStateException("The keyboard field of Fyne has changed", e);
                }
            }
        });
    }

    // Fyne asks for the room that the system bars and the keyboard take only when the layout changes. From Android 15 on the
    // window always fills the screen, so the keyboard changes no layout, and it covered the field that was typed in.
    private static void followKeyboard(final Activity activity) throws ReflectiveOperationException {
        final Method update = activity.getClass().getDeclaredMethod("updateLayout");
        update.setAccessible(true);
        final View window = activity.getWindow().getDecorView();
        window.setOnApplyWindowInsetsListener(new View.OnApplyWindowInsetsListener() {
            @Override public WindowInsets onApplyWindowInsets(View view, WindowInsets insets) {
                try {
                    update.invoke(activity);
                } catch (ReflectiveOperationException e) {
                    throw new IllegalStateException("The layout of Fyne has changed", e);
                }
                return view.onApplyWindowInsets(insets);
            }
        });
        window.requestApplyInsets();
    }

    // Some services list hidden views as well, so the text is left out of what they get.
    @Override public void onInitializeAccessibilityNodeInfo(AccessibilityNodeInfo info) {
        super.onInitializeAccessibilityNodeInfo(info);
        info.setText(null);
    }

    private void prepare(int next) {
        if (next != WIPE) {
            mode = next;
            setImeOptions(EditorInfo.IME_ACTION_DONE);
            setInputType(InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS);
        }
        // One character stays in the field, as Fyne keeps it, so every keyboard can send a backspace.
        setText(" ");
        setSelection(1);
    }

    // Each change of the type starts the keyboard again, and keys pressed during several starts in a row are lost.
    @Override public void setInputType(int type) {
        if (mode != PLAIN) {
            type = mode == SECRET ? PASSWORD : PASSWORD | InputType.TYPE_TEXT_FLAG_MULTI_LINE;
        }
        if (type != getInputType()) {
            setups++;
            super.setInputType(type);
            setups--;
        }
    }

    @Override public void setKeyListener(KeyListener listener) {
        setups++;
        super.setKeyListener(listener);
        setups--;
    }

    // Changes the text in place, because TextView starts the keyboard again for a new one.
    @Override public void setText(CharSequence text, BufferType type) {
        if (!ready) {
            super.setText(text, type);
            return;
        }
        setups++;
        getText().replace(0, length(), text);
        setups--;
    }

    @Override public void setImeOptions(int options) {
        if (mode == SECRET_LINES) {
            options = EditorInfo.IME_FLAG_NO_ENTER_ACTION;
        }
        if (Build.VERSION.SDK_INT >= 26) {
            options |= EditorInfo.IME_FLAG_NO_PERSONALIZED_LEARNING;
        }
        super.setImeOptions(options | EditorInfo.IME_FLAG_NO_FULLSCREEN);
    }

    // Fyne adds a listener of its own, which would type everything a second time.
    @Override public void addTextChangedListener(TextWatcher watcher) { }

    // TextView has methods of the same names, so the listener is an object of its own.
    private final class Typing implements TextWatcher {
        private int deleted;

        @Override public void beforeTextChanged(CharSequence s, int start, int count, int after) {
            deleted = Character.codePointCount(s, start, start + count);
        }

        @Override public void onTextChanged(CharSequence s, int start, int before, int count) {
            if (setups == 0 && (deleted > 0 || count > 0)) {
                typed(deleted, s.subSequence(start, start + count).toString().getBytes(StandardCharsets.UTF_8));
            }
        }

        @Override public void afterTextChanged(Editable s) {
            if (setups == 0 && s.length() == 0) {
                setups++;
                s.append(" ");
                setups--;
            }
        }
    }
}
