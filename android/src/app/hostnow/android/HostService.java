package app.hostnow.android;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Intent;
import android.os.Binder;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.util.Log;

import org.json.JSONException;
import org.json.JSONObject;

import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.StandardCopyOption;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public final class HostService extends Service {
    private static final String CHANNEL = "hostnow-host";
    private static final String STOP = "app.hostnow.android.STOP";
    private static final int NOTIFICATION_ID = 1;
    // Service instances can be replaced while the previous instance closes the Core.
    private static final ExecutorService CORE = Executors.newSingleThreadExecutor();

    static final class Connection {
        final String url;
        final String appKey;
        final String systemToken;

        Connection(JSONObject info) throws JSONException {
            url = info.getString("url");
            appKey = info.getString("app_key");
            systemToken = info.getString("system_token");
        }
    }

    final class LocalBinder extends Binder {
        HostService service() {
            return HostService.this;
        }
    }

    private final IBinder binder = new LocalBinder();
    private final Handler main = new Handler(Looper.getMainLooper());
    private Connection connection;
    private boolean busy;
    private boolean stopping;
    private String error;
    private boolean started;
    private String language = "en";

    @Override public void onCreate() {
        super.onCreate();
        NotificationChannel channel = new NotificationChannel(CHANNEL, "HostNow", NotificationManager.IMPORTANCE_LOW);
        getSystemService(NotificationManager.class).createNotificationChannel(channel);
    }

    @Override public IBinder onBind(Intent intent) {
        return binder;
    }

    Connection connection() { return connection; }
    boolean busy() { return busy; }
    String error() { return error == null ? null : text("Could not open HostNow\n", "เปิด HostNow ไม่สำเร็จ\n") + error; }

    String text(String english, String thai) { return "th".equals(language) ? thai : english; }

    void setLanguage(String choice) {
        if ((!"en".equals(choice) && !"th".equals(choice)) || choice.equals(language)) return;
        language = choice;
        if (started && !stopping) getSystemService(NotificationManager.class).notify(NOTIFICATION_ID, notification());
    }

    @Override public int onStartCommand(Intent intent, int flags, int startId) {
        if (intent != null && STOP.equals(intent.getAction())) {
            stopHost();
            return START_NOT_STICKY;
        }
        if (stopping) return START_NOT_STICKY;
        startForeground(NOTIFICATION_ID, notification());
        if (!started) {
            started = true;
            busy = true;
            error = null;
            CORE.execute(this::startCore);
        }
        return START_NOT_STICKY;
    }

    private Notification notification() {
        int flags = PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE;
        Intent openApp = new Intent(this, HostActivity.class).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP);
        Intent stop = new Intent(this, HostService.class).setAction(STOP);
        return new Notification.Builder(this, CHANNEL)
                .setSmallIcon(R.drawable.ic_host_status)
                .setContentTitle("HostNow")
                .setContentText(text("Tap to open the host dashboard", "แตะเพื่อเปิดแดชบอร์ดของโฮสต์"))
                .setContentIntent(PendingIntent.getActivity(this, 0, openApp, flags))
                .setOngoing(true)
                .addAction(new Notification.Action.Builder(
                        R.drawable.ic_host_status, text("Stop HostNow", "หยุด HostNow"), PendingIntent.getService(this, 1, stop, flags)).build())
                .build();
    }

    private void startCore() {
        try {
            File sample = File.createTempFile("event-survey-", ".zip", getCacheDir());
            try {
                try (InputStream source = getAssets().open("event-survey.zip")) {
                    Files.copy(source, sample.toPath(), StandardCopyOption.REPLACE_EXISTING);
                }
                File data = new File(getFilesDir(), "hostnow");
                File tunnel = new File(getApplicationInfo().nativeLibraryDir, "libcloudflared.so");
                JSONObject info = new JSONObject(NativeHost.start(data.getAbsolutePath(), sample.getAbsolutePath(), tunnel.getAbsolutePath()));
                if (info.has("error")) throw new IOException(info.getString("error"));
                Connection ready = new Connection(info);
                String choice = info.optString("language", "en");
                main.post(() -> {
                    if (stopping) return;
                    connection = ready;
                    busy = false;
                    setLanguage(choice);
                });
            } finally {
                sample.delete();
            }
        } catch (Exception | LinkageError failure) {
            stopCore();
            main.post(() -> {
                if (stopping) return;
                started = false;
                busy = false;
                error = failure.getMessage() != null ? failure.getMessage() : failure.toString();
                stopForeground(STOP_FOREGROUND_REMOVE);
                stopSelf();
            });
        }
    }

    private void stopHost() {
        if (stopping) return;
        stopping = true;
        busy = true;
        connection = null;
        CORE.execute(() -> {
            stopCore();
            main.post(() -> {
                started = false;
                stopping = false;
                busy = false;
                stopForeground(STOP_FOREGROUND_REMOVE);
                stopSelf();
            });
        });
    }

    private void stopCore() {
        try {
            String warning = NativeHost.stop();
            if (!warning.isEmpty()) Log.w("HostNow", "Core reported an error while stopping");
        } catch (LinkageError failure) {
            Log.w("HostNow", "Core library unavailable");
        }
    }

    @Override public void onDestroy() {
        if (started && !stopping) {
            stopping = true;
            connection = null;
            CORE.execute(this::stopCore);
        }
        super.onDestroy();
    }
}
