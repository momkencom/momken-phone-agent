package com.momken.phoneagent

import android.app.Application
import android.content.Context
import android.util.Log
import java.io.File
import java.io.PrintWriter
import java.io.StringWriter

internal object CrashDiagnostics {
    private const val TAG = "MomkenCrash"
    private const val FILE_NAME = "last-crash-report.txt"
    private const val MAX_CHARS = 48_000

    fun install(application: Application) {
        val previous = Thread.getDefaultUncaughtExceptionHandler()
        Thread.setDefaultUncaughtExceptionHandler { thread, error ->
            runCatching { write(application.filesDir, thread.name, error) }
            previous?.uncaughtException(thread, error)
        }
        record(application, "Application started; crash diagnostics active")
    }

    fun record(context: Context, event: String) {
        runCatching {
            val file = File(context.filesDir, "screen-capture-diagnostics.txt")
            file.appendText("${System.currentTimeMillis()} $event\n")
            if (file.length() > MAX_CHARS) {
                val tail = file.readText().takeLast(MAX_CHARS / 2)
                file.writeText(tail)
            }
        }.onFailure { Log.w(TAG, "Could not persist diagnostic event", it) }
    }

    fun readLastCrash(context: Context): String? =
        File(context.filesDir, FILE_NAME).takeIf { it.isFile }?.readText()?.takeLast(MAX_CHARS)

    fun readEvents(context: Context): String =
        File(context.filesDir, "screen-capture-diagnostics.txt").takeIf { it.isFile }?.readText()?.takeLast(MAX_CHARS).orEmpty()

    private fun write(directory: File, threadName: String, error: Throwable) {
        val stack = StringWriter().also { error.printStackTrace(PrintWriter(it)) }.toString()
        File(directory, FILE_NAME).writeText(
            "Momken Phone Agent uncaught exception\nThread: $threadName\nTime: ${System.currentTimeMillis()}\n\n$stack"
        )
    }
}

class PhoneAgentApplication : Application() {
    override fun onCreate() {
        super.onCreate()
        CrashDiagnostics.install(this)
    }
}
