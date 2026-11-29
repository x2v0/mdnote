package x2v0.mdnote;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.os.Build;
import android.os.IBinder;
import android.util.Log;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;

public class ServerService extends Service {
    private static final String TAG = "mdnote-server";
    private static final String CHANNEL_ID = "mdnote-server";
    private static final int NOTIFICATION_ID = 1;
    private static final int PORT = 8333;
    private Process process;

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        startForegroundCompat();
        if (process == null) {
            startServer();
        }
        return START_STICKY;
    }

    private void startForegroundCompat() {
        Notification.Builder b;
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationChannel ch = new NotificationChannel(
                CHANNEL_ID,
                "mdnote server",
                NotificationManager.IMPORTANCE_LOW);
            NotificationManager nm = getSystemService(NotificationManager.class);
            nm.createNotificationChannel(ch);
            b = new Notification.Builder(this, CHANNEL_ID);
        } else {
            b = new Notification.Builder(this);
        }
        b.setContentTitle("mdnote")
         .setContentText("Local server running on port 8333")
         .setSmallIcon(android.R.drawable.stat_sys_download_done)
         .setOngoing(true);
        Notification n = b.build();
        if (Build.VERSION.SDK_INT >= 29) {
            startForeground(NOTIFICATION_ID, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC);
        } else {
            startForeground(NOTIFICATION_ID, n);
        }
    }

    private void startServer() {
        try {
            File contentDir = new File(getExternalFilesDir(null), "content");
            if (!contentDir.exists()) {
                contentDir.mkdirs();
                extractAssets("test-content", contentDir);
            }

            File soFile = new File(getApplicationInfo().nativeLibraryDir, "libmdnote-server.so");
            if (!soFile.exists()) {
                Log.e(TAG, "missing .so: " + soFile.getAbsolutePath());
                return;
            }
            soFile.setExecutable(true);

            ProcessBuilder pb = new ProcessBuilder(
                soFile.getAbsolutePath(),
                "-root", contentDir.getAbsolutePath(),
                "-port", String.valueOf(PORT)
            );
            pb.redirectErrorStream(true);
            process = pb.start();
            Log.i(TAG, "server started pid=" + process.pid() + " root=" + contentDir);
        } catch (Exception e) {
            Log.e(TAG, "failed to start server", e);
        }
    }

    private void extractAssets(String assetDir, File destDir) {
        try {
            String[] items = getAssets().list(assetDir);
            if (items == null) return;
            for (String item : items) {
                String assetPath = assetDir + "/" + item;
                String[] sub = getAssets().list(assetPath);
                File out = new File(destDir, item);
                if (sub != null && sub.length > 0) {
                    out.mkdirs();
                    extractAssets(assetPath, out);
                } else {
                    try (InputStream in = getAssets().open(assetPath);
                         OutputStream os = new FileOutputStream(out)) {
                        byte[] buf = new byte[8192];
                        int n;
                        while ((n = in.read(buf)) > 0) os.write(buf, 0, n);
                    }
                }
            }
        } catch (Exception e) {
            Log.e(TAG, "extractAssets failed", e);
        }
    }

    @Override
    public void onDestroy() {
        if (process != null) {
            process.destroy();
            process = null;
        }
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent intent) { return null; }
}
