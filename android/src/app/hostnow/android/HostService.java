package app.hostnow.android;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.net.ConnectivityManager;
import android.net.LinkAddress;
import android.net.LinkProperties;
import android.net.Network;
import android.net.NetworkCapabilities;
import android.os.BatteryManager;
import android.os.Binder;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.PowerManager;
import android.os.SystemClock;
import android.util.Log;

import org.json.JSONException;
import org.json.JSONObject;

import java.io.File;
import java.io.IOException;
import java.net.Inet4Address;
import java.net.InetAddress;
import java.net.NetworkInterface;
import java.util.Collections;
import java.util.LinkedHashSet;
import java.util.Set;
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
    private int batteryPct = -1;
    private boolean batteryCharging;
    private String networkType = "unknown";
    private boolean powerMonitorsActive;
    private int hosting;
    private boolean saver;
    private PowerManager.WakeLock hostLock;
    private long renewAt;
    private boolean scanQueued;
    private boolean scanAgain;
    private ConnectivityManager.NetworkCallback networkCallback;
    private final BroadcastReceiver batteryReceiver = new BroadcastReceiver() {
        @Override public void onReceive(Context context, Intent intent) {
            int level = intent.getIntExtra(BatteryManager.EXTRA_LEVEL, -1);
            int scale = intent.getIntExtra(BatteryManager.EXTRA_SCALE, 100);
            int status = intent.getIntExtra(BatteryManager.EXTRA_STATUS, -1);
            int nextPct = (level >= 0 && scale > 0) ? (level * 100) / scale : -1;
            boolean nextCharging = status == BatteryManager.BATTERY_STATUS_CHARGING || status == BatteryManager.BATTERY_STATUS_FULL;
            if (nextPct != batteryPct || nextCharging != batteryCharging) {
                batteryPct = nextPct;
                batteryCharging = nextCharging;
                refreshNotification();
            }
        }
    };

    // Cellular links often have private IPv4 addresses too. Only offer the
    // addresses of LAN transports, plus visible local hotspot interfaces.
    private void publishLanAddresses() {
        Set<String> lan = new LinkedHashSet<>();
        Set<String> excluded = new LinkedHashSet<>();
        ConnectivityManager cm = getSystemService(ConnectivityManager.class);
        try {
            if (cm != null) for (Network n : cm.getAllNetworks()) {
                NetworkCapabilities caps = cm.getNetworkCapabilities(n);
                LinkProperties link = cm.getLinkProperties(n);
                if (caps == null || link == null) continue;
                boolean local = (caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)
                        || caps.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET))
                        && !caps.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR)
                        && !caps.hasTransport(NetworkCapabilities.TRANSPORT_VPN);
                for (LinkAddress entry : link.getLinkAddresses()) {
                    InetAddress ip = entry.getAddress();
                    if (ip instanceof Inet4Address) (local ? lan : excluded).add(ip.getHostAddress());
                }
            }
        } catch (RuntimeException ignored) {
            // The set of available networks can change while being inspected.
        }
        try {
            // Tethering may exist without a default Wi-Fi network.
            for (NetworkInterface iface : Collections.list(NetworkInterface.getNetworkInterfaces())) {
                String name = iface.getName();
                if (!name.matches("(wlan|swlan|softap|ap|wifi|br_wlan|br_ap)[0-9_]+") || !iface.isUp()) continue;
                for (InetAddress ip : Collections.list(iface.getInetAddresses())) {
                    if (ip instanceof Inet4Address && ip.isSiteLocalAddress()) lan.add(ip.getHostAddress());
                }
            }
        } catch (IOException | RuntimeException ignored) {
            // Some Android versions restrict interface enumeration.
        }
        lan.removeAll(excluded);
        try { NativeHost.setLanIps(String.join(",", lan)); }
        catch (LinkageError ignored) { /* startCore reports missing native libraries. */ }
    }

    // All flags belong to the main thread. A slow core startup or backup
    // must not accumulate one native call per network change.
    // A short renewable lease limits the impact of a stalled Core. It never
    // lights the display and is not held by an idle dashboard.
    private void setHosting(int state) {
        boolean changed = hosting != state;
        hosting = state;
        PowerManager power = getSystemService(PowerManager.class);
        boolean low = power != null && power.isPowerSaveMode();
        changed |= low != saver;
        saver = low;
        try {
            if (state == 0) {
                if (hostLock != null && hostLock.isHeld()) hostLock.release();
                renewAt = 0;
            } else if (power != null) {
                if (hostLock == null) {
                    hostLock = power.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "HostNow:ActiveHost");
                    hostLock.setReferenceCounted(false);
                }
                if (!hostLock.isHeld() || SystemClock.elapsedRealtime() >= renewAt) {
                    hostLock.acquire(90000L);
                    renewAt = SystemClock.elapsedRealtime() + 45000L;
                }
            }
        } catch (RuntimeException denied) {
            Log.w("HostNow", "Background CPU lease unavailable");
        }
        if (changed && powerMonitorsActive) refreshNotification();
    }

    private void requestLanScan() {
        if (!powerMonitorsActive) return;
        if (scanQueued) {
            scanAgain = true;
            return;
        }
        scanQueued = true;
        CORE.execute(() -> {
            try {
                publishLanAddresses();
                int current = NativeHost.backgroundState();
                main.post(() -> {
                    if (powerMonitorsActive && !stopping) setHosting(current);
                });
            } catch (LinkageError unavailable) {
                // Startup reports errors loading the native library.
            } finally {
                main.post(() -> {
                    scanQueued = false;
                    if (scanAgain) {
                        scanAgain = false;
                        requestLanScan();
                    }
                });
            }
        });
    }

    private final Runnable refreshLan = new Runnable() {
        @Override public void run() {
            if (!powerMonitorsActive) return;
            requestLanScan();
            main.postDelayed(this, 5000);
        }
    };

    private void startPowerMonitors() {
        if (powerMonitorsActive) return;
        powerMonitorsActive = true;
        refreshLan.run();
        Intent sticky = registerReceiver(batteryReceiver, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
        if (sticky != null) batteryReceiver.onReceive(this, sticky);
        ConnectivityManager cm = getSystemService(ConnectivityManager.class);
        if (cm != null && networkCallback == null) {
            updateNetworkType(cm);
            networkCallback = new ConnectivityManager.NetworkCallback() {
                private void changed() {
                    main.post(() -> {
                        if (networkCallback != this || !powerMonitorsActive) return;
                        String old = networkType;
                        updateNetworkType(cm);
                        requestLanScan();
                        if (!old.equals(networkType)) refreshNotification();
                    });
                }
                @Override public void onAvailable(Network n) { changed(); }
                @Override public void onCapabilitiesChanged(Network n, NetworkCapabilities c) { changed(); }
                @Override public void onLinkPropertiesChanged(Network n, LinkProperties link) {
                    changed();
                }
                @Override public void onLost(Network n) { changed(); }
            };
            try { cm.registerDefaultNetworkCallback(networkCallback); } catch (RuntimeException ignored) { networkCallback = null; }
        }
    }

    private void stopPowerMonitors() {
        if (!powerMonitorsActive) return;
        powerMonitorsActive = false;
        setHosting(0);
        scanAgain = false;
        main.removeCallbacks(refreshLan);
        try { unregisterReceiver(batteryReceiver); } catch (RuntimeException ignored) {}
        ConnectivityManager cm = getSystemService(ConnectivityManager.class);
        if (cm != null && networkCallback != null) {
            try { cm.unregisterNetworkCallback(networkCallback); } catch (RuntimeException ignored) {}
            networkCallback = null;
        }
    }

    private void updateNetworkType(ConnectivityManager cm) {
        NetworkCapabilities caps;
        try {
            Network active = cm.getActiveNetwork();
            caps = active == null ? null : cm.getNetworkCapabilities(active);
        } catch (RuntimeException unavailable) {
            networkType = "unknown";
            return;
        }
        if (caps == null) networkType = "none";
        else if (caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) || caps.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET)) networkType = "wifi";
        else if (caps.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR)) networkType = "cellular";
        else networkType = "other";
    }

    private void refreshNotification() {
        if (started && !stopping) {
            getSystemService(NotificationManager.class).notify(NOTIFICATION_ID, notification());
        }
    }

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
        startPowerMonitors();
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
        String body = text("Tap to open the host dashboard", "แตะเพื่อเปิดแดชบอร์ดของโฮสต์");
        if (hosting == 1) body = text("Hosting in background · Tap to manage", "กำลังเปิดโฮสต์เบื้องหลัง · แตะเพื่อจัดการ");
        if (hosting == 2) {
            body = text("Network disconnected — guests cannot reach HostNow", "เครือข่ายขาดการเชื่อมต่อ — ผู้เข้าร่วมจะเข้าไม่ได้");
        } else if (batteryPct >= 0 && batteryPct < 15 && !batteryCharging) {
            body = text("Low battery (" + batteryPct + "%) — plug in a charger", "แบตเตอรี่ต่ำ (" + batteryPct + "%) — กรุณาเสียบสายชาร์จ");
        }
        else if (hosting == 1 && saver) {
            body = text("Battery saver is on. Check guest connections.", "เปิดโหมดประหยัดแบตเตอรี่ โปรดตรวจการเชื่อมต่อของผู้เข้าร่วม");
        }
        return new Notification.Builder(this, CHANNEL)
                .setSmallIcon(R.drawable.ic_host_status)
                .setContentTitle("HostNow")
                .setContentText(body)
                .setContentIntent(PendingIntent.getActivity(this, 0, openApp, flags))
                .setOnlyAlertOnce(true)
                .setOngoing(true)
                .addAction(new Notification.Action.Builder(
                        R.drawable.ic_host_status, text("Stop HostNow", "หยุด HostNow"), PendingIntent.getService(this, 1, stop, flags)).build())
                .build();
    }

    private void startCore() {
        try {
            File data = new File(getFilesDir(), "hostnow");
            File tunnel = new File(getApplicationInfo().nativeLibraryDir, "libcloudflared.so");
            JSONObject info = new JSONObject(NativeHost.start(data.getAbsolutePath(), tunnel.getAbsolutePath()));
            if (info.has("error")) throw new IOException(info.getString("error"));
            Connection ready = new Connection(info);
            String choice = info.optString("language", "en");
            main.post(() -> {
                if (stopping) return;
                connection = ready;
                busy = false;
                setLanguage(choice);
            });
        } catch (Exception | LinkageError failure) {
            stopCore();
            main.post(() -> {
                if (stopping) return;
                started = false;
                stopPowerMonitors();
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
        stopPowerMonitors();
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
        stopPowerMonitors();
        if (started && !stopping) {
            stopping = true;
            connection = null;
            CORE.execute(this::stopCore);
        }
        super.onDestroy();
    }
}
