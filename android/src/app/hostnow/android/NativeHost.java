package app.hostnow.android;

final class NativeHost {
    static {
        System.loadLibrary("hostnow");
    }

    private NativeHost() {}

    static native String start(String dataDirectory, String tunnelExecutable);
    static native void setLanIps(String addresses);
    static native int backgroundState();
    static native String stop();
}
