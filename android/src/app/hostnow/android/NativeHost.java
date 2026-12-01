package app.hostnow.android;

final class NativeHost {
    static {
        System.loadLibrary("hostnow");
    }

    private NativeHost() {}

    static native String start(String dataDirectory, String samplePackage, String tunnelExecutable);
    static native String stop();
}
