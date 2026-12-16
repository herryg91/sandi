//go:build android

package clipboard

import "github.com/herryg91/sandi/internal/pkg/androidx"

// alarm returns the AlarmManager and the PendingIntent of the clear alarm: a broadcast to Fyne's
// own receiver, which is already in the manifest. Its only job is to wake the process; exact alarms
// need no permission while the APK targets SDK < 31 (research R12).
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
