package com.momken.phoneagent.agent

internal data class ScreenCaptureProfile(
    val mode: Mode,
    val maxWidth: Int,
    val maxHeight: Int,
    val jpegQuality: Int,
    val maxFps: Int = 30
) {
    enum class Mode { AUTO, HD, SMOOTH }

    fun dimensions(sourceWidth: Int, sourceHeight: Int): Pair<Int, Int> {
        require(sourceWidth > 0 && sourceHeight > 0)
        val portrait = sourceHeight > sourceWidth
        val widthLimit = if (portrait) minOf(maxWidth, maxHeight) else maxOf(maxWidth, maxHeight)
        val heightLimit = if (portrait) maxOf(maxWidth, maxHeight) else minOf(maxWidth, maxHeight)
        val scale = minOf(1f, widthLimit.toFloat() / sourceWidth, heightLimit.toFloat() / sourceHeight)
        val width = ((sourceWidth * scale).toInt() / 2 * 2).coerceAtLeast(2)
        val height = ((sourceHeight * scale).toInt() / 2 * 2).coerceAtLeast(2)
        return width to height
    }

    fun shouldCapture(nowNanos: Long, lastFrameNanos: Long): Boolean =
        lastFrameNanos <= 0L || nowNanos - lastFrameNanos >= 1_000_000_000L / maxFps

    companion object {
        fun from(value: String?): ScreenCaptureProfile = when (value?.lowercase()) {
            "hd" -> ScreenCaptureProfile(Mode.HD, 1280, 720, 78, 10)
            "smooth" -> ScreenCaptureProfile(Mode.SMOOTH, 640, 360, 58, 15)
            else -> ScreenCaptureProfile(Mode.AUTO, 960, 540, 68, 12)
        }
    }
}
