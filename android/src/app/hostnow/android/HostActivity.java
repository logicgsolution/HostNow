package app.hostnow.android;

import android.Manifest;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.BroadcastReceiver;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ShortcutInfo;
import android.content.pm.ShortcutManager;
import android.graphics.drawable.Icon;
import android.content.IntentFilter;
import android.content.ServiceConnection;
import android.graphics.Color;
import android.graphics.Insets;
import android.net.ConnectivityManager;
import android.net.Network;
import android.net.NetworkCapabilities;
import android.net.Uri;
import android.os.BatteryManager;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.view.Gravity;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowManager;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;
import android.window.OnBackInvokedCallback;
import android.window.OnBackInvokedDispatcher;

import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.Proxy;
import java.net.URL;
import java.util.Collections;
import java.util.List;
import java.util.regex.Pattern;

public final class HostActivity extends Activity {
    private static final int PICK_PACKAGE = 1;
    private static final int SAVE_EXPORT = 2;
    private static final int ENABLE_NOTIFICATIONS = 3;
    private static final Pattern DOWNLOAD_PATH = Pattern.compile("/api/admin/download/[0-9a-f]{32}");
    private static final Pattern APP_FILE = Pattern.compile("[a-z0-9_-]{1,96}\\.(hnapp|hnbak)");
    private static final Pattern EXPORT_PATH = Pattern.compile("/api/admin/data/[a-z0-9_-]+/[a-z0-9_-]+/export");
    private final Handler main = new Handler(Looper.getMainLooper());
    private WebView web;
    private String pendingSelection;
    private static final String SELECT_APP = "app.hostnow.android.SELECT_APP";

    private void readSelection(Intent intent) {
        if (!SELECT_APP.equals(intent.getAction())) return;
        String id = intent.getStringExtra("site");
        intent.removeExtra("site");
        if (id != null && id.matches("[a-z0-9][a-z0-9_-]{0,63}")) pendingSelection = id;
    }

    @Override protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        readSelection(intent);
        deliverSelection();
    }

    private void deliverSelection() {
        if (pendingSelection == null || web == null || web.getUrl() == null
                || !admin(Uri.parse(web.getUrl()), rendered)) return;
        final String id = pendingSelection;
        web.evaluateJavascript("typeof window.hostNowShortcut === 'function' && window.hostNowShortcut('" + id + "')",
                value -> { if ("true".equals(value) && id.equals(pendingSelection)) pendingSelection = null; });
    }

    private void pinShortcut(String id, String label) {
        if (id == null || !id.matches("[a-z0-9][a-z0-9_-]{0,63}")) return;
        ShortcutManager manager = getSystemService(ShortcutManager.class);
        if (label == null || label.trim().isEmpty()) label = id;
        try {
            if (manager != null && manager.isRequestPinShortcutSupported()) {
                Intent open = new Intent(this, HostActivity.class).setAction(SELECT_APP)
                        .putExtra("site", id).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP);
                ShortcutInfo shortcut = new ShortcutInfo.Builder(this, "hostnow." + id)
                        .setShortLabel(label.substring(0, Math.min(32, label.length())))
                        .setIcon(Icon.createWithResource(this, R.drawable.ic_hostnow))
                        .setIntent(open).build();
                if (manager.requestPinShortcut(shortcut, null)) return;
            }
        } catch (RuntimeException ignored) {
            // Some launchers decline requests from a background activity.
        }
        Toast.makeText(this, text("Home screen shortcuts unavailable", "เครื่องนี้เพิ่มทางลัดไม่ได้"), Toast.LENGTH_SHORT).show();
    }
    private LinearLayout messagePanel;
    private TextView status;
    private Button retry;
    private HostService service;
    private HostService.Connection rendered;
    private ValueCallback<Uri[]> fileSelection;
    private Uri exportSource;
    private OnBackInvokedCallback backCallback;
    private boolean bound;
    private boolean launchHost;
    private int batteryPct = -1;
    private boolean batteryCharging;
    private String networkType = "unknown";
    private boolean internetValidated;
    private boolean batteryRegistered;
    private ConnectivityManager.NetworkCallback networkCallback;

    private final BroadcastReceiver batteryReceiver = new BroadcastReceiver() {
        @Override public void onReceive(Context context, Intent intent) {
            if (intent == null) return;
            int level = intent.getIntExtra(BatteryManager.EXTRA_LEVEL, -1);
            int scale = intent.getIntExtra(BatteryManager.EXTRA_SCALE, 100);
            int statusExtra = intent.getIntExtra(BatteryManager.EXTRA_STATUS, -1);
            if (level >= 0 && scale > 0) {
                batteryPct = Math.round((level * 100f) / scale);
            }
            batteryCharging = statusExtra == BatteryManager.BATTERY_STATUS_CHARGING
                    || statusExtra == BatteryManager.BATTERY_STATUS_FULL;
            pushDeviceStatus();
        }
    };

    private final ServiceConnection binding = new ServiceConnection() {
        @Override public void onServiceConnected(ComponentName name, IBinder binder) {
            service = ((HostService.LocalBinder) binder).service();
            refresh();
        }

        @Override public void onServiceDisconnected(ComponentName name) {
            service = null;
            rendered = null;
            showMessage(text("Lost contact with HostNow. Reopen to check recovery.",
                    "ติดต่อ HostNow ไม่ได้ เปิดอีกครั้งเพื่อตรวจรอบที่กู้ได้"), true);
        }
    };

    private final Runnable update = new Runnable() {
        @Override public void run() {
            refresh();
            main.postDelayed(this, 400);
        }
    };

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        if (state == null) readSelection(getIntent());
        launchHost = state == null;
        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(0xff0c111c);
        if (Build.VERSION.SDK_INT >= 30) {
            getWindow().setDecorFitsSystemWindows(false);
            root.setOnApplyWindowInsetsListener((view, insets) -> {
                Insets bars = insets.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
                int bottom = Math.max(bars.bottom, insets.getInsets(WindowInsets.Type.ime()).bottom);
                view.setPadding(bars.left, bars.top, bars.right, bottom);
                return WindowInsets.CONSUMED;
            });
        }
        installDashboard(root);

        messagePanel = new LinearLayout(this);
        messagePanel.setOrientation(LinearLayout.VERTICAL);
        messagePanel.setGravity(Gravity.CENTER);
        messagePanel.setPadding(dp(24), dp(24), dp(24), dp(24));
        status = new TextView(this);
        status.setGravity(Gravity.CENTER);
        status.setTextColor(Color.WHITE);
        status.setTextSize(16);
        retry = new Button(this);
        retry.setText(text("Open HostNow", "เปิด HostNow"));
        retry.setOnClickListener(view -> {
            if (service != null && service.connection() != null) {
                rendered = null;
                refresh();
            } else {
                startHost();
            }
        });
        messagePanel.setBackgroundColor(0xff0c111c);
        ImageView mark = new ImageView(this);
        mark.setImageResource(R.drawable.ic_hostnow);
        messagePanel.addView(mark, new LinearLayout.LayoutParams(dp(64), dp(64)));
        status.setPadding(0, dp(14), 0, dp(14));
        messagePanel.addView(status);
        messagePanel.addView(retry);
        root.addView(messagePanel, new FrameLayout.LayoutParams(-1, -1));
        showMessage(text("Opening HostNow…", "กำลังเปิด HostNow…"), false);
        setContentView(root);
        if (Build.VERSION.SDK_INT >= 33) {
            backCallback = this::handleBack;
            getOnBackInvokedDispatcher().registerOnBackInvokedCallback(OnBackInvokedDispatcher.PRIORITY_DEFAULT, backCallback);
        }
    }

    private void installDashboard(FrameLayout root) {
        web = new WebView(this);
        web.setBackgroundColor(0xff0c111c);
        web.getSettings().setJavaScriptEnabled(true);
        web.getSettings().setDomStorageEnabled(true);
        web.getSettings().setAllowFileAccess(false);
        web.getSettings().setAllowFileAccessFromFileURLs(false);
        web.getSettings().setAllowUniversalAccessFromFileURLs(false);
        web.setWebViewClient(new DashboardClient());
        web.setWebChromeClient(new PackagePicker());
        root.addView(web, 0, new FrameLayout.LayoutParams(-1, -1));
    }

    @Override public void onStart() {
        super.onStart();
        if (launchHost) {
            launchHost = false;
            startHost();
        }
        bound = bindService(new Intent(this, HostService.class), binding, BIND_AUTO_CREATE);
        if (!batteryRegistered) {
            Intent sticky = registerReceiver(batteryReceiver, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
            if (sticky != null) batteryReceiver.onReceive(this, sticky);
            batteryRegistered = true;
        }
        registerNetworkMonitor();
        main.post(update);
    }

    @Override public void onStop() {
        main.removeCallbacks(update);
        if (batteryRegistered) {
            unregisterReceiver(batteryReceiver);
            batteryRegistered = false;
        }
        unregisterNetworkMonitor();
        if (bound) unbindService(binding);
        bound = false;
        service = null;
        super.onStop();
    }

    private void registerNetworkMonitor() {
        ConnectivityManager cm = getSystemService(ConnectivityManager.class);
        if (cm == null || networkCallback != null) return;
        updateNetworkType(cm);
        networkCallback = new ConnectivityManager.NetworkCallback() {
            @Override public void onAvailable(Network network) { main.post(() -> { updateNetworkType(cm); pushDeviceStatus(); }); }
            @Override public void onCapabilitiesChanged(Network network, NetworkCapabilities caps) { main.post(() -> { updateNetworkType(cm); pushDeviceStatus(); }); }
            @Override public void onLost(Network network) { main.post(() -> { updateNetworkType(cm); pushDeviceStatus(); }); }
        };
        try {
            cm.registerDefaultNetworkCallback(networkCallback);
        } catch (RuntimeException ignored) {
            networkCallback = null;
        }
    }

    private void unregisterNetworkMonitor() {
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
            internetValidated = false;
            networkType = "unknown";
            return;
        }
        internetValidated = caps != null && caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED);
        if (caps == null) {
            networkType = "none";
        } else if (caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) || caps.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET)) {
            networkType = "wifi";
        } else if (caps.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR)) {
            networkType = "cellular";
        } else {
            networkType = "other";
        }
    }

    private void pushDeviceStatus() {
        if (rendered == null || web == null || !web.isShown()) return;
        android.os.PowerManager power = getSystemService(android.os.PowerManager.class);
        boolean saver = power != null && power.isPowerSaveMode();
        String js = "window.hostNowDeviceStatus && window.hostNowDeviceStatus("
                + batteryPct + "," + batteryCharging + ",'" + networkType + "'," + internetValidated + "," + saver + ")";
        web.evaluateJavascript(js, null);
    }

    private void setKeepScreenOn(boolean enable) {
        if (enable) {
            getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        } else {
            getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        }
    }

    @Override public void onDestroy() {
        if (Build.VERSION.SDK_INT >= 33) {
            getOnBackInvokedDispatcher().unregisterOnBackInvokedCallback(backCallback);
        }
        if (fileSelection != null) fileSelection.onReceiveValue(null);
        ((FrameLayout) web.getParent()).removeView(web);
        web.destroy();
        super.onDestroy();
    }

    @Override public void onBackPressed() {
        handleBack();
    }

    private void handleBack() {
        if (rendered == null || !web.isShown()) {
            moveTaskToBack(true);
            return;
        }
        web.evaluateJavascript("Boolean(window.hostNowAndroidBack && window.hostNowAndroidBack())", handled -> {
            if (!"true".equals(handled)) moveTaskToBack(true);
        });
    }

    private int dp(int value) {
        return Math.round(value * getResources().getDisplayMetrics().density);
    }

    private void startHost() {
        showMessage(text("Opening HostNow…", "กำลังเปิด HostNow…"), false);
        try {
            startForegroundService(new Intent(this, HostService.class));
        } catch (IllegalStateException | SecurityException unavailable) {
            showMessage(text("Keep HostNow on screen and try again.",
                    "เปิดหน้าต่าง HostNow ค้างไว้ แล้วลองอีกครั้ง"), true);
        }
    }

    private void refresh() {
        if (service == null) return;
        HostService.Connection connection = service.connection();
        if (connection == null) {
            if (rendered != null) {
                rendered = null;
                web.loadUrl("about:blank");
                web.clearHistory();
            }
            String error = service.error();
            boolean busy = service.busy();
            showMessage(error != null ? error : (busy ? text("Preparing HostNow…", "กำลังเตรียม HostNow…") :
                    text("HostNow is stopped", "ปิด HostNow แล้ว")), !busy);
        } else if (connection != rendered) {
            rendered = connection;
            showMessage(text("Loading your apps…", "กำลังโหลดแอปในเครื่อง…"), false);
            web.setVisibility(View.VISIBLE);
            web.loadUrl(connection.url + "/", Collections.singletonMap("X-HostNow-App-Key", connection.appKey));
        }
    }

    private void showMessage(String message, boolean canRetry) {
        web.setVisibility(View.GONE);
        status.setText(message);
        retry.setText(text("Open HostNow", "เปิด HostNow"));
        retry.setVisibility(canRetry ? View.VISIBLE : View.GONE);
        messagePanel.setVisibility(View.VISIBLE);
    }

    private String text(String english, String thai) {
        return service == null ? english : service.text(english, thai);
    }

    private static boolean loopback(Uri uri) {
        return "http".equals(uri.getScheme()) && "127.0.0.1".equals(uri.getHost())
                && uri.getUserInfo() == null && uri.getPort() > 0;
    }

    private static boolean admin(Uri uri, HostService.Connection connection) {
        return connection != null && loopback(uri) && connection.url.equals("http://" + uri.getEncodedAuthority());
    }

    private final class DashboardClient extends WebViewClient {
        @Override public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
            Uri uri = request.getUrl();
            if (!request.isForMainFrame()) return !loopback(uri);
            if (admin(uri, rendered)) {
                if ("GET".equals(request.getMethod())) {
                    if (EXPORT_PATH.matcher(uri.getEncodedPath()).matches() || DOWNLOAD_PATH.matcher(uri.getEncodedPath()).matches()) {
                        chooseExport(uri);
                    } else if ("/_android/language".equals(uri.getEncodedPath()) && service != null) {
                        service.setLanguage(uri.getQueryParameter("lang"));
                    } else if ("/_android/keep-screen-on".equals(uri.getEncodedPath())) {
                        setKeepScreenOn("1".equals(uri.getQueryParameter("on")));
                    } else if (request.hasGesture() && "/_android/shortcut".equals(uri.getEncodedPath())) {
                        pinShortcut(uri.getQueryParameter("site"), uri.getQueryParameter("name"));
                    } else if (request.hasGesture() && "/_android/print-shop".equals(uri.getEncodedPath())) {
                        android.print.PrintManager manager = (android.print.PrintManager) getSystemService(PRINT_SERVICE);
                        if (manager != null) {
                            manager.print("HostNow Cafe", view.createPrintDocumentAdapter("HostNow Cafe"), null);
                        } else {
                            Toast.makeText(HostActivity.this, text("Printing unavailable", "ไม่พบระบบพิมพ์"), Toast.LENGTH_SHORT).show();
                        }
                    } else if (request.hasGesture() && "/_android/share".equals(uri.getEncodedPath())) {
                        shareJoinLink(uri.getQueryParameter("url"));
                    } else if (request.hasGesture() && "/_android/open-external".equals(uri.getEncodedPath())) {
                        openExternalSupport(uri.getQueryParameter("target"));
                    }
                }
                return true;
            }
            if (request.hasGesture() && loopback(uri) && "/join".equals(uri.getPath())) {
                try {
                    startActivity(new Intent(Intent.ACTION_VIEW, uri));
                } catch (ActivityNotFoundException failure) {
                    Toast.makeText(HostActivity.this, text("No browser available", "ไม่พบเบราว์เซอร์"), Toast.LENGTH_SHORT).show();
                }
            }
            return true;
        }

        @Override public boolean onRenderProcessGone(WebView view, android.webkit.RenderProcessGoneDetail detail) {
            if (view != web || isDestroyed()) return true;
            // A dead renderer cannot be reused. The independent foreground
            // service owns the run. Retry only the UI, never restart the run.
            FrameLayout parent = (FrameLayout) view.getParent();
            fileSelection = null;
            parent.removeView(view);
            view.destroy();
            installDashboard(parent);
            showMessage(text("Dashboard interrupted. Reopen it to check your current round.",
                    "หน้าควบคุมหยุดทำงาน เปิดอีกครั้งเพื่อตรวจรอบปัจจุบัน"), true);
            return true;
        }

        @Override public void onReceivedError(WebView view, WebResourceRequest request, WebResourceError error) {
            if (request.isForMainFrame() && admin(request.getUrl(), rendered)) {
                showMessage(text("Could not open the HostNow dashboard", "เปิดแดชบอร์ด HostNow ไม่สำเร็จ"), true);
            }
        }

        @Override public void onReceivedHttpError(WebView view, WebResourceRequest request, WebResourceResponse response) {
            if (request.isForMainFrame() && admin(request.getUrl(), rendered)) {
                showMessage(text("Could not open the HostNow dashboard", "เปิดแดชบอร์ด HostNow ไม่สำเร็จ"), true);
            }
        }

        @Override public void onPageCommitVisible(WebView view, String url) {
            if (web.isShown() && admin(Uri.parse(url), rendered)) messagePanel.setVisibility(View.GONE);
        }

        @Override public void onPageFinished(WebView view, String url) {
            if (admin(Uri.parse(url), rendered)) deliverSelection();
            if (web.isShown() && admin(Uri.parse(url), rendered)) messagePanel.setVisibility(View.GONE);
            pushDeviceStatus();
            if (Build.VERSION.SDK_INT >= 33 && web.isShown() && admin(Uri.parse(url), rendered)
                    && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != android.content.pm.PackageManager.PERMISSION_GRANTED
                    && !getPreferences(MODE_PRIVATE).getBoolean("notification_requested", false)) {
                getPreferences(MODE_PRIVATE).edit().putBoolean("notification_requested", true).apply();
                requestPermissions(new String[]{ Manifest.permission.POST_NOTIFICATIONS }, ENABLE_NOTIFICATIONS);
            }
        }
    }

    private void shareJoinLink(String link) {
        if (link == null) return;
        Uri room = Uri.parse(link);
        if (room.getHost() == null || room.getUserInfo() != null || !"/join".equals(room.getPath())
                || room.getQueryParameter("t") == null) return;
        boolean lan = "http".equals(room.getScheme()) && room.getPort() > 0;
        boolean cloudflare = "https".equals(room.getScheme()) && room.getHost().endsWith(".trycloudflare.com");
        if (!lan && !cloudflare) return;
        Intent send = new Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, link);
        startActivity(Intent.createChooser(send, text("Share join link", "แชร์ลิงก์เข้าร่วม")));
    }

    private void openExternalSupport(String target) {
        String url = null;
        if ("youtube".equals(target)) {
            url = "https://www.youtube.com/@LogicGsolution";
        } else if ("github".equals(target)) {
            url = "https://github.com/logicgsolution/HostNow";
        }
        if (url == null) return;
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url)));
        } catch (ActivityNotFoundException failure) {
            Toast.makeText(HostActivity.this, text("No browser available", "ไม่พบเบราว์เซอร์"), Toast.LENGTH_SHORT).show();
        }
    }

    private final class PackagePicker extends WebChromeClient {
        @Override public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> result, FileChooserParams params) {
            if (!admin(Uri.parse(view.getUrl()), rendered) || fileSelection != null) {
                result.onReceiveValue(null);
                return true;
            }
            Intent picker = new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*");
            for (String type : params.getAcceptTypes()) {
                if (type != null && type.startsWith("image/")) {
                    picker.setType("image/*").putExtra(Intent.EXTRA_MIME_TYPES, new String[]{"image/png","image/jpeg"});
                    break;
                }
            }
            try {
                startActivityForResult(picker, PICK_PACKAGE);
                fileSelection = result;
            } catch (ActivityNotFoundException failure) {
                result.onReceiveValue(null);
            }
            return true;
        }
    }

    private void chooseExport(Uri source) {
        if (exportSource != null) return;
        String name, mime;
        if (DOWNLOAD_PATH.matcher(source.getEncodedPath()).matches()) {
            name = source.getQueryParameter("name");
            if (name == null || !APP_FILE.matcher(name).matches()) return;
            mime = "application/octet-stream";
        } else {
            String format = source.getQueryParameter("format");
            if (!"csv".equals(format) && !"json".equals(format)) return;
            List<String> parts = source.getPathSegments();
            name = parts.get(3) + "-" + parts.get(4) + "." + format;
            mime = "csv".equals(format) ? "text/csv" : "application/json";
        }
        Intent document = new Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE)
                .setType(mime).putExtra(Intent.EXTRA_TITLE, name);
        try {
            startActivityForResult(document, SAVE_EXPORT);
            exportSource = source;
        } catch (ActivityNotFoundException failure) {
            Toast.makeText(this, text("No file picker available", "ไม่พบตัวจัดการไฟล์"), Toast.LENGTH_SHORT).show();
        }
    }

    @Override protected void onActivityResult(int request, int result, Intent data) {
        super.onActivityResult(request, result, data);
        if (request == PICK_PACKAGE && fileSelection != null) {
            fileSelection.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(result, data));
            fileSelection = null;
        } else if (request == SAVE_EXPORT) {
            Uri source = exportSource;
            exportSource = null;
            if (result == RESULT_OK && data != null && data.getData() != null && source != null && admin(source, rendered)) {
                saveExport(source, rendered.systemToken, data.getData());
            } else if (source != null && admin(source, rendered) && DOWNLOAD_PATH.matcher(source.getEncodedPath()).matches()) {
                saveExport(source, rendered.systemToken, null);
            }
        }
    }

    private void saveExport(Uri source, String token, Uri destination) {
        Context app = getApplicationContext();
        String success = text("File saved", "บันทึกไฟล์แล้ว");
        String failed = text("Could not save the file", "บันทึกไฟล์ไม่สำเร็จ");
        new Thread(() -> {
            String message = success;
            HttpURLConnection request = null;
            try {
                request = (HttpURLConnection) new URL(source.toString()).openConnection(Proxy.NO_PROXY);
                request.setInstanceFollowRedirects(false);
                request.setConnectTimeout(5000);
                request.setReadTimeout(90000);
                request.setRequestProperty("X-HostNow-System-Token", token);
                if (destination == null) {
                    request.setRequestMethod("DELETE");
                    request.getResponseCode();
                    return;
                }
                if (request.getResponseCode() != 200) throw new IOException("Export request failed");
                try (InputStream data = request.getInputStream();
                     OutputStream file = app.getContentResolver().openOutputStream(destination, "wt")) {
                    if (file == null) throw new IOException("Export file unavailable");
                    byte[] buffer = new byte[16 * 1024];
                    long received = 0, expected = request.getContentLengthLong();
                    for (int read; (read = data.read(buffer)) != -1;) {
                        file.write(buffer, 0, read);
                        received += read;
                    }
                    if (expected >= 0 && received != expected) throw new IOException("Incomplete download");
                }
            } catch (IOException | SecurityException failure) {
                message = failed;
            } finally {
                if (request != null) request.disconnect();
            }
            if (destination == null) return;
            String result = message;
            main.post(() -> Toast.makeText(app, result, Toast.LENGTH_SHORT).show());
        }, "HostNow export").start();
    }
}
