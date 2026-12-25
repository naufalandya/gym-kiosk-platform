plugins {
    id("com.android.application")
}

android {
    namespace = "id.gymops.kiosk"
    compileSdk = 37

    buildFeatures {
        buildConfig = true
    }

    defaultConfig {
        applicationId = "id.gymops.kiosk"
        minSdk = 28
        targetSdk = 37
        versionCode = 1
        versionName = "0.1.0-poc"

        testInstrumentationRunner = "android.test.InstrumentationTestRunner"
    }

    buildTypes {
        debug {
            applicationIdSuffix = ".debug"
            versionNameSuffix = "-debug"
			buildConfigField("String", "API_BASE_URL", "\"http://10.0.2.2:8080/api/v1\"")
			buildConfigField("String", "DEVICE_ID", "\"device-jks-kiosk-01\"")
			buildConfigField("String", "BRANCH_ID", "\"branch-jkt-selatan\"")
			buildConfigField("String", "DEVICE_TOKEN", "\"gymops-kiosk-demo-token\"")
			manifestPlaceholders["usesCleartextTraffic"] = "true"
        }
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro",
            )
			buildConfigField("String", "API_BASE_URL", "\"https://api.example.invalid/api/v1\"")
			buildConfigField("String", "DEVICE_ID", "\"provision-device-before-release\"")
			buildConfigField("String", "BRANCH_ID", "\"provision-branch-before-release\"")
			buildConfigField("String", "DEVICE_TOKEN", "\"provision-token-before-release\"")
			manifestPlaceholders["usesCleartextTraffic"] = "false"
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    testOptions {
        unitTests.isReturnDefaultValues = true
    }

    lint {
        // Gradle 9.4.1 is deliberately pinned to the version required by AGP 9.2,
        // the newest AGP supported by the installed Android Studio 2026.1.1.
        disable += "AndroidGradlePluginVersion"
    }
}

dependencies {
    testImplementation("junit:junit:4.13.2")
}
