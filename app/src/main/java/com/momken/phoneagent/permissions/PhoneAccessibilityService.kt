package com.momken.phoneagent.permissions

import android.accessibilityservice.AccessibilityService
import android.view.accessibility.AccessibilityEvent
import android.graphics.Path
import android.graphics.Rect
import org.json.JSONArray
import org.json.JSONObject
import android.os.Build
import android.accessibilityservice.GestureDescription
import android.view.accessibility.AccessibilityNodeInfo

class PhoneAccessibilityService : AccessibilityService() {
    override fun onServiceConnected() { super.onServiceConnected(); instance = this }
    override fun onDestroy() { if (instance === this) instance = null; super.onDestroy() }
    companion object { @Volatile var instance: PhoneAccessibilityService? = null }
    override fun onAccessibilityEvent(event: AccessibilityEvent?) { /* UI tree is read on explicit request only. */ }
    override fun onInterrupt() = Unit

    fun tap(x: Int, y: Int): Boolean {
        if (Build.VERSION.SDK_INT < 24) return false
        val path = Path().apply { moveTo(x.toFloat(), y.toFloat()) }
        val gesture = GestureDescription.Builder().addStroke(GestureDescription.StrokeDescription(path, 0, 80)).build()
        return dispatchGesture(gesture, null, null)
    }

    fun swipe(x1: Int, y1: Int, x2: Int, y2: Int, durationMs: Long = 450): Boolean {
        if (Build.VERSION.SDK_INT < 24) return false
        val path = Path().apply { moveTo(x1.toFloat(), y1.toFloat()); lineTo(x2.toFloat(), y2.toFloat()) }
        val gesture = GestureDescription.Builder().addStroke(GestureDescription.StrokeDescription(path, 0, durationMs.coerceIn(100, 2000))).build()
        return dispatchGesture(gesture, null, null)
    }

    fun longPress(x: Int, y: Int, durationMs: Long = 800): Boolean {
        if (Build.VERSION.SDK_INT < 24) return false
        val path = Path().apply { moveTo(x.toFloat(), y.toFloat()) }
        val gesture = GestureDescription.Builder().addStroke(GestureDescription.StrokeDescription(path, 0, durationMs.coerceIn(500, 3000))).build()
        return dispatchGesture(gesture, null, null)
    }

    fun performGlobal(action: String): Boolean = when (action) {
        "back" -> performGlobalAction(GLOBAL_ACTION_BACK)
        "home" -> performGlobalAction(GLOBAL_ACTION_HOME)
        else -> false
    }

    fun screenState(): String {
        val root = rootInActiveWindow ?: return JSONObject().put("available", false).put("reason", "No active window").toString()
        val nodes = JSONArray()
        appendNode(root, nodes, 0)
        val result = JSONObject().put("available", true).put("packageName", root.packageName?.toString().orEmpty())
            .put("window", JSONObject().put("width", resources.displayMetrics.widthPixels).put("height", resources.displayMetrics.heightPixels))
            .put("nodes", nodes)
        root.recycle()
        return result.toString()
    }

    private fun appendNode(node: AccessibilityNodeInfo, out: JSONArray, depth: Int) {
        if (depth > 24 || out.length() >= 300) return
        val rect = Rect(); node.getBoundsInScreen(rect)
        val text = node.text?.toString().orEmpty().take(300)
        val description = node.contentDescription?.toString().orEmpty().take(300)
        if (text.isNotBlank() || description.isNotBlank() || node.isClickable || node.isEditable || node.isScrollable) {
            out.put(JSONObject().put("index", out.length()).put("text", text).put("description", description)
                .put("className", node.className?.toString().orEmpty()).put("viewId", node.viewIdResourceName.orEmpty()).put("bounds", JSONObject()
                    .put("left", rect.left).put("top", rect.top).put("right", rect.right).put("bottom", rect.bottom))
                .put("clickable", node.isClickable).put("enabled", node.isEnabled).put("editable", node.isEditable).put("scrollable", node.isScrollable))
        }
        for (i in 0 until node.childCount) node.getChild(i)?.let { child -> appendNode(child, out, depth + 1); child.recycle() }
    }


    fun clickElement(selector: String, value: String): Boolean = withMatchingNode(selector, value) { node ->
        var target = node
        var ownsTarget = false
        var depth = 0
        while (!target.isClickable && depth < 8) {
            val parent = target.parent ?: break
            if (ownsTarget) target.recycle()
            target = parent; ownsTarget = true; depth++
        }
        val clicked = target.isClickable && target.performAction(AccessibilityNodeInfo.ACTION_CLICK)
        if (ownsTarget) target.recycle()
        clicked
    }

    fun focusElement(selector: String, value: String): Boolean = withMatchingNode(selector, value) { node ->
        node.performAction(AccessibilityNodeInfo.ACTION_FOCUS)
    }

    fun waitForElement(selector: String, value: String, timeoutMs: Long = 10000): String {
        require(selector in setOf("text", "description", "view_id")) { "محدد عنصر غير صالح" }
        require(value.isNotBlank()) { "قيمة البحث مطلوبة" }
        val deadline = System.currentTimeMillis() + timeoutMs.coerceIn(250, 20000)
        while (true) {
            val root = rootInActiveWindow
            if (root != null) {
                val match = findMatching(root, selector, value, 0)
                if (match != null) {
                    val bounds = Rect()
                    match.getBoundsInScreen(bounds)
                    val result = JSONObject()
                        .put("found", true)
                        .put("text", match.text?.toString().orEmpty().take(300))
                        .put("description", match.contentDescription?.toString().orEmpty().take(300))
                        .put("viewId", match.viewIdResourceName.orEmpty())
                        .put("clickable", match.isClickable)
                        .put("editable", match.isEditable)
                        .put("bounds", JSONObject().put("left", bounds.left).put("top", bounds.top).put("right", bounds.right).put("bottom", bounds.bottom))
                    match.recycle()
                    root.recycle()
                    return result.toString()
                }
                root.recycle()
            }
            if (System.currentTimeMillis() >= deadline) throw IllegalStateException("انتهت مهلة انتظار عنصر الواجهة: $value")
            Thread.sleep(200)
        }
    }

    fun setElementText(selector: String, value: String, text: String): Boolean = withMatchingNode(selector, value) { node ->
        if (!node.isEditable) return@withMatchingNode false
        val args = android.os.Bundle().apply { putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, text.take(4000)) }
        node.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args)
    }

    fun scroll(direction: String): Boolean {
        val root = rootInActiveWindow ?: return false
        val action = when (direction.lowercase()) {
            "down", "forward" -> AccessibilityNodeInfo.ACTION_SCROLL_FORWARD
            "up", "backward" -> AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD
            else -> { root.recycle(); return false }
        }
        val node = findScrollable(root, 0)
        val result = node?.performAction(action) == true
        node?.recycle(); root.recycle()
        return result
    }

    private fun findScrollable(node: AccessibilityNodeInfo, depth: Int): AccessibilityNodeInfo? {
        if (depth > 24) return null
        if (node.isScrollable) return AccessibilityNodeInfo.obtain(node)
        for (i in 0 until node.childCount) {
            val child = node.getChild(i) ?: continue
            val found = findScrollable(child, depth + 1)
            child.recycle()
            if (found != null) return found
        }
        return null
    }

    private inline fun withMatchingNode(selector: String, value: String, action: (AccessibilityNodeInfo) -> Boolean): Boolean {
        val root = rootInActiveWindow ?: return false
        val node = findMatching(root, selector, value, 0)
        val result = node?.let(action) == true
        node?.recycle(); root.recycle()
        return result
    }

    private fun findMatching(node: AccessibilityNodeInfo, selector: String, value: String, depth: Int): AccessibilityNodeInfo? {
        if (depth > 24) return null
        val needle = value.trim()
        val match = when (selector) {
            "text" -> node.text?.toString()?.contains(needle, ignoreCase = true) == true
            "description" -> node.contentDescription?.toString()?.contains(needle, ignoreCase = true) == true
            "view_id" -> node.viewIdResourceName == needle
            else -> false
        }
        if (match) return AccessibilityNodeInfo.obtain(node)
        for (i in 0 until node.childCount) {
            val child = node.getChild(i) ?: continue
            val found = findMatching(child, selector, needle, depth + 1)
            child.recycle()
            if (found != null) return found
        }
        return null
    }

    fun typeText(text: String): Boolean {
        val root = rootInActiveWindow ?: return false
        val node = root.findFocus(AccessibilityNodeInfo.FOCUS_INPUT) ?: run { root.recycle(); return false }
        val args = android.os.Bundle().apply { putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, text.take(2000)) }
        val ok = node.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, args)
        node.recycle(); root.recycle()
        root.recycle()
        return ok
    }

    fun visibleText(): String {
        val root = rootInActiveWindow ?: return ""
        val out = StringBuilder()
        appendText(root, out, 0)
        root.recycle()
        return out.toString().take(20_000)
    }

    private fun appendText(node: AccessibilityNodeInfo, out: StringBuilder, depth: Int) {
        if (depth > 30 || out.length >= 20_000) return
        node.text?.toString()?.takeIf { it.isNotBlank() }?.let { out.append(it).append('\n') }
        node.contentDescription?.toString()?.takeIf { it.isNotBlank() }?.let { out.append(it).append('\n') }
        for (i in 0 until node.childCount) node.getChild(i)?.let { child -> appendText(child, out, depth + 1); child.recycle() }
    }
}
