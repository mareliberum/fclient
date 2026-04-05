package com.iu3.rpo

interface TransactionEvent {
    fun enterPin(attempts: Int, amount: String): String
    fun transactionResult(result: Boolean)
}