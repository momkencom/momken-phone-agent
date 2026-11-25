package com.momken.phoneagent.agent

import android.Manifest
import android.content.ContentUris
import android.content.ContentValues
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.provider.CallLog
import android.provider.ContactsContract
import android.provider.MediaStore
import android.provider.Telephony
import androidx.documentfile.provider.DocumentFile
import org.json.JSONArray
import org.json.JSONObject
import java.io.File
import java.util.zip.ZipEntry
import java.util.zip.ZipOutputStream

/**
 * Explicitly permission-gated access to personal phone data.
 * Mutating actions open Android's own confirmation/editor UI rather than silently
 * sending messages or changing contacts in the background.
 */
internal object PhoneDataTools {
    private const val MAX_ROWS = 100
    private const val MAX_TRANSFER_BYTES = 640 * 1024

    fun browseStorage(context: Context, path: String): String {
        val folder = resolveFolder(context, path)
        val entries = JSONArray()
        folder.listFiles().take(500).forEach { file ->
            entries.put(JSONObject()
                .put("name", file.name ?: "")
                .put("directory", file.isDirectory)
                .put("size", file.length())
                .put("modifiedAt", file.lastModified())
                .put("mimeType", file.type ?: JSONObject.NULL))
        }
        return JSONObject().put("path", path).put("entries", entries).toString()
    }

    fun uploadFile(context: Context, name: String, base64: String, overwrite: Boolean): String {
        val safe = safeName(name)
        require(base64.length <= MAX_TRANSFER_BYTES * 4 / 3 + 8) { "الملف أكبر من حد النقل 640 KB" }
        val bytes = try { android.util.Base64.decode(base64, android.util.Base64.DEFAULT) }
            catch (_: IllegalArgumentException) { throw IllegalArgumentException("محتوى الملف ليس Base64 صالحاً") }
        require(bytes.size <= MAX_TRANSFER_BYTES) { "الملف أكبر من حد النقل 640 KB" }
        val root = resolveFolder(context, "")
        val existing = root.findFile(safe)
        require(existing == null || overwrite) { "الملف موجود مسبقاً؛ فعّل overwrite للاستبدال" }
        val target = existing ?: root.createFile("application/octet-stream", safe)
            ?: throw IllegalStateException("تعذر إنشاء الملف")
        require(target.isFile) { "الاسم المحدد ليس ملفاً" }
        context.contentResolver.openOutputStream(target.uri, "wt")?.use { it.write(bytes) }
            ?: throw IllegalStateException("تعذر فتح الملف للكتابة")
        return JSONObject().put("name", safe).put("size", bytes.size).put("uploaded", true).toString()
    }

    fun downloadFile(context: Context, name: String): String {
        val file = resolveFolder(context, "").findFile(safeName(name))
            ?: throw IllegalArgumentException("الملف غير موجود")
        require(file.isFile && file.length() <= MAX_TRANSFER_BYTES) { "الملف غير صالح أو يتجاوز 640 KB؛ استخدم مدير الملفات للهاتف للملفات الكبيرة" }
        val bytes = context.contentResolver.openInputStream(file.uri)?.use { it.readBytes() }
            ?: throw IllegalStateException("تعذر قراءة الملف")
        return JSONObject().put("name", file.name).put("size", bytes.size)
            .put("contentBase64", android.util.Base64.encodeToString(bytes, android.util.Base64.NO_WRAP)).toString()
    }

    fun moveFile(context: Context, name: String, destinationPath: String): String {
        val safe = safeName(name)
        val root = resolveFolder(context, "")
        val source = root.findFile(safe) ?: throw IllegalArgumentException("الملف غير موجود")
        require(source.isFile) { "نقل المجلدات غير مدعوم حالياً" }
        val destination = resolveFolder(context, destinationPath)
        require(destination.findFile(safe) == null) { "يوجد ملف بالاسم نفسه في المجلد الهدف" }
        val target = destination.createFile(source.type ?: "application/octet-stream", safe)
            ?: throw IllegalStateException("تعذر إنشاء الملف في الوجهة")
        try {
            context.contentResolver.openInputStream(source.uri)?.use { input ->
                context.contentResolver.openOutputStream(target.uri, "wt")?.use { output -> input.copyTo(output) }
                    ?: throw IllegalStateException("تعذر الكتابة إلى الوجهة")
            } ?: throw IllegalStateException("تعذر قراءة الملف المصدر")
            require(source.delete()) { "تعذر حذف المصدر؛ تم إلغاء النقل" }
        } catch (error: Exception) {
            if (target.exists()) target.delete()
            throw error
        }
        return JSONObject().put("name", safe).put("destination", destinationPath).put("moved", true).toString()
    }

    fun searchContacts(context: Context, query: String, limit: Int): String {
        requirePermission(context, Manifest.permission.READ_CONTACTS, "امنح صلاحية جهات الاتصال")
        val rows = JSONArray()
        val projection = arrayOf(
            ContactsContract.CommonDataKinds.Phone.CONTACT_ID,
            ContactsContract.CommonDataKinds.Phone.DISPLAY_NAME,
            ContactsContract.CommonDataKinds.Phone.NUMBER,
            ContactsContract.CommonDataKinds.Phone.TYPE
        )
        val term = query.trim().takeUnless { it == "*" }.orEmpty()
        val selection = if (term.isEmpty()) null else
            "${ContactsContract.CommonDataKinds.Phone.DISPLAY_NAME} LIKE ? OR ${ContactsContract.CommonDataKinds.Phone.NUMBER} LIKE ?"
        val args = if (term.isEmpty()) null else arrayOf("%$term%", "%$term%")
        context.contentResolver.query(
            ContactsContract.CommonDataKinds.Phone.CONTENT_URI, projection, selection, args,
            "${ContactsContract.CommonDataKinds.Phone.DISPLAY_NAME} COLLATE NOCASE ASC"
        )?.use { cursor ->
            var count = 0
            while (cursor.moveToNext() && count < limit.coerceIn(1, MAX_ROWS)) {
                rows.put(JSONObject()
                    .put("contactId", cursor.getLong(0))
                    .put("displayName", cursor.getString(1) ?: "")
                    .put("phoneNumber", cursor.getString(2) ?: "")
                    .put("phoneType", cursor.getInt(3)))
                count++
            }
        }
        return JSONObject().put("count", rows.length()).put("contacts", rows).toString()
    }

    fun getContact(context: Context, contactId: Long): String {
        requirePermission(context, Manifest.permission.READ_CONTACTS, "امنح صلاحية جهات الاتصال")
        require(contactId > 0) { "معرف جهة الاتصال غير صالح" }
        val phones = JSONArray()
        context.contentResolver.query(
            ContactsContract.CommonDataKinds.Phone.CONTENT_URI,
            arrayOf(ContactsContract.CommonDataKinds.Phone.NUMBER),
            "${ContactsContract.CommonDataKinds.Phone.CONTACT_ID}=?", arrayOf(contactId.toString()), null
        )?.use { c -> while (c.moveToNext()) phones.put(c.getString(0) ?: "") }
        val emails = JSONArray()
        context.contentResolver.query(
            ContactsContract.CommonDataKinds.Email.CONTENT_URI,
            arrayOf(ContactsContract.CommonDataKinds.Email.ADDRESS),
            "${ContactsContract.CommonDataKinds.Email.CONTACT_ID}=?", arrayOf(contactId.toString()), null
        )?.use { c -> while (c.moveToNext()) emails.put(c.getString(0) ?: "") }
        val name = context.contentResolver.query(
            ContactsContract.Contacts.CONTENT_URI,
            arrayOf(ContactsContract.Contacts.DISPLAY_NAME),
            "${ContactsContract.Contacts._ID}=?", arrayOf(contactId.toString()), null
        )?.use { c -> if (c.moveToFirst()) c.getString(0) else null } ?: throw IllegalArgumentException("جهة الاتصال غير موجودة")
        return JSONObject().put("contactId", contactId).put("displayName", name)
            .put("phoneNumbers", phones).put("emails", emails).toString()
    }

    fun searchSms(context: Context, query: String, limit: Int): String {
        requirePermission(context, Manifest.permission.READ_SMS, "امنح صلاحية قراءة الرسائل")
        val rows = JSONArray()
        val term = query.trim().takeUnless { it == "*" }.orEmpty()
        val selection = if (term.isEmpty()) null else "body LIKE ? OR address LIKE ?"
        val args = if (term.isEmpty()) null else arrayOf("%$term%", "%$term%")
        context.contentResolver.query(
            Telephony.Sms.CONTENT_URI,
            arrayOf(Telephony.Sms._ID, Telephony.Sms.ADDRESS, Telephony.Sms.BODY, Telephony.Sms.DATE, Telephony.Sms.TYPE),
            selection, args, "${Telephony.Sms.DATE} DESC"
        )?.use { cursor ->
            var count = 0
            while (cursor.moveToNext() && count < limit.coerceIn(1, MAX_ROWS)) {
                rows.put(JSONObject().put("id", cursor.getLong(0)).put("address", cursor.getString(1) ?: "")
                    .put("body", cursor.getString(2) ?: "").put("date", cursor.getLong(3)).put("type", cursor.getInt(4)))
                count++
            }
        }
        return JSONObject().put("count", rows.length()).put("messages", rows).toString()
    }

    fun listCallLogs(context: Context, query: String, limit: Int): String {
        requirePermission(context, Manifest.permission.READ_CALL_LOG, "امنح صلاحية سجل المكالمات")
        val rows = JSONArray()
        val term = query.trim().takeUnless { it == "*" }.orEmpty()
        val selection = if (term.isEmpty()) null else "number LIKE ? OR name LIKE ?"
        val args = if (term.isEmpty()) null else arrayOf("%$term%", "%$term%")
        context.contentResolver.query(
            CallLog.Calls.CONTENT_URI,
            arrayOf(CallLog.Calls._ID, CallLog.Calls.NUMBER, CallLog.Calls.CACHED_NAME, CallLog.Calls.TYPE, CallLog.Calls.DATE, CallLog.Calls.DURATION),
            selection, args, "${CallLog.Calls.DATE} DESC"
        )?.use { cursor ->
            var count = 0
            while (cursor.moveToNext() && count < limit.coerceIn(1, MAX_ROWS)) {
                rows.put(JSONObject().put("id", cursor.getLong(0)).put("number", cursor.getString(1) ?: "")
                    .put("name", cursor.getString(2) ?: "").put("type", cursor.getInt(3))
                    .put("date", cursor.getLong(4)).put("durationSeconds", cursor.getLong(5)))
                count++
            }
        }
        return JSONObject().put("count", rows.length()).put("calls", rows).toString()
    }

    fun listMedia(context: Context, mediaType: String, query: String, limit: Int): String {
        val (permission, collection) = when (mediaType) {
            "photos" -> Manifest.permission.READ_MEDIA_IMAGES to MediaStore.Images.Media.EXTERNAL_CONTENT_URI
            "videos" -> Manifest.permission.READ_MEDIA_VIDEO to MediaStore.Video.Media.EXTERNAL_CONTENT_URI
            "music" -> Manifest.permission.READ_MEDIA_AUDIO to MediaStore.Audio.Media.EXTERNAL_CONTENT_URI
            else -> throw IllegalArgumentException("mediaType must be photos, videos or music")
        }
        val legacyPermission = Manifest.permission.READ_EXTERNAL_STORAGE
        val required = if (Build.VERSION.SDK_INT >= 33) permission else legacyPermission
        requireMediaPermission(context, required, mediaType)
        val rows = JSONArray()
        val projection = arrayOf(MediaStore.MediaColumns._ID, MediaStore.MediaColumns.DISPLAY_NAME,
            MediaStore.MediaColumns.MIME_TYPE, MediaStore.MediaColumns.SIZE, MediaStore.MediaColumns.DATE_ADDED)
        val term = query.trim().takeUnless { it == "*" }.orEmpty()
        val selection = if (term.isEmpty()) null else "${MediaStore.MediaColumns.DISPLAY_NAME} LIKE ?"
        val args = if (term.isEmpty()) null else arrayOf("%$term%")
        context.contentResolver.query(collection, projection, selection, args, "${MediaStore.MediaColumns.DATE_ADDED} DESC")?.use { cursor ->
            var count = 0
            while (cursor.moveToNext() && count < limit.coerceIn(1, MAX_ROWS)) {
                val id = cursor.getLong(0)
                rows.put(JSONObject().put("id", id).put("name", cursor.getString(1) ?: "")
                    .put("mimeType", cursor.getString(2) ?: "").put("size", cursor.getLong(3))
                    .put("dateAdded", cursor.getLong(4))
                    .put("uri", ContentUris.withAppendedId(collection, id).toString()))
                count++
            }
        }
        return JSONObject().put("mediaType", mediaType).put("count", rows.length()).put("items", rows).toString()
    }

    fun openMedia(context: Context, mediaType: String, id: Long): String {
        require(id > 0) { "معرف الوسائط غير صالح" }
        val collection = when (mediaType) {
            "photos" -> MediaStore.Images.Media.EXTERNAL_CONTENT_URI
            "videos" -> MediaStore.Video.Media.EXTERNAL_CONTENT_URI
            "music" -> MediaStore.Audio.Media.EXTERNAL_CONTENT_URI
            else -> throw IllegalArgumentException("mediaType must be photos, videos or music")
        }
        val required = if (Build.VERSION.SDK_INT >= 33) when (mediaType) {
            "photos" -> Manifest.permission.READ_MEDIA_IMAGES
            "videos" -> Manifest.permission.READ_MEDIA_VIDEO
            else -> Manifest.permission.READ_MEDIA_AUDIO
        } else Manifest.permission.READ_EXTERNAL_STORAGE
        requireMediaPermission(context, required, mediaType)
        val uri = ContentUris.withAppendedId(collection, id)
        val intent = Intent(Intent.ACTION_VIEW).setDataAndType(uri, context.contentResolver.getType(uri))
            .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(intent)
        return "Opened $mediaType item in the Android media player"
    }

    fun sendSms(context: Context, phoneNumber: String, message: String): String {
        val number = phoneNumber.trim()
        require(number.isNotEmpty() && number.length <= 40 && number.none { it == '\n' || it == '\r' }) { "رقم الهاتف غير صالح" }
        require(message.isNotBlank() && message.length <= 4000) { "نص الرسالة فارغ أو طويل" }
        val intent = Intent(Intent.ACTION_SENDTO, Uri.fromParts("smsto", number, null))
            .putExtra("sms_body", message).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(intent)
        return "Opened the SMS composer; the phone owner must review and tap Send"
    }

    fun editContact(context: Context, contactId: Long): String {
        requirePermission(context, Manifest.permission.READ_CONTACTS, "امنح صلاحية جهات الاتصال")
        require(contactId > 0) { "معرف جهة الاتصال غير صالح" }
        val uri = ContentUris.withAppendedId(ContactsContract.Contacts.CONTENT_URI, contactId)
        val intent = Intent(Intent.ACTION_EDIT, uri).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(intent)
        return "Opened Android Contacts editor; the phone owner must review and save changes"
    }

    fun deleteContact(context: Context, contactId: Long): String {
        requirePermission(context, Manifest.permission.READ_CONTACTS, "امنح صلاحية جهات الاتصال")
        require(contactId > 0) { "معرف جهة الاتصال غير صالح" }
        val uri = ContentUris.withAppendedId(ContactsContract.Contacts.CONTENT_URI, contactId)
        context.startActivity(Intent(Intent.ACTION_DELETE, uri).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
        return "Opened Android contact deletion confirmation; the phone owner must confirm"
    }

    fun createMusicPlaylist(context: Context, name: String, ids: List<Long>): String {
        requirePermission(context, Manifest.permission.READ_MEDIA_AUDIO.takeIf { Build.VERSION.SDK_INT >= 33 } ?: Manifest.permission.READ_EXTERNAL_STORAGE, "امنح صلاحية الموسيقى")
        val safeName = name.trim().take(80)
        require(safeName.isNotBlank() && ids.isNotEmpty() && ids.size <= 100) { "اسم القائمة أو عدد المقاطع غير صالح" }
        val values = ContentValues().apply { put(MediaStore.Audio.Playlists.NAME, safeName) }
        val playlist = context.contentResolver.insert(MediaStore.Audio.Playlists.EXTERNAL_CONTENT_URI, values)
            ?: throw IllegalStateException("تعذر إنشاء قائمة التشغيل؛ قد لا يدعم مزود الوسائط ذلك")
        val members = Uri.withAppendedPath(playlist, "members")
        try {
            ids.distinct().forEachIndexed { index, id ->
                require(id > 0) { "معرف مقطع غير صالح" }
                val member = ContentValues().apply {
                    put(MediaStore.Audio.Playlists.Members.AUDIO_ID, id)
                    put(MediaStore.Audio.Playlists.Members.PLAY_ORDER, index)
                }
                context.contentResolver.insert(members, member)
                    ?: throw IllegalStateException("تعذرت إضافة مقطع إلى قائمة التشغيل")
            }
        } catch (error: Exception) {
            context.contentResolver.delete(playlist, null, null)
            throw error
        }
        val intent = Intent(Intent.ACTION_VIEW, playlist).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_GRANT_READ_URI_PERMISSION)
        val opened = runCatching { context.startActivity(intent); true }.getOrDefault(false)
        return JSONObject().put("playlistName", safeName).put("trackCount", ids.distinct().size)
            .put("playlistUri", playlist.toString()).put("openedInPlayer", opened).toString()
    }

    fun saveContact(context: Context, displayName: String, phoneNumber: String, email: String): String {
        require(displayName.isNotBlank() && displayName.length <= 160) { "اسم جهة الاتصال مطلوب" }
        val intent = Intent(Intent.ACTION_INSERT, ContactsContract.Contacts.CONTENT_URI)
            .putExtra(ContactsContract.Intents.Insert.NAME, displayName.trim())
            .putExtra(ContactsContract.Intents.Insert.PHONE, phoneNumber.trim())
            .putExtra(ContactsContract.Intents.Insert.EMAIL, email.trim())
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(intent)
        return "Opened Android Contacts editor; the phone owner must review and save"
    }

    fun exportAppApk(context: Context, packageName: String): String {
        require(packageName.matches(Regex("^[A-Za-z0-9_]+(\\.[A-Za-z0-9_]+)+$"))) { "اسم حزمة التطبيق غير صالح" }
        val info = if (Build.VERSION.SDK_INT >= 33) context.packageManager.getApplicationInfo(
            packageName, PackageManager.ApplicationInfoFlags.of(0)
        ) else @Suppress("DEPRECATION") context.packageManager.getApplicationInfo(packageName, 0)
        val apkFiles = (listOf(File(info.sourceDir)) + (info.splitSourceDirs?.map(::File) ?: emptyList()))
        require(apkFiles.all { it.isFile } && apkFiles.sumOf { it.length() } in 1..(100L * 1024 * 1024)) {
            "ملفات APK غير صالحة أو يتجاوز مجموعها 100 MB"
        }
        val folder = resolveFolder(context, "")
        val name = safeName("$packageName-apks.zip")
        require(folder.findFile(name) == null) { "ملف APK موجود مسبقاً" }
        val target = folder.createFile("application/zip", name)
            ?: throw IllegalStateException("تعذر إنشاء ملف APK في المجلد المحدد")
        try {
            context.contentResolver.openOutputStream(target.uri, "wt")?.use { raw ->
                ZipOutputStream(raw).use { zip ->
                    apkFiles.forEachIndexed { index, file ->
                        val entryName = if (index == 0) "base.apk" else "split-$index.apk"
                        zip.putNextEntry(ZipEntry(entryName))
                        file.inputStream().use { it.copyTo(zip) }
                        zip.closeEntry()
                    }
                }
            } ?: throw IllegalStateException("تعذر كتابة ملف APK")
        } catch (error: Exception) {
            target.delete()
            throw error
        }
        return JSONObject().put("packageName", packageName).put("fileName", name)
            .put("size", target.length()).put("apkCount", apkFiles.size)
            .put("exportedToSelectedFolder", true).toString()
    }

    private fun resolveFolder(context: Context, path: String): DocumentFile {
        val uri = context.getSharedPreferences("agent", Context.MODE_PRIVATE).getString("folder_uri", null)
            ?: throw IllegalStateException("اختر مجلداً من التطبيق أولاً؛ يمكن اختيار وحدة SD أو USB من منتقي Android")
        var folder = DocumentFile.fromTreeUri(context, Uri.parse(uri))
            ?: throw IllegalStateException("المجلد المحدد غير متاح")
        val parts = path.split('/').filter { it.isNotBlank() }
        require(parts.size <= 20 && parts.none { it == "." || it == ".." || it.contains('\\') }) { "مسار المجلد غير صالح" }
        for (part in parts) {
            folder = folder.findFile(safeName(part)) ?: throw IllegalArgumentException("المجلد غير موجود: $part")
            require(folder.isDirectory) { "المسار يحتوي على ملف وليس مجلداً" }
        }
        return folder
    }

    private fun safeName(value: String): String {
        val name = value.trim()
        require(name.isNotBlank() && name.length <= 255 && name != "." && name != ".." &&
            !name.contains('/') && !name.contains('\\') && !name.contains('\u0000')) { "اسم الملف غير صالح" }
        return name
    }

    private fun requireMediaPermission(context: Context, permission: String, mediaType: String) {
        val hasRequested = context.checkSelfPermission(permission) == PackageManager.PERMISSION_GRANTED
        val hasSelectedMedia = Build.VERSION.SDK_INT >= 34 && mediaType != "music" &&
            context.checkSelfPermission(Manifest.permission.READ_MEDIA_VISUAL_USER_SELECTED) == PackageManager.PERMISSION_GRANTED
        if (!hasRequested && !hasSelectedMedia) throw SecurityException("امنح صلاحية الوصول إلى الوسائط من إعدادات تطبيق Momken Phone Agent")
    }

    private fun requirePermission(context: Context, permission: String, message: String) {
        if (context.checkSelfPermission(permission) != PackageManager.PERMISSION_GRANTED) {
            throw SecurityException("$message من إعدادات تطبيق Momken Phone Agent")
        }
    }
}
