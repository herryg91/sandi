package io.github.herryg91.sandi;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.net.Uri;
import android.os.Binder;
import android.os.ParcelFileDescriptor;
import android.os.SystemClock;
import android.provider.OpenableColumns;
import android.provider.Settings;
import java.io.BufferedReader;
import java.io.File;
import java.io.FileNotFoundException;
import java.io.FileReader;
import java.io.IOException;

public final class BackupProvider extends ContentProvider {
    private static final String AUTHORITY = "io.github.herryg91.sandi.backups";

    private static final class Snapshot {
        final File file;
        final String name;

        Snapshot(File file, String name) {
            this.file = file;
            this.name = name;
        }
    }

    @Override public boolean onCreate() {
        return true;
    }

    private Snapshot resolve(Uri uri) throws FileNotFoundException {
        String path = uri.getEncodedPath();
        if (!"content".equals(uri.getScheme()) || !AUTHORITY.equals(uri.getEncodedAuthority()) ||
                path == null || !path.matches("/[a-f0-9]{32}") ||
                uri.getEncodedQuery() != null || uri.getEncodedFragment() != null ||
                getContext().checkUriPermission(uri, Binder.getCallingPid(), Binder.getCallingUid(),
                    Intent.FLAG_GRANT_READ_URI_PERMISSION) != PackageManager.PERMISSION_GRANTED) {
            throw new FileNotFoundException("Backup not available");
        }
        File root = new File(getContext().getCacheDir(), "vault-shares");
        File dir = new File(root, path.substring(1));
        File payload = new File(dir, "snapshot");
        File ready = new File(dir, "ready");
        try {
            File expectedRoot = new File(getContext().getCacheDir().getCanonicalFile(), "vault-shares");
            File expectedDir = new File(expectedRoot, path.substring(1));
            if (!payload.getCanonicalFile().equals(new File(expectedDir, "snapshot")) ||
                    !ready.getCanonicalFile().equals(new File(expectedDir, "ready")) ||
                    !payload.isFile() || !ready.isFile() || ready.length() > 128) {
                throw new IOException();
            }
            try (BufferedReader reader = new BufferedReader(new FileReader(ready))) {
                int boot = Integer.parseInt(reader.readLine());
                long start = Long.parseLong(reader.readLine());
                String name = reader.readLine();
                long elapsed = SystemClock.elapsedRealtime();
                int currentBoot = Settings.Global.getInt(getContext().getContentResolver(), "boot_count", -1);
                if (boot < 0 || boot != currentBoot || start < 0 || elapsed < start ||
                        elapsed - start >= 3600000 || name == null ||
                        !name.matches("Sandi-[0-9]{4}-[0-9]{2}-[0-9]{2}-[0-9]{4}\\.sandi") ||
                        reader.readLine() != null) {
                    throw new IOException();
                }
                return new Snapshot(payload, name);
            }
        } catch (IOException | IllegalArgumentException unavailable) {
            throw new FileNotFoundException("Backup not available");
        }
    }

    @Override public ParcelFileDescriptor openFile(Uri uri, String mode) throws FileNotFoundException {
        if (!"r".equals(mode)) {
            throw new FileNotFoundException("Backup is read-only");
        }
        return ParcelFileDescriptor.open(resolve(uri).file, ParcelFileDescriptor.MODE_READ_ONLY);
    }

    @Override public Cursor query(Uri uri, String[] projection, String selection,
            String[] selectionArgs, String sortOrder) {
        if (selection != null || selectionArgs != null || sortOrder != null) {
            throw new UnsupportedOperationException();
        }
        Snapshot snapshot;
        try {
            snapshot = resolve(uri);
        } catch (FileNotFoundException unavailable) {
            return null;
        }
        String[] columns = projection == null
            ? new String[]{OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE} : projection;
        Object[] values = new Object[columns.length];
        for (int i = 0; i < columns.length; i++) {
            switch (columns[i]) {
                case OpenableColumns.DISPLAY_NAME: values[i] = snapshot.name; break;
                case OpenableColumns.SIZE: values[i] = snapshot.file.length(); break;
                default: throw new IllegalArgumentException("Unsupported backup metadata");
            }
        }
        MatrixCursor cursor = new MatrixCursor(columns, 1);
        cursor.addRow(values);
        return cursor;
    }

    @Override public String getType(Uri uri) { return "application/octet-stream"; }
    @Override public Uri insert(Uri uri, ContentValues values) { throw new UnsupportedOperationException(); }
    @Override public int delete(Uri uri, String selection, String[] args) { throw new UnsupportedOperationException(); }
    @Override public int update(Uri uri, ContentValues values, String selection, String[] args) { throw new UnsupportedOperationException(); }
}
