package com.iu3.rpo

import android.os.Bundle
import androidx.appcompat.app.AppCompatActivity
import com.iu3.rpo.databinding.ActivityMainBinding

class MainActivity : AppCompatActivity(), TransactionEvent {

    private lateinit var binding: ActivityMainBinding

    @Volatile
    private var pin: String = ""

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        binding = ActivityMainBinding.inflate(layoutInflater)
        setContentView(binding.root)

        initRng()

        supportFragmentManager.setFragmentResultListener(
            "pin_result",
            this
        ) { _, bundle ->
            pin = bundle.getString("pin").orEmpty()
            synchronized(this) {
                (this as java.lang.Object).notifyAll()
            }
        }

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


    external fun transaction(trd: ByteArray): Boolean

    override fun enterPin(attempts: Int, amount: String): String {
        pin = ""
        runOnUiThread {
            val fragment = PinpadFragment().apply {
                arguments = android.os.Bundle().apply {
                    putInt("ptc", attempts)
                    putString("amount", amount)
                }
            }
            supportFragmentManager
                .beginTransaction()
                .replace(R.id.container, fragment)
                .addToBackStack(null)
                .commit()
        }

        synchronized(this) {
            try {
                (this as java.lang.Object).wait()
            } catch (_: InterruptedException) {
            }
        }
        return pin
    }

    override fun transactionResult(result: Boolean) {
        runOnUiThread {
            android.widget.Toast.makeText(
                this,
                if (result) "ok" else "failed",
                android.widget.Toast.LENGTH_SHORT
            ).show()
        }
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
