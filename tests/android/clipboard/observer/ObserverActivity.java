package io.github.herryg91.sandi.clipobserver;

import android.app.Activity;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Intent;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;

/** Watches the clipboard from the foreground. It logs only whose clip is there, never the content. */
public final class ObserverActivity extends Activity {
    private final Handler main = new Handler(Looper.getMainLooper());
    private String last = "";

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        onNewIntent(getIntent());
        main.post(new Runnable() {
            @Override public void run() {
                observe();
                main.postDelayed(this, 250);
            }
        });
    }

    @Override public void onNewIntent(Intent intent) {
        // "sample" puts text there that only an exact paste keeps: a tab, a no-break space and characters above U+FFFF.
        // "own" replaces the clip with another value, "same" with an identical value from this app.
        String replace = intent.getStringExtra("replace");
        if (replace == null) return;
        main.postDelayed(() -> {
            String text = replace.equals("same") ? "synthetic-clip-value"
                : replace.equals("sample") ? "a\tb\u00a0\uD83D\uDDDD\uD83D\uDC69\u200D\uD83D\uDCBB\u6F14\r\n  end \n" : "observer-value";
            manager().setPrimaryClip(ClipData.newPlainText("Observer", text));
            Log.i("ClipObserver", "replaced with " + replace);
        }, 800);
    }

    private ClipboardManager manager() {
        return (ClipboardManager) getSystemService(CLIPBOARD_SERVICE);
    }

    private void observe() {
        if (!hasWindowFocus()) return;
        ClipData clip = manager().getPrimaryClip();
        String now = clip == null ? "empty" : "label=" + clip.getDescription().getLabel();
        if (!now.equals(last)) Log.i("ClipObserver", now);
        last = now;
    }
}
