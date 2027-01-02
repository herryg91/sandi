//go:build android

package saf

import (
	"errors"
	"time"

	"github.com/herryg91/sandi/internal/pkg/androidx"
)

const (
	dc       = "android/provider/DocumentsContract"
	resolver = "()Landroid/content/ContentResolver;"
	// FlagRename is DocumentsContract.Document.FLAG_SUPPORTS_RENAME.
	FlagRename    = 0x40
	FlagDelete    = 0x04
	flagDirCreate = 0x08
	FlagPartial   = 0x2000
)

// ErrPermission: the provider refused, most often because the folder grant is gone.
var ErrPermission = errors.New("saf: permission denied")

// Doc is one document in a folder.
type Doc struct {
	Loc       string
	Name      string
	Flags     int32
	Directory bool
}

// Grant keeps read and write access to a folder the user just picked, across restarts. Fyne's
// picker keeps only read access (research R8).
func Grant(folder string) error {
	p, ok := Parse(folder)
	if !ok || p.Doc != "" || p.Vault != "" {
		return errors.New("saf: not a folder location")
	}
	if p.Authority != LocalAuthority && p.Authority != DriveAuthority {
		return ErrNotLocal
	}
	return mapErr(androidx.Run(func(j *androidx.J) error {
		tree := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(folder)))
		if p.Authority == DriveAuthority {
			label, flags := driveFolderInfo(j, tree, p.Tree)
			if j.Err() != nil {
				return j.Err()
			}
			if label == "" || flags&flagDirCreate == 0 {
				return ErrPermission
			}
		}
		cr := j.Call(j.App(), "getContentResolver", resolver)
		j.Void(cr, "takePersistableUriPermission", "(Landroid/net/Uri;I)V", tree, int32(3))
		return nil
	}))
}

func driveFolderInfo(j *androidx.J, tree androidx.Ref, id string) (string, int32) {
	root := j.Static(dc, "buildDocumentUriUsingTree", "(Landroid/net/Uri;Ljava/lang/String;)Landroid/net/Uri;", tree, j.Str([]byte(id)))
	label, flags := stat(j, root)
	if label != "" {
		driveLabels.Store(id, label)
	}
	return label, flags
}

// List returns the documents in a folder: a folder URI from the picker, or Parent of a location.
func List(folder string) ([]Doc, error) {
	p, ok := Parse(folder)
	if !ok || p.Vault != "" || (p.Authority != LocalAuthority && p.Authority != DriveAuthority) {
		return nil, errors.New("saf: not a folder location")
	}
	// A cloud provider can initially return a partial listing while fetching the rest.
	// Never decide a vault is missing or a name is free from that snapshot.
	for attempt := 0; ; attempt++ {
		docs, err := listOnce(p)
		if !errors.Is(err, errLoading) || attempt >= 20 {
			return docs, err
		}
		time.Sleep(250 * time.Millisecond)
	}
}

var errLoading = errors.New("saf: incomplete folder listing")

func listOnce(p Place) ([]Doc, error) {
	dir := p.Doc
	if dir == "" {
		dir = p.Tree
	}
	var out []Doc
	err := androidx.Run(func(j *androidx.J) error {
		tree := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;",
			j.Str([]byte(Place{Authority: p.Authority, Tree: p.Tree}.String())))
		if p.Authority == DriveAuthority {
			if _, loaded := driveLabels.Load(p.Tree); !loaded {
				driveFolderInfo(j, tree, p.Tree)
			}
		}
		kids := j.Static(dc, "buildChildDocumentsUriUsingTree", "(Landroid/net/Uri;Ljava/lang/String;)Landroid/net/Uri;", tree, j.Str([]byte(dir)))
		cr := j.Call(j.App(), "getContentResolver", resolver)
		cur := j.Call(cr, "query",
			"(Landroid/net/Uri;[Ljava/lang/String;Ljava/lang/String;[Ljava/lang/String;Ljava/lang/String;)Landroid/database/Cursor;",
			kids, j.StrArray("document_id", "_display_name", "flags", "mime_type"), nil, nil, nil)
		if j.Err() != nil || cur == 0 {
			return errors.New("saf: the folder cannot be listed")
		}
		defer j.Void(cur, "close", "()V")
		if p.Authority == DriveAuthority {
			extras := j.Call(cur, "getExtras", "()Landroid/os/Bundle;")
			if extras != 0 {
				if j.Bool(extras, "getBoolean", "(Ljava/lang/String;)Z", j.Str([]byte("loading"))) {
					return errLoading
				}
				if j.Bool(extras, "containsKey", "(Ljava/lang/String;)Z", j.Str([]byte("error"))) {
					return errors.New("saf: provider failed to list folder")
				}
			}
		}
		for j.Err() == nil && j.Bool(cur, "moveToNext", "()Z") {
			id := j.GoStr(j.Call(cur, "getString", "(I)Ljava/lang/String;", int32(0)))
			flags := j.Int(cur, "getInt", "(I)I", int32(2))
			name := j.GoStr(j.Call(cur, "getString", "(I)Ljava/lang/String;", int32(1)))
			if id == "" || id == dir || name == "" {
				return errors.New("saf: invalid child metadata")
			}
			out = append(out, Doc{
				Loc:       Place{Authority: p.Authority, Tree: p.Tree, Doc: id}.String(),
				Name:      name,
				Flags:     flags,
				Directory: j.GoStr(j.Call(cur, "getString", "(I)Ljava/lang/String;", int32(3))) == "vnd.android.document/directory",
			})
		}
		return nil
	})
	return out, mapErr(err)
}

// Create makes a new document in folder, writes data and syncs it to storage. The provider picks
// another name when name is taken ("x (1).sandi"): the returned Doc has the name it got.
func Create(folder, name string, data []byte) (Doc, error) {
	var d Doc
	err := androidx.Run(func(j *androidx.J) error {
		parent := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(folder)))
		cr := j.Call(j.App(), "getContentResolver", resolver)
		u := j.Static(dc, "createDocument",
			"(Landroid/content/ContentResolver;Landroid/net/Uri;Ljava/lang/String;Ljava/lang/String;)Landroid/net/Uri;",
			cr, parent, j.Str([]byte("application/octet-stream")), j.Str([]byte(name)))
		if j.Err() == nil && u == 0 {
			return errors.New("saf: the provider did not create the document")
		}
		d = Doc{Loc: j.GoStr(j.Call(u, "toString", "()Ljava/lang/String;"))}
		pfd := j.Call(cr, "openFileDescriptor", "(Landroid/net/Uri;Ljava/lang/String;)Landroid/os/ParcelFileDescriptor;", u, j.Str([]byte("w")))
		fd := j.Call(pfd, "getFileDescriptor", "()Ljava/io/FileDescriptor;")
		out := j.New("java/io/FileOutputStream", "(Ljava/io/FileDescriptor;)V", fd)
		j.Void(out, "write", "([B)V", j.Bytes(data))
		j.Void(fd, "sync", "()V")
		j.Void(out, "close", "()V")
		j.Void(pfd, "close", "()V")
		// Drive publishes metadata asynchronously. The journal verifies its listing.
		if p, ok := Parse(d.Loc); ok && p.Authority == DriveAuthority {
			d.Loc = p.String()
		} else {
			d.Name, d.Flags = stat(j, u)
		}
		return nil
	})
	return d, mapErr(err)
}

// Rename gives a document a new name. The provider picks another name when name is taken: the
// returned Doc has the name it got.
func Rename(loc, name string) (Doc, error) {
	d := Doc{Loc: loc}
	err := androidx.Run(func(j *androidx.J) error {
		u := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(loc)))
		cr := j.Call(j.App(), "getContentResolver", resolver)
		if nu := j.Static(dc, "renameDocument",
			"(Landroid/content/ContentResolver;Landroid/net/Uri;Ljava/lang/String;)Landroid/net/Uri;",
			cr, u, j.Str([]byte(name))); nu != 0 {
			u = nu
			d.Loc = j.GoStr(j.Call(u, "toString", "()Ljava/lang/String;"))
		}
		// Drive publishes metadata asynchronously. The journal verifies its listing.
		if p, ok := Parse(d.Loc); ok && p.Authority == DriveAuthority {
			d.Loc = p.String()
		} else {
			d.Name, d.Flags = stat(j, u)
		}
		return nil
	})
	return d, mapErr(err)
}

func Delete(loc string) error {
	return mapErr(androidx.Run(func(j *androidx.J) error {
		u := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(loc)))
		cr := j.Call(j.App(), "getContentResolver", resolver)
		if !j.StaticBool(dc, "deleteDocument", "(Landroid/content/ContentResolver;Landroid/net/Uri;)Z", cr, u) && j.Err() == nil {
			return errors.New("saf: the document was not deleted")
		}
		return nil
	}))
}

// Read returns at most limit+1 bytes of a document.
func Read(loc string, limit int) ([]byte, error) {
	var out []byte
	err := androidx.Run(func(j *androidx.J) error {
		u := j.Static("android/net/Uri", "parse", "(Ljava/lang/String;)Landroid/net/Uri;", j.Str([]byte(loc)))
		cr := j.Call(j.App(), "getContentResolver", resolver)
		in := j.Call(cr, "openInputStream", "(Landroid/net/Uri;)Ljava/io/InputStream;", u)
		buf := j.Bytes(make([]byte, 64<<10))
		for j.Err() == nil && len(out) <= limit {
			n := j.Int(in, "read", "([B)I", buf)
			if n < 0 {
				break
			}
			out = append(out, j.GoBytes(buf, int(n))...)
		}
		j.Void(in, "close", "()V")
		return nil
	})
	return out[:min(len(out), limit+1)], mapErr(err)
}
