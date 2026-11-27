package com.momken.phoneagent

data class AppStorageSnapshot(
    val internalFilesBytes: Long,
    val internalFilesCount: Int,
    val cacheBytes: Long,
    val cacheCount: Int,
    val codeCacheBytes: Long,
    val codeCacheCount: Int,
    val externalFilesBytes: Long,
    val externalFilesCount: Int,
    val externalCacheBytes: Long,
    val externalCacheCount: Int,
    val totalBytes: Long,
    val totalFiles: Int,
    val truncatedDirectories: List<String>,
) {
    companion object {
        fun create(
            internalFilesBytes: Long, internalFilesCount: Int,
            cacheBytes: Long, cacheCount: Int,
            codeCacheBytes: Long, codeCacheCount: Int,
            externalFilesBytes: Long, externalFilesCount: Int,
            externalCacheBytes: Long, externalCacheCount: Int,
            truncatedDirectories: List<String>,
        ): AppStorageSnapshot {
            val sizes = listOf(internalFilesBytes, cacheBytes, codeCacheBytes, externalFilesBytes, externalCacheBytes).map { it.coerceAtLeast(0) }
            val counts = listOf(internalFilesCount, cacheCount, codeCacheCount, externalFilesCount, externalCacheCount).map { it.coerceAtLeast(0) }
            return AppStorageSnapshot(
                sizes[0], counts[0], sizes[1], counts[1], sizes[2], counts[2], sizes[3], counts[3], sizes[4], counts[4],
                sizes.sum(), counts.sum(), truncatedDirectories.filter { it in setOf("internalFiles", "cache", "codeCache", "externalFiles", "externalCache") }.distinct()
            )
        }
    }
}
