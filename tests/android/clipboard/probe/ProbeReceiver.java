package io.github.herryg91.sandi.clipprobe;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

public final class ProbeReceiver extends BroadcastReceiver {
    @Override public void onReceive(Context context, Intent intent) {
        ProbeActivity.check(context.getApplicationContext(), "alarm");
    }
}
