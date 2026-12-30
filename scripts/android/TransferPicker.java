package io.github.herryg91.sandi;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.provider.DocumentsContract;
import android.view.WindowManager;
import java.nio.charset.StandardCharsets;

// Asks the system for one local document to read, or for the folder of a new one. Android ends the
// access to the answer when the activity that got it finishes, so this one stays under Sandi's own
// window until Go is done with the file; the vault's lasting folder access is never touched.
public final class TransferPicker extends Activity {
    private static final int PICK = 1;
    private static final Uri STORAGE =
        DocumentsContract.buildRootUri("com.android.externalstorage.documents", "primary");

    private static TransferPicker live;
    private static long finished;

    private long id;
    private boolean answered;

    // Runs in Go; an empty location means that nothing was picked.
    private static native void picked(long id, byte[] location);

    static void start(Activity from, long id, boolean folder) {
        from.startActivity(new Intent(from, TransferPicker.class).putExtra("id", id).putExtra("folder", folder));
    }

    static void finish(Activity from, long id) {
        from.runOnUiThread(() -> {
            finished = Math.max(finished, id);
            if (live != null && live.id <= id) {
                live.finishActivity(PICK);
                live.finish();
            }
        });
    }

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
        id = getIntent().getLongExtra("id", 0);
        if (saved != null || id <= finished) {
            // Android ended this activity, or all of Sandi, while the picker was open: the answer has no form to go to.
            finish();
            return;
        }
        live = this;
        Intent ask;
        if (getIntent().getBooleanExtra("folder", false)) {
            ask = new Intent(Intent.ACTION_OPEN_DOCUMENT_TREE);
        } else {
            ask = new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*");
        }
        ask.putExtra(Intent.EXTRA_LOCAL_ONLY, true);
        if (Build.VERSION.SDK_INT >= 26) {
            ask.putExtra(DocumentsContract.EXTRA_INITIAL_URI, STORAGE);
        }
        try {
            startActivityForResult(ask, PICK);
        } catch (RuntimeException e) {
            answer(null);
            finish();
        }
    }

    @Override
    protected void onActivityResult(int request, int result, Intent data) {
        Uri uri = request == PICK && result == RESULT_OK && data != null ? data.getData() : null;
        answer(uri);
        if (uri == null || id <= finished) {
            finish();
            return;
        }
        startActivity(new Intent().setClassName(this, "org.golang.app.GoNativeActivity")
            .addFlags(Intent.FLAG_ACTIVITY_REORDER_TO_FRONT));
    }

    // Sandi's own window is gone from above this one, so nobody waits for the file any more.
    @Override
    protected void onRestart() {
        super.onRestart();
        if (answered) {
            finish();
        }
    }

    @Override
    protected void onDestroy() {
        if (live == this) {
            answer(null);
            live = null;
        }
        super.onDestroy();
    }

    private void answer(Uri uri) {
        if (!answered) {
            answered = true;
            picked(id, (uri == null ? "" : uri.toString()).getBytes(StandardCharsets.UTF_8));
        }
    }
}
