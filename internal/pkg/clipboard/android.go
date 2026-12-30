//go:build android

package clipboard

import (
	"sync"
	"time"

	"github.com/herryg91/sandi/internal/pkg/androidx"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// Android is the clipboard on Android (research R12). Since Android 10 a background app cannot read
// the clipboard, so the timeout clears it without checking what it holds. A frozen app's Go timer
// does not run, so an alarm wakes the process at the deadline; the overdue timer then fires.
type Android struct {
	mu      sync.Mutex
	pending bool // a value Sandi copied may still be on the clipboard
	until   time.Time
	timer   *time.Timer
}

func NewAndroid() *Android {
	return &Android{}
}

// Guarded is false: an app that is not in front cannot read the clipboard since Android 10.
func (c *Android) Guarded() bool { return false }

// Copy puts value on the clipboard marked sensitive (FR-016), so the system's clipboard preview
// shows dots, and sets the alarm and the timer that clear it.
func (c *Android) Copy(value []byte, clearAfter time.Duration) (time.Time, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.timer != nil {
		c.timer.Stop()
	}
	until := time.Now().Add(clearAfter)
	err := androidx.Run(func(j *androidx.J) error {
		cm := j.Call(j.App(), "getSystemService", "(Ljava/lang/String;)Ljava/lang/Object;", j.Str([]byte("clipboard")))
		// S6: the value passes through a Java String, which cannot be zeroed.
		cd := j.Static("android/content/ClipData", "newPlainText",
			"(Ljava/lang/CharSequence;Ljava/lang/CharSequence;)Landroid/content/ClipData;", j.Str([]byte("Sandi")), j.Str(value))
		if j.SDK() >= 24 {
			extras := j.New("android/os/PersistableBundle", "()V")
			j.Void(extras, "putBoolean", "(Ljava/lang/String;Z)V", j.Str([]byte("android.content.extra.IS_SENSITIVE")), true)
			j.Void(j.Call(cd, "getDescription", "()Landroid/content/ClipDescription;"), "setExtras", "(Landroid/os/PersistableBundle;)V", extras)
		}
		j.Void(cm, "setPrimaryClip", "(Landroid/content/ClipData;)V", cd)
		am, pi := alarm(j)
		setAlarm(j, am, pi, until.UnixMilli())
		return nil
	})
	if err != nil {
		return time.Time{}, apperror.New(apperror.ClipboardUnavailable, "")
	}
	c.pending, c.until = true, until
	// A timer that fired just before a newer Copy moved the deadline does nothing.
	c.timer = time.AfterFunc(clearAfter, func() {
		c.mu.Lock()
		due := c.pending && !time.Now().Before(c.until)
		c.mu.Unlock()
		if due {
			c.Clear()
		}
	})
	return until, nil
}

// Clear empties the clipboard if a value Sandi copied may still be on it, and cancels the alarm.
// Fyne's alarm receiver posts an empty notification on Android 10–12; it is cancelled too.
func (c *Android) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
	if !c.pending {
		return
	}
	c.pending = false
	_ = androidx.Run(func(j *androidx.J) error {
		cm := j.Call(j.App(), "getSystemService", "(Ljava/lang/String;)Ljava/lang/Object;", j.Str([]byte("clipboard")))
		if j.SDK() >= 28 {
			j.Void(cm, "clearPrimaryClip", "()V")
		} else {
			empty := j.Static("android/content/ClipData", "newPlainText",
				"(Ljava/lang/CharSequence;Ljava/lang/CharSequence;)Landroid/content/ClipData;", j.Str(nil), j.Str(nil))
			j.Void(cm, "setPrimaryClip", "(Landroid/content/ClipData;)V", empty)
		}
		am, pi := alarm(j)
		j.Void(am, "cancel", "(Landroid/app/PendingIntent;)V", pi)
		nm := j.Call(j.App(), "getSystemService", "(Ljava/lang/String;)Ljava/lang/Object;", j.Str([]byte("notification")))
		j.Void(nm, "cancelAll", "()V")
		return nil
	})
}
