package io.github.herryg91.sandi.backuptest;

import android.app.Activity;
import android.content.Intent;
import android.database.Cursor;
import android.net.Uri;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.provider.OpenableColumns;
import android.util.Log;
import java.io.InputStream;
import java.security.MessageDigest;

public final class ReceiverActivity extends Activity {
    private static final String TAG = "SandiBackupReceiver";

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        String denied = getIntent().getStringExtra("ungranted_uri");
        if (denied != null) {
            try (InputStream stream = getContentResolver().openInputStream(Uri.parse(denied))) {
                Log.e(TAG, "ungranted read accepted");
            } catch (Exception expected) {
                Log.i(TAG, "ungranted read denied");
            }
            finish();
            return;
        }
        Uri uri = getIntent().getParcelableExtra(Intent.EXTRA_STREAM);
        if (uri == null) {
            finish();
            return;
        }
        Log.i(TAG, "selected URI " + uri);
        new Thread(() -> {
            verify(uri);
            new Handler(Looper.getMainLooper()).postDelayed(() -> new Thread(() -> verify(uri)).start(), 35000);
        }).start();
    }

    private void verify(Uri uri) {
        try (Cursor metadata = getContentResolver().query(uri, new String[]{OpenableColumns.DISPLAY_NAME,
                OpenableColumns.SIZE}, null, null, null);
                InputStream stream = getContentResolver().openInputStream(uri)) {
            if (metadata == null || !metadata.moveToFirst() || stream == null) {
                throw new IllegalStateException("missing snapshot");
            }
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            byte[] buffer = new byte[4096];
            for (int n; (n = stream.read(buffer)) != -1;) {
                digest.update(buffer, 0, n);
            }
            StringBuilder hex = new StringBuilder();
            for (byte b : digest.digest()) hex.append(String.format("%02x", b & 0xff));
            Log.i(TAG, "read " + metadata.getString(0) + " size=" + metadata.getLong(1) + " sha256=" + hex);
        } catch (Exception failed) {
            Log.e(TAG, "read failed " + failed.getClass().getSimpleName());
        }
        try (android.os.ParcelFileDescriptor fd = getContentResolver().openFileDescriptor(uri, "w")) {
            Log.e(TAG, "write accepted");
        } catch (Exception expected) {
            Log.i(TAG, "write denied");
        }
        try (InputStream stream = getContentResolver().openInputStream(uri.buildUpon().appendPath("extra").build())) {
            Log.e(TAG, "descendant accepted");
        } catch (Exception expected) {
            Log.i(TAG, "descendant denied");
        }
    }
}
