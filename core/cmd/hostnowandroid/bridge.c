//go:build android && cgo

#include <jni.h>
#include <stdlib.h>

extern char *StartHostNowAndroid(char *, char *);
extern char *StopHostNowAndroid(void);

JNIEXPORT jstring JNICALL
Java_app_hostnow_android_NativeHost_start(JNIEnv *env, jclass type, jstring data, jstring cloudflared) {
    const char *data_utf = (*env)->GetStringUTFChars(env, data, NULL);
    if (!data_utf) {
        return NULL;
    }
    const char *cloudflared_utf = (*env)->GetStringUTFChars(env, cloudflared, NULL);
    if (!cloudflared_utf) {
        (*env)->ReleaseStringUTFChars(env, data, data_utf);
        return NULL;
    }
    char *result = StartHostNowAndroid((char *)data_utf, (char *)cloudflared_utf);
    (*env)->ReleaseStringUTFChars(env, cloudflared, cloudflared_utf);
    (*env)->ReleaseStringUTFChars(env, data, data_utf);
    jstring message = (*env)->NewStringUTF(env, result);
    free(result);
    return message;
}

JNIEXPORT jstring JNICALL
Java_app_hostnow_android_NativeHost_stop(JNIEnv *env, jclass type) {
    char *result = StopHostNowAndroid();
    jstring message = (*env)->NewStringUTF(env, result);
    free(result);
    return message;
}

extern void SetHostNowLAN(char *);

JNIEXPORT void JNICALL
Java_app_hostnow_android_NativeHost_setLanIps(JNIEnv *env, jclass type, jstring addresses) {
    const char *ips = (*env)->GetStringUTFChars(env, addresses, NULL);
    if (!ips) return;
    SetHostNowLAN((char *)ips);
    (*env)->ReleaseStringUTFChars(env, addresses, ips);
}

extern int HostNowBackgroundState(void);

JNIEXPORT jint JNICALL
Java_app_hostnow_android_NativeHost_backgroundState(JNIEnv *env, jclass type) {
    return HostNowBackgroundState();
}
