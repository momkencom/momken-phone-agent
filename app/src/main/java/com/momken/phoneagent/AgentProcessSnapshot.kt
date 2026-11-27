package com.momken.phoneagent

data class AgentProcessSnapshot(
    val processId: Int,
    val processUid: Int,
    val processCpuTimeMillis: Long,
    val pssBytes: Long,
    val javaHeapAllocatedBytes: Long,
    val javaHeapFreeBytes: Long,
    val javaHeapMaxBytes: Long,
    val nativeHeapAllocatedBytes: Long,
    val nativeHeapSizeBytes: Long,
    val nativeHeapFreeBytes: Long,
    val threadCount: Int,
) {
    companion object {
        fun create(
            processId: Int,
            processUid: Int,
            processCpuTimeMillis: Long,
            pssBytes: Long,
            javaHeapAllocatedBytes: Long,
            javaHeapFreeBytes: Long,
            javaHeapMaxBytes: Long,
            nativeHeapAllocatedBytes: Long,
            nativeHeapSizeBytes: Long,
            nativeHeapFreeBytes: Long,
            threadCount: Int,
        ) = AgentProcessSnapshot(
            processId = processId.coerceAtLeast(0),
            processUid = processUid.coerceAtLeast(0),
            processCpuTimeMillis = processCpuTimeMillis.coerceAtLeast(0),
            pssBytes = pssBytes.coerceAtLeast(0),
            javaHeapAllocatedBytes = javaHeapAllocatedBytes.coerceAtLeast(0).coerceAtMost(javaHeapMaxBytes.coerceAtLeast(0)),
            javaHeapFreeBytes = javaHeapFreeBytes.coerceAtLeast(0).coerceAtMost(javaHeapMaxBytes.coerceAtLeast(0)),
            javaHeapMaxBytes = javaHeapMaxBytes.coerceAtLeast(0),
            nativeHeapAllocatedBytes = nativeHeapAllocatedBytes.coerceAtLeast(0).coerceAtMost(nativeHeapSizeBytes.coerceAtLeast(0)),
            nativeHeapSizeBytes = nativeHeapSizeBytes.coerceAtLeast(0),
            nativeHeapFreeBytes = nativeHeapFreeBytes.coerceAtLeast(0).coerceAtMost(nativeHeapSizeBytes.coerceAtLeast(0)),
            threadCount = threadCount.coerceAtLeast(0),
        )
    }
}
