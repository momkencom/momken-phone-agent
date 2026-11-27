package com.momken.phoneagent

/** A bounded, privacy-minimal view of permissions declared by one installed package. */
data class AppPermissionEntry(val name: String, val granted: Boolean)
data class AppPermissionSnapshot(val entries: List<AppPermissionEntry>, val truncated: Boolean) {
    companion object {
        const val MAX_ENTRIES = 100
        fun create(names: Array<String>?, flags: IntArray?): AppPermissionSnapshot {
            val safeNames = names ?: emptyArray()
            val safeFlags = flags ?: IntArray(0)
            val count = minOf(safeNames.size, MAX_ENTRIES)
            val entries = (0 until count).map { index ->
                AppPermissionEntry(
                    name = safeNames[index].take(200),
                    granted = index < safeFlags.size && (safeFlags[index] and 0x2) != 0
                )
            }
            return AppPermissionSnapshot(entries, safeNames.size > MAX_ENTRIES)
        }
    }
}
