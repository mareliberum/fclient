package com.iu3.rpo

import android.os.Bundle
import android.widget.Toast
import androidx.appcompat.app.AppCompatActivity
import com.iu3.rpo.databinding.ActivityMainBinding
import org.apache.commons.codec.binary.Hex

class MainActivity : AppCompatActivity() {

    private lateinit var binding: ActivityMainBinding

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        binding = ActivityMainBinding.inflate(layoutInflater)
        setContentView(binding.root)

        initRng()

        if (savedInstanceState == null) {
            openMainFragment()
        }
    }


    private fun openMainFragment() {
        supportFragmentManager
            .beginTransaction()
            .replace(R.id.container, MainFragment())
            .commit()
    }


    companion object {
        @JvmStatic
        external fun randomBytes(no: Int): ByteArray

        @JvmStatic
        external fun initRng(): Int

        @JvmStatic
        external fun encrypt(key: ByteArray, data: ByteArray): ByteArray

        @JvmStatic
        external fun decrypt(key: ByteArray, data: ByteArray): ByteArray

        // Used to load the 'rpo' library on application startup.
        init {
            System.loadLibrary("fclient")
        }
    }
}
