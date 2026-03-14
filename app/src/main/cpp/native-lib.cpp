#include <jni.h>
#include <string>
#include <spdlog/spdlog.h>
#include <android/log.h>
#include <spdlog/sinks/android_sink.h>
#include <mbedtls/entropy.h>
#include <mbedtls/ctr_drbg.h>
#include <mbedtls/des.h>
#include <thread>


mbedtls_entropy_context entropy;
mbedtls_ctr_drbg_context ctr_drbg;
char *personalization = (char *)"fclient-sample-app";

#define LOG_INFO(...) __android_log_print(ANDROID_LOG_INFO, "fclient_ndk", __VA_ARGS__)

#define SLOG_INFO(...) android_logger->info( __VA_ARGS__ )
auto android_logger = spdlog::android_logger_mt("android", "fclient_ndk");

JavaVM* gJvm = nullptr;

JNIEXPORT jint JNICALL JNI_OnLoad (JavaVM* pjvm, void* /*reserved*/)
{
    gJvm = pjvm;
    return JNI_VERSION_1_6;
}

JNIEnv* getEnv (bool& detach)
{
    JNIEnv* env = nullptr;
    int status = gJvm->GetEnv ((void**)&env, JNI_VERSION_1_6);
    detach = false;
    if (status == JNI_EDETACHED)
    {
        status = gJvm->AttachCurrentThread (&env, nullptr);
        if (status < 0)
        {
            return nullptr;
        }
        detach = true;
    }
    return env;
}

void releaseEnv (bool detach, JNIEnv* /*env*/)
{
    if (detach && (gJvm != nullptr))
    {
        gJvm->DetachCurrentThread ();
    }
}

extern "C" JNIEXPORT jint JNICALL
Java_com_iu3_rpo_MainActivity_initRng(JNIEnv *env, jclass clazz) {
    mbedtls_entropy_init(&entropy);
    mbedtls_ctr_drbg_init(&ctr_drbg);

    return mbedtls_ctr_drbg_seed(&ctr_drbg, mbedtls_entropy_func, &entropy,
                                 (const unsigned char *) personalization,
                                 strlen(personalization));
}

extern "C" JNIEXPORT jbyteArray JNICALL
Java_com_iu3_rpo_MainActivity_randomBytes(JNIEnv *env, jclass , jint no) {
    uint8_t *buf = new uint8_t[no];
    mbedtls_ctr_drbg_random(&ctr_drbg, buf, no);
    jbyteArray rnd = env->NewByteArray(no);
    env->SetByteArrayRegion(rnd, 0, no, (jbyte *) buf);
    delete[] buf;
    return rnd;
}


extern "C" JNIEXPORT jbyteArray JNICALL
Java_com_iu3_rpo_MainActivity_encrypt(JNIEnv *env, jclass , jbyteArray key, jbyteArray data) {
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
Java_com_iu3_rpo_MainActivity_decrypt(JNIEnv *env, jclass , jbyteArray key, jbyteArray data) {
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

extern "C"
JNIEXPORT jboolean JNICALL
Java_com_iu3_rpo_MainActivity_transaction(JNIEnv *xenv, jobject xthiz, jbyteArray xtrd) {
    jobject thiz  = xenv->NewGlobalRef(xthiz);
    jbyteArray trd  = (jbyteArray)xenv->NewGlobalRef(xtrd);

    std::thread t([thiz, trd] {
        bool detach = false;
        JNIEnv *env = getEnv(detach);
        if (env == nullptr) {
            releaseEnv(detach, env);
            return;
        }

        jclass cls = env->GetObjectClass(thiz);
        jmethodID id = env->GetMethodID(cls, "enterPin", "(ILjava/lang/String;)Ljava/lang/String;");

        uint8_t* p = (uint8_t*)env->GetByteArrayElements (trd, nullptr);
        jsize sz = env->GetArrayLength (trd);
        if ((sz != 9) || (p[0] != 0x9F) || (p[1] != 0x02) || (p[2] != 0x06)) {
            env->ReleaseByteArrayElements(trd, (jbyte *)p, 0);
            env->DeleteGlobalRef(thiz);
            env->DeleteGlobalRef(trd);
            releaseEnv(detach, env);
            return;
        }

        char buf[13];
        for (int i = 0; i < 6; i++) {
            uint8_t n = *(p + 3 + i);
            buf[i*2] = ((n & 0xF0) >> 4) + '0';
            buf[i*2 + 1] = (n & 0x0F) + '0';
        }
        buf[12] = 0x00;
        jstring jamount = (jstring) env->NewStringUTF(buf);
        int ptc = 3;
        while (ptc > 0) {
            jstring pin = (jstring) env->CallObjectMethod(thiz, id, ptc, jamount);
            const char * utf = env->GetStringUTFChars(pin, nullptr);
            bool ok = (utf != nullptr) && (strcmp(utf, "1234") == 0);
            env->ReleaseStringUTFChars(pin, utf);
            if (ok) {
                break;
            }
            ptc--;
        }

        id = env->GetMethodID(cls, "transactionResult", "(Z)V");
        env->CallVoidMethod(thiz, id, ptc > 0);

        env->ReleaseByteArrayElements(trd, (jbyte *)p, 0);
        env->DeleteGlobalRef(thiz);
        env->DeleteGlobalRef(trd);
        releaseEnv(detach, env);
        return;
    });

    t.detach();
    return JNI_TRUE;
}
