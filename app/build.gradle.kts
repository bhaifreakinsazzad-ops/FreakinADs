import java.util.Properties

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
    alias(libs.plugins.ksp)
    alias(libs.plugins.google.services)
}

fun loadEnvValue(key: String, default: String = ""): String {
    val envProps = Properties()
    val envFile = rootProject.file(".env")
    val exampleFile = rootProject.file(".env.example")
    if (exampleFile.exists()) {
        exampleFile.inputStream().use { envProps.load(it) }
    }
    if (envFile.exists()) {
        envFile.inputStream().use { envProps.load(it) }
    }
    val raw = envProps.getProperty(key) ?: System.getenv(key) ?: default
    return raw.trim().removeSurrounding("\"").removeSurrounding("'")
}

fun escapeBuildConfig(v: String): String {
    val clean = v.replace("\\", "\\\\").replace("\"", "\\\"")
    return "\"$clean\""
}

android {
    namespace = "com.example"
    compileSdk = 36

    defaultConfig {
        applicationId = "com.aistudio.freakinads.kxrmpq"
        minSdk = 26
        targetSdk = 36
        versionCode = 1
        versionName = "2.2.0"

        buildConfigField("String", "GHL_TOKEN", escapeBuildConfig(loadEnvValue("GHL_TOKEN")))
        buildConfigField("String", "GHL_LOCATION_ID", escapeBuildConfig(loadEnvValue("GHL_LOCATION_ID")))
        buildConfigField("String", "GHL_BASE_URL", escapeBuildConfig(loadEnvValue("GHL_BASE_URL", "https://services.leadconnectorhq.com")))
        buildConfigField("String", "OPS_TOKEN", escapeBuildConfig(loadEnvValue("OPS_TOKEN")))
        buildConfigField("String", "SUPABASE_URL", escapeBuildConfig(loadEnvValue("SUPABASE_URL", "https://zggbcdhpfyrsuiqmfhzh.supabase.co")))
        buildConfigField("String", "SUPABASE_KEY", escapeBuildConfig(loadEnvValue("SUPABASE_KEY")))
    }

    signingConfigs {
        create("debugConfig") {
            storeFile = file("${rootDir}/debug.keystore")
            storePassword = "android"
            keyAlias = "androiddebugkey"
            keyPassword = "android"
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
        debug {
            signingConfig = signingConfigs.getByName("debugConfig")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_21
        targetCompatibility = JavaVersion.VERSION_21
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }
}

dependencies {
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.lifecycle.runtime.ktx)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.activity.compose)
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.ui)
    implementation(libs.androidx.ui.graphics)
    implementation(libs.androidx.ui.tooling.preview)
    implementation(libs.androidx.material3)
    implementation(libs.androidx.material.icons.extended)
    implementation(libs.androidx.navigation.compose)

    implementation(libs.androidx.room.runtime)
    implementation(libs.androidx.room.ktx)
    ksp(libs.androidx.room.compiler)
    implementation(libs.androidx.datastore.preferences)

    implementation(platform(libs.firebase.bom))
    implementation(libs.firebase.ai)
    implementation(libs.firebase.appcheck.recaptcha)
    implementation(libs.firebase.appcheck.debug)

    implementation(libs.kotlinx.serialization.json)
    implementation(libs.ktor.client.android)
    implementation(libs.ktor.client.content.negotiation)
    implementation(libs.ktor.serialization.kotlinx.json)
    // implementation(libs.coil.compose)

    debugImplementation(libs.androidx.ui.tooling)
}
