package com.iu3.rpo

import androidx.appcompat.app.AppCompatActivity
import android.os.Bundle
import android.widget.TextView
import androidx.compose.runtime.Composable
import com.iu3.rpo.databinding.ActivityMainBinding

class MainActivity : AppCompatActivity() {

    private lateinit var binding: ActivityMainBinding

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        binding = ActivityMainBinding.inflate(layoutInflater)
        setContentView(binding.root)

        initRng()
        val key: ByteArray = randomBytes(10)
        val data: ByteArray = randomBytes(10)
        val encryptedData = encrypt(key, data)
        val decryptedData = decrypt(key, encryptedData)

        // Example of a call to a native method
        binding.sampleText.text = stringFromJNI()
    }

    /**
     * A native method that is implemented by the 'rpo' native library,
     * which is packaged with this application.
     */
    external fun stringFromJNI(): String
    external fun initRng(): Int
    external fun randomBytes(no: Int): ByteArray
    external fun encrypt(key: ByteArray, data: ByteArray): ByteArray
    external fun decrypt(key: ByteArray, data: ByteArray): ByteArray


    companion object {
        // Used to load the 'rpo' library on application startup.
        init {
            System.loadLibrary("fclient")
        }
    }
}
