package io.github.herryg91.sandi.clipprobe;

import android.app.Activity;
import android.app.AlarmManager;
import android.app.PendingIntent;
import android.content.ClipData;
import android.content.ClipDescription;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.os.PersistableBundle;
import android.os.SystemClock;
import android.util.Log;

/** Copies a synthetic sensitive clip, then tries to verify and clear it at the deadline, as Sandi would. */
public final class ProbeActivity extends Activity {
    static final String TAG = "ClipProbe";
    static final String MARKER = "sandi.owner";
    static String marker;
    static String value;
    static long due;

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        onNewIntent(getIntent());
    }

    @Override public void onNewIntent(Intent intent) {
        // The clipboard is available only to the focused window.
        new Handler(Looper.getMainLooper()).postDelayed(() -> copy(intent.getIntExtra("seconds", 10)), 800);
    }

    private void copy(int seconds) {
        marker = Long.toHexString(System.nanoTime());
        value = "synthetic-clip-value";
        due = SystemClock.elapsedRealtime() + seconds * 1000L;
        ClipData clip = ClipData.newPlainText("Probe", value);
        PersistableBundle extras = new PersistableBundle();
        extras.putBoolean("android.content.extra.IS_SENSITIVE", true);
        extras.putString(MARKER, marker);
        clip.getDescription().setExtras(extras);
        ((ClipboardManager) getSystemService(CLIPBOARD_SERVICE)).setPrimaryClip(clip);
        AlarmManager alarms = (AlarmManager) getSystemService(ALARM_SERVICE);
        PendingIntent wake = PendingIntent.getBroadcast(this, 1, new Intent(this, ProbeReceiver.class),
            PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        alarms.setAndAllowWhileIdle(AlarmManager.ELAPSED_REALTIME_WAKEUP, due, wake);
        Context app = getApplicationContext();
        new Handler(Looper.getMainLooper()).postDelayed(() -> check(app, "timer"), seconds * 1000L);
        Log.i(TAG, "copied, deadline in " + seconds + " s");
    }

    /** Clears only when both the owner marker and the content are verified. */
    static void check(Context app, String source) {
        ClipboardManager clipboard = (ClipboardManager) app.getSystemService(CLIPBOARD_SERVICE);
        ClipDescription description = clipboard.getPrimaryClipDescription();
        ClipData clip = clipboard.getPrimaryClip();
        PersistableBundle extras = description == null ? null : description.getExtras();
        boolean owned = extras != null && marker != null && marker.equals(extras.getString(MARKER));
        boolean same = clip != null && value != null && value.contentEquals(clip.getItemAt(0).coerceToText(app));
        Log.i(TAG, source + " late_ms=" + (SystemClock.elapsedRealtime() - due) + " description_readable=" + (description != null)
            + " content_readable=" + (clip != null) + " owned=" + owned + " same=" + same);
        if (owned && same) {
            clipboard.clearPrimaryClip();
            Log.i(TAG, source + " cleared");
        }
    }

    @Override public void onWindowFocusChanged(boolean focused) {
        if (focused && due != 0 && SystemClock.elapsedRealtime() > due) {
            check(getApplicationContext(), "return");
        }
    }
}
