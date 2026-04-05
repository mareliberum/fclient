package com.iu3.rpo

import android.os.Bundle
import android.view.View
import android.widget.Button
import android.widget.TextView
import androidx.core.os.bundleOf
import androidx.fragment.app.Fragment
import java.text.DecimalFormat

class PinpadFragment : Fragment(R.layout.fragment_pinpad) {

    private lateinit var textViewPin: TextView
    private var pin = ""

    override fun onViewCreated(view: View, savedInstanceState: Bundle?) {
        super.onViewCreated(view, savedInstanceState)

        textViewPin = view.findViewById(R.id.txtPin)
        initAmountAndAttempts(view)
        initKeys(view)
        shuffleKeys(view)
        initClickListeners(view)
        updatePinIndicator()
    }

    private fun updatePinIndicator() {
        textViewPin.text = "●".repeat(pin.length) + "○".repeat(MAX_PIN_LENGTH - pin.length)
    }

    private val keyClickListener = View.OnClickListener { v ->
        val key = (v as Button).text.toString()
        if (pin.length < MAX_PIN_LENGTH) {
            pin += key
            updatePinIndicator()
        }
    }

    private fun shuffleKeys(view: View) {
        val keys = arrayOf(
            view.findViewById<Button>(R.id.btnKey0),
            view.findViewById<Button>(R.id.btnKey1),
            view.findViewById<Button>(R.id.btnKey2),
            view.findViewById<Button>(R.id.btnKey3),
            view.findViewById<Button>(R.id.btnKey4),
            view.findViewById<Button>(R.id.btnKey5),
            view.findViewById<Button>(R.id.btnKey6),
            view.findViewById<Button>(R.id.btnKey7),
            view.findViewById<Button>(R.id.btnKey8),
            view.findViewById<Button>(R.id.btnKey9)
        )

        val rnd = MainActivity.randomBytes(MAX_KEYS)

        for (i in 0 until MAX_KEYS) {
            val idx = (rnd[i].toInt() and 0xFF) % 10
            val txt = keys[idx].text
            keys[idx].text = keys[i].text
            keys[i].text = txt
        }
    }

    private fun initKeys(view: View) {
        val keys = listOf(
            view.findViewById<Button>(R.id.btnKey0),
            view.findViewById<Button>(R.id.btnKey1),
            view.findViewById<Button>(R.id.btnKey2),
            view.findViewById<Button>(R.id.btnKey3),
            view.findViewById<Button>(R.id.btnKey4),
            view.findViewById<Button>(R.id.btnKey5),
            view.findViewById<Button>(R.id.btnKey6),
            view.findViewById<Button>(R.id.btnKey7),
            view.findViewById<Button>(R.id.btnKey8),
            view.findViewById<Button>(R.id.btnKey9)
        )

        keys.forEachIndexed { index, button ->
            button.text = index.toString()
            button.setOnClickListener(keyClickListener)
        }
    }

    private fun initClickListeners(view: View) {
        view.findViewById<Button>(R.id.btnOK).setOnClickListener {
            parentFragmentManager.setFragmentResult(
                "pin_result",
                bundleOf("pin" to pin)
            )
            parentFragmentManager.popBackStack()
        }

        view.findViewById<Button>(R.id.btnReset).setOnClickListener {
            pin = ""
            updatePinIndicator()
        }

        val keys = listOf(
            R.id.btnKey0,
            R.id.btnKey1,
            R.id.btnKey2,
            R.id.btnKey3,
            R.id.btnKey4,
            R.id.btnKey5,
            R.id.btnKey6,
            R.id.btnKey7,
            R.id.btnKey8,
            R.id.btnKey9
        )
        keys.forEach {
            view.findViewById<Button>(it).setOnClickListener(keyClickListener)
        }
    }

    private fun initAmountAndAttempts(view: View) {
        val ta = view.findViewById<TextView>(R.id.txtAmount)
        val amt = arguments?.getString("amount") ?: "0"
        val f = amt.toLongOrNull() ?: 0L
        val df = DecimalFormat("#,###,###,##0.00")
        ta.text = df.format(f)

        val tp = view.findViewById<TextView>(R.id.txtPtc)
        val pts = arguments?.getInt("ptc") ?: 0
        if (pts in 1..2) {
            tp.visibility = View.VISIBLE
            tp.text = when (pts) {
                2 -> "Осталось две попытки"
                1 -> "Осталась одна попытка"
                else -> ""
            }
        } else {
            tp.visibility = View.GONE
        }
    }

    private companion object {
        private const val MAX_KEYS = 10
        private const val MAX_PIN_LENGTH = 4
    }
}
