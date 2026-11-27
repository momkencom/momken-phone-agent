package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Test

class AppStorageSnapshotTest {
    @Test fun aggregatesOnlyAppDirectoryUsage() {
        val snapshot = AppStorageSnapshot.create(
            internalFilesBytes = 100, internalFilesCount = 2,
            cacheBytes = 50, cacheCount = 1,
            codeCacheBytes = 25, codeCacheCount = 1,
            externalFilesBytes = 200, externalFilesCount = 3,
            externalCacheBytes = 25, externalCacheCount = 1,
            truncatedDirectories = emptyList(),
        )
        assertEquals(400L, snapshot.totalBytes)
        assertEquals(8, snapshot.totalFiles)
        assertEquals(200L, snapshot.externalFilesBytes)
    }

    @Test fun clampsNegativeDirectoryMeasurements() {
        val snapshot = AppStorageSnapshot.create(-1, -1, -2, -2, -3, -3, -4, -4, -5, -5, emptyList())
        assertEquals(0L, snapshot.totalBytes)
        assertEquals(0, snapshot.totalFiles)
    }
}
