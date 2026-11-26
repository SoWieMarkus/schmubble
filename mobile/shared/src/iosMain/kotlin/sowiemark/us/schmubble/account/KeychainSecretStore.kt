@file:OptIn(ExperimentalForeignApi::class)

package sowiemark.us.schmubble.account

import kotlinx.cinterop.ExperimentalForeignApi
import kotlinx.cinterop.alloc
import kotlinx.cinterop.memScoped
import kotlinx.cinterop.ptr
import kotlinx.cinterop.value
import platform.CoreFoundation.CFDictionaryAddValue
import platform.CoreFoundation.CFDictionaryCreateMutable
import platform.CoreFoundation.CFDictionaryRef
import platform.CoreFoundation.CFRelease
import platform.CoreFoundation.CFStringRef
import platform.CoreFoundation.CFTypeRef
import platform.CoreFoundation.CFTypeRefVar
import platform.CoreFoundation.kCFBooleanTrue
import platform.CoreFoundation.kCFTypeDictionaryKeyCallBacks
import platform.CoreFoundation.kCFTypeDictionaryValueCallBacks
import platform.Foundation.CFBridgingRelease
import platform.Foundation.CFBridgingRetain
import platform.Foundation.NSData
import platform.Security.SecItemAdd
import platform.Security.SecItemCopyMatching
import platform.Security.SecItemDelete
import platform.Security.errSecSuccess
import platform.Security.kSecAttrAccessible
import platform.Security.kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
import platform.Security.kSecAttrAccount
import platform.Security.kSecAttrService
import platform.Security.kSecClass
import platform.Security.kSecClassGenericPassword
import platform.Security.kSecMatchLimit
import platform.Security.kSecMatchLimitOne
import platform.Security.kSecReturnData
import platform.Security.kSecValueData
import sowiemark.us.schmubble.toByteArray
import sowiemark.us.schmubble.toNSData

/**
 * Secrets in the keychain of the device, as generic passwords of the app.
 * They stay on this device (no iCloud keychain) and are readable once the
 * device was unlocked after a restart, so syncs in the background work.
 */
class KeychainSecretStore(private val service: String = "sowiemark.us.schmubble") : SecretStore {
    override fun read(key: String): String? = memScoped {
        val query = query(key, kSecReturnData to kCFBooleanTrue, kSecMatchLimit to kSecMatchLimitOne)
        val result = alloc<CFTypeRefVar>()
        val status = SecItemCopyMatching(query, result.ptr)
        CFRelease(query)
        if (status != errSecSuccess) return null
        val data = CFBridgingRelease(result.value) as? NSData ?: return null
        data.toByteArray().decodeToString()
    }

    override fun write(key: String, value: String?) {
        val existing = query(key)
        SecItemDelete(existing)
        CFRelease(existing)
        if (value == null) return
        val data = CFBridgingRetain(value.encodeToByteArray().toNSData())
        val item = query(key, kSecValueData to data, kSecAttrAccessible to kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly)
        val status = SecItemAdd(item, null)
        CFRelease(item)
        CFRelease(data)
        check(status == errSecSuccess) { "keychain: cannot store $key ($status)" }
    }

    /** The query of the secret [key] with [extra] entries; the caller releases it. */
    private fun query(key: String, vararg extra: Pair<CFStringRef?, CFTypeRef?>): CFDictionaryRef? {
        val dictionary = CFDictionaryCreateMutable(null, 0, kCFTypeDictionaryKeyCallBacks.ptr, kCFTypeDictionaryValueCallBacks.ptr)
        val service = CFBridgingRetain(service)
        val account = CFBridgingRetain(key)
        CFDictionaryAddValue(dictionary, kSecClass, kSecClassGenericPassword)
        CFDictionaryAddValue(dictionary, kSecAttrService, service)
        CFDictionaryAddValue(dictionary, kSecAttrAccount, account)
        for ((name, value) in extra) CFDictionaryAddValue(dictionary, name, value)
        // The dictionary retains its values.
        CFRelease(service)
        CFRelease(account)
        return dictionary
    }
}
