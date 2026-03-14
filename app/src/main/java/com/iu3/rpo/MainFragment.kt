package com.iu3.rpo

import android.os.Bundle
import android.view.View
import android.widget.Button
import android.widget.Toast
import androidx.fragment.app.Fragment
import com.iu3.rpo.MainActivity.Companion.decrypt
import com.iu3.rpo.MainActivity.Companion.encrypt
import org.apache.commons.codec.binary.Hex

class MainFragment : Fragment(R.layout.fragment_main) {

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        val btn = view.findViewById<Button>(R.id.sample_button)

        btn.setOnClickListener {
            val trd = stringToHex("9F0206000000000100") ?: return@setOnClickListener
            (requireActivity() as MainActivity).transaction(trd)
        }
    }

    private fun getDecryptedText(): String {
        val key = stringToHex("0123456789ABCDEF0123456789ABCDE0") ?: return ""
        val data = stringToHex("000000000000000102") ?: return ""

        val enc = encrypt(key, data)
        val dec = decrypt(key, enc)

        return Hex.encodeHexString(dec)
    }

    private fun stringToHex(s: String): ByteArray? =
        runCatching { Hex.decodeHex(s.toCharArray()) }.getOrNull()
}