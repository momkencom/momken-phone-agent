plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}
val configuredPhoneBaseUrl = System.getenv("MOMKEN_PHONE_BASE_URL")?.trim()?.trimEnd('/')?.takeIf { it.startsWith("https://") } ?: "https://phone.momken.com"

android {
    namespace = "com.momken.phoneagent"
    compileSdk = 36
    defaultConfig { applicationId = "com.momken.phoneagent"; minSdk = 26; targetSdk = 36; versionCode = 43; versionName = "0.5.9"; testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner" }
    flavorDimensions += "environment"
    productFlavors {
        create("dev") { dimension = "environment"; buildConfigField("String", "DEFAULT_ENDPOINT", "\"https://dev.phone.momken.com\""); buildConfigField("Boolean", "PLAY_DISTRIBUTION", "false") }
        create("prod") { dimension = "environment"; buildConfigField("String", "DEFAULT_ENDPOINT", "\"$configuredPhoneBaseUrl\""); buildConfigField("Boolean", "PLAY_DISTRIBUTION", "false") }
        create("play") { dimension = "environment"; buildConfigField("String", "DEFAULT_ENDPOINT", "\"$configuredPhoneBaseUrl\""); buildConfigField("Boolean", "PLAY_DISTRIBUTION", "true") }
    }
    signingConfigs {
        create("playUpload") {
            val storePath = System.getenv("MOMKEN_PLAY_STORE_FILE")
            val storePass = System.getenv("MOMKEN_PLAY_STORE_PASSWORD")
            val keyAliasValue = System.getenv("MOMKEN_PLAY_KEY_ALIAS")
            val keyPass = System.getenv("MOMKEN_PLAY_KEY_PASSWORD")
            if (!storePath.isNullOrBlank() && !storePass.isNullOrBlank() && !keyAliasValue.isNullOrBlank() && !keyPass.isNullOrBlank()) {
                storeFile = file(storePath)
                storePassword = storePass
                keyAlias = keyAliasValue
                keyPassword = keyPass
            }
        }
    }
    buildTypes { release { signingConfig = signingConfigs.getByName("playUpload"); isMinifyEnabled = true; isShrinkResources = true; proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro") } }
    splits { abi { isEnable = true; reset(); include("arm64-v8a"); isUniversalApk = false } }
    buildFeatures { compose = true; buildConfig = true }
    compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
    testOptions { unitTests.isReturnDefaultValues = true }
}
kotlin { compilerOptions { jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17) } }
dependencies {
    implementation(platform("androidx.compose:compose-bom:2025.10.00"))
    implementation("androidx.activity:activity-compose:1.11.0")
    implementation("androidx.appcompat:appcompat:1.7.1")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.9.4")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.10.2")
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-tooling-preview")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-core")
    implementation("androidx.lifecycle:lifecycle-runtime-compose:2.9.4")
    implementation("androidx.lifecycle:lifecycle-viewmodel-compose:2.9.4")
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("androidx.core:core-ktx:1.17.0")
    debugImplementation("androidx.compose.ui:ui-tooling")
    testImplementation("junit:junit:4.13.2")
    testImplementation("org.json:json:20240303")
}
