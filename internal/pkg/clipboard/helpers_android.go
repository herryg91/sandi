//go:build android

package clipboard

import "github.com/herryg91/sandi/internal/pkg/androidx"

// alarm returns the AlarmManager and the PendingIntent of the clear alarm: a broadcast to Fyne's
// own receiver, which is already in the manifest. Its only job is to wake the process.
func alarm(j *androidx.J) (androidx.Ref, androidx.Ref) {
	am := j.Call(j.App(), "getSystemService", "(Ljava/lang/String;)Ljava/lang/Object;", j.Str([]byte("alarm")))
	intent := j.New("android/content/Intent", "()V")
	pkg := j.Call(j.App(), "getPackageName", "()Ljava/lang/String;")
	j.Call(intent, "setClassName", "(Ljava/lang/String;Ljava/lang/String;)Landroid/content/Intent;",
		pkg, j.Str([]byte("org.golang.app.FyneNotificationReceiver")))
	const immutable, updateCurrent = 0x04000000, 0x08000000
	pi := j.Static("android/app/PendingIntent", "getBroadcast",
		"(Landroid/content/Context;ILandroid/content/Intent;I)Landroid/app/PendingIntent;",
		j.App(), int32(4242), intent, int32(immutable|updateCurrent))
	return am, pi
}

// setAlarm sets the clear alarm for atMillis. An app that targets SDK 31 or later needs the
// SCHEDULE_EXACT_ALARM permission for an exact alarm, and Sandi declares no permission, so from
// Android 12 on the alarm is inexact: it needs no permission, but Android may deliver it late.
// Below Android 12, or if exact alarms are allowed, it is exact (research R12).
func setAlarm(j *androidx.J, am, pi androidx.Ref, atMillis int64) {
	const rtcWakeup = int32(0)
	if j.SDK() < 31 || j.Bool(am, "canScheduleExactAlarms", "()Z") {
		j.Void(am, "setExactAndAllowWhileIdle", "(IJLandroid/app/PendingIntent;)V", rtcWakeup, atMillis, pi)
		return
	}
	j.Void(am, "setAndAllowWhileIdle", "(IJLandroid/app/PendingIntent;)V", rtcWakeup, atMillis, pi)
}
