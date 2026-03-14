#include <jni.h>
#include <string>
#include <spdlog/spdlog.h>
#include <android/log.h>
#include <spdlog/sinks/android_sink.h>
#include <mbedtls/entropy.h>
#include <mbedtls/ctr_drbg.h>
#include <mbedtls/des.h>


mbedtls_entropy_context entropy;
mbedtls_ctr_drbg_context ctr_drbg;
char *personalization = "fclient-sample-app";

#define LOG_INFO(...) __android_log_print(ANDROID_LOG_INFO, "fclient_ndk", __VA_ARGS__)

#define SLOG_INFO(...) android_logger->info( __VA_ARGS__ )
auto android_logger = spdlog::android_logger_mt("android", "fclient_ndk");
extern "C" JNIEXPORT jstring JNICALL
Java_com_iu3_rpo_MainActivity_stringFromJNI(
        JNIEnv *env,
        jobject /* this */) {
    std::string hello = "Hello from C++";

    LOG_INFO("Hello from c++ %d", 2023);
    SLOG_INFO("Hello from spdlog {0}", 2023);

    return env->NewStringUTF(hello.c_str());
}

extern "C" JNIEXPORT jint JNICALL
Java_com_iu3_rpo_MainActivity_initRng(JNIEnv *env, jobject clazz) {
    mbedtls_entropy_init(&entropy);
    mbedtls_ctr_drbg_init(&ctr_drbg);

    return mbedtls_ctr_drbg_seed(&ctr_drbg, mbedtls_entropy_func, &entropy,
                                 (const unsigned char *) personalization,
                                 strlen(personalization));
}

extern "C" JNIEXPORT jbyteArray JNICALL
Java_com_iu3_rpo_MainActivity_randomBytes(JNIEnv *env, jobject, jint no) {
    uint8_t *buf = new uint8_t[no];
    mbedtls_ctr_drbg_random(&ctr_drbg, buf, no);
    jbyteArray rnd = env->NewByteArray(no);
    env->SetByteArrayRegion(rnd, 0, no, (jbyte *) buf);
    delete[] buf;
    return rnd;
}


extern "C" JNIEXPORT jbyteArray JNICALL
Java_com_iu3_rpo_MainActivity_encrypt(JNIEnv *env, jobject , jbyteArray key, jbyteArray data) {
    jsize keyLength = env->GetArrayLength(key);
    jsize dataLength = env->GetArrayLength(data);
    if ((keyLength != 16) || (dataLength <= 0)) {
        return env->NewByteArray(0);
    }
    mbedtls_des3_context mbedtlsDes3Context;
    mbedtls_des3_init(&mbedtlsDes3Context);

    jbyte *pkey = env->GetByteArrayElements(key, 0);
    jbyte *pdata = env->GetByteArrayElements(data, 0);

    // Паддинг PKCS#5
    int padding = 8 - (dataLength % 8);
    int size = dataLength + padding;

    uint8_t *buffer = new uint8_t[size];

    std::copy(pdata, pdata + dataLength, buffer);

    for (int i = 0; i < padding; ++i) {
        buffer[dataLength + i] = padding;
    }

    mbedtls_des3_set2key_enc(&mbedtlsDes3Context, (uint8_t *) pkey);

    int blocksCount = size / 8;
    for (int i = 0; i < blocksCount; ++i) {
        mbedtls_des3_crypt_ecb(&mbedtlsDes3Context, buffer + i * 8, buffer + i * 8);
    }

    jbyteArray resultingData = env->NewByteArray(size);
    env->SetByteArrayRegion(resultingData, 0, size, (jbyte *) buffer);

    delete[] buffer;
    env->ReleaseByteArrayElements(key, pkey, 0);
    env->ReleaseByteArrayElements(data, pdata, 0);

    return resultingData;
}


extern "C" JNIEXPORT jbyteArray JNICALL
Java_com_iu3_rpo_MainActivity_decrypt(JNIEnv *env, jobject, jbyteArray key, jbyteArray data) {
    jsize keyLength = env->GetArrayLength(key);
    jsize dataLength = env->GetArrayLength(data);
    if ((keyLength != 16) || (dataLength <= 0) || ((dataLength % 8) != 0)) {
        return env->NewByteArray(0);
    }
    mbedtls_des3_context mbedtlsDes3Context;
    mbedtls_des3_init(&mbedtlsDes3Context);

    jbyte *pkey = env->GetByteArrayElements(key, 0);
    jbyte *pdata = env->GetByteArrayElements(data, 0);

    uint8_t *buffer = new uint8_t[dataLength];
    std::copy(pdata, pdata + dataLength, buffer);

    mbedtls_des3_set2key_dec(&mbedtlsDes3Context, (uint8_t *) pkey);

    int blocksCount = dataLength / 8;
    for (int i = 0; i < blocksCount; i++) {
        mbedtls_des3_crypt_ecb(&mbedtlsDes3Context, buffer + i * 8, buffer + i * 8);
    }

    int padding = buffer[dataLength-1];
    int size = dataLength - padding;

    jbyteArray resultingData = env->NewByteArray(size);
    env->SetByteArrayRegion(resultingData, 0, size, (jbyte *) buffer);

    delete[] buffer;
    env->ReleaseByteArrayElements(key, pkey, 0);
    env->ReleaseByteArrayElements(data, pdata, 0);

    return resultingData;
}
